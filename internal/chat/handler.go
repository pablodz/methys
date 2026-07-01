package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gorilla/websocket"
	"github.com/pablodz/methys/internal/agent"
	"github.com/pablodz/methys/internal/db"
)

type Handler struct {
	engine *agent.Engine
	store  *db.Store
	logger *slog.Logger
	up     websocket.Upgrader
}

type WSMessage struct {
	Type           string          `json:"type"`
	Content        string          `json:"content,omitempty"`
	ConversationID string          `json:"conversation_id,omitempty"`
	Messages       []agent.Message `json:"messages,omitempty"`
	ToolCallID     string          `json:"tool_call_id,omitempty"`
	Approved       *bool           `json:"approved,omitempty"`
}

func NewHTTPHandler(engine *agent.Engine, store *db.Store, logger *slog.Logger) http.Handler {
	h := &Handler{
		engine: engine,
		store:  store,
		logger: logger,
		up: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
	return http.HandlerFunc(h.serveWS)
}

func (h *Handler) serveWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.up.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("ws upgrade", "error", err)
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var connMu sync.Mutex
	writeJSON := func(v any) {
		connMu.Lock()
		defer connMu.Unlock()
		if err := conn.WriteJSON(v); err != nil {
			cancel()
		}
	}

	for {
		var msg WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				h.logger.Error("ws read", "error", err)
			}
			cancel()
			return
		}

		switch msg.Type {
		case "chat":
			go h.handleChat(ctx, &msg, writeJSON)
		case "resume":
			go h.handleResume(ctx, &msg, writeJSON)
		case "approval_response":
			h.handleApprovalResponse(&msg)
		case "stop_tool":
			h.engine.StopTool(msg.ToolCallID)
		case "subscribe_output":
			go h.handleOutputSubscription(ctx, &msg, writeJSON)
		default:
			h.logger.Warn("unknown ws message type", "type", msg.Type)
		}
	}
}

func (h *Handler) handleChat(ctx context.Context, msg *WSMessage, writeJSON func(v any)) {
	convID := msg.ConversationID
	if convID == "" {
		convID = fmt.Sprintf("conv_%d", time.Now().UnixNano())
	}

	now := time.Now().UTC().Format(time.RFC3339)

	h.store.DB.Exec(
		"INSERT OR IGNORE INTO conversations (id, title, model, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		convID, truncate(msg.Content, 80), h.engine.Model(), now, now,
	)

	userMsgID := fmt.Sprintf("msg_%d_0", time.Now().UnixNano())
	h.store.DB.Exec(
		"INSERT INTO messages (id, conversation_id, role, content, created_at) VALUES (?, ?, ?, ?, ?)",
		userMsgID, convID, "user", msg.Content, now,
	)

	messages := h.loadHistory(convID)
	messages = append(messages, agent.Message{Role: "user", Content: msg.Content})

	chatCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	stream := h.engine.Run(chatCtx, messages, 15)

	var fullResponse string

	for evt := range stream {
		select {
		case <-chatCtx.Done():
			return
		default:
		}
		switch evt.Type {
		case "text":
			fullResponse += evt.Content
			writeJSON(map[string]any{
				"type":            "text",
				"content":         evt.Content,
				"conversation_id": convID,
			})
		case "tool_call":
			h.storeToolCalls(convID, evt.Data)
			writeJSON(map[string]any{
				"type":            "tool_call",
				"data":            evt.Data,
				"conversation_id": convID,
			})
		case "tool_result":
			h.storeToolMsg(convID, evt.Tool, evt.Content, evt.ToolCallID)
			writeJSON(map[string]any{
				"type":            "tool_result",
				"tool":            evt.Tool,
				"content":         evt.Content,
				"tool_call_id":    evt.ToolCallID,
				"conversation_id": convID,
			})
		case "tool_output":
			writeJSON(map[string]any{
				"type":            "tool_output",
				"tool":            evt.Tool,
				"content":         evt.Content,
				"tool_call_id":    evt.ToolCallID,
				"conversation_id": convID,
			})
		case "approval_required":
			writeJSON(map[string]any{
				"type":            "approval_required",
				"tool":            evt.Tool,
				"tool_call_id":    evt.ToolCallID,
				"data":            evt.Data,
				"conversation_id": convID,
			})
		case "error":
			writeJSON(map[string]any{
				"type":            "error",
				"content":         evt.Content,
				"conversation_id": convID,
			})
			return
		case "done":
			if fullResponse != "" {
				asstID := fmt.Sprintf("msg_%d_1", time.Now().UnixNano())
				h.store.DB.Exec(
					"INSERT INTO messages (id, conversation_id, role, content, created_at) VALUES (?, ?, ?, ?, ?)",
					asstID, convID, "assistant", fullResponse, time.Now().UTC().Format(time.RFC3339),
				)
			}
			h.store.DB.Exec("UPDATE conversations SET updated_at = datetime('now') WHERE id = ?", convID)
			writeJSON(map[string]any{
				"type":            "done",
				"conversation_id": convID,
			})
		}
	}
}

func truncate(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen] + "..."
	}
	return s
}

func (h *Handler) handleResume(ctx context.Context, msg *WSMessage, writeJSON func(v any)) {
	convID := msg.ConversationID
	if convID == "" {
		return
	}

	messages := h.loadHistory(convID)
	if len(messages) == 0 {
		return
	}

	resumeCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	stream := h.engine.Run(resumeCtx, messages, 15)

	var fullResponse string

	for evt := range stream {
		select {
		case <-resumeCtx.Done():
			return
		default:
		}
		switch evt.Type {
		case "text":
			fullResponse += evt.Content
			writeJSON(map[string]any{
				"type":            "text",
				"content":         evt.Content,
				"conversation_id": convID,
			})
		case "tool_call":
			h.storeToolCalls(convID, evt.Data)
			writeJSON(map[string]any{
				"type":            "tool_call",
				"data":            evt.Data,
				"conversation_id": convID,
			})
		case "tool_result":
			h.storeToolMsg(convID, evt.Tool, evt.Content, evt.ToolCallID)
			writeJSON(map[string]any{
				"type":            "tool_result",
				"tool":            evt.Tool,
				"content":         evt.Content,
				"tool_call_id":    evt.ToolCallID,
				"conversation_id": convID,
			})
		case "tool_output":
			writeJSON(map[string]any{
				"type":            "tool_output",
				"tool":            evt.Tool,
				"content":         evt.Content,
				"tool_call_id":    evt.ToolCallID,
				"conversation_id": convID,
			})
		case "approval_required":
			writeJSON(map[string]any{
				"type":            "approval_required",
				"tool":            evt.Tool,
				"tool_call_id":    evt.ToolCallID,
				"data":            evt.Data,
				"conversation_id": convID,
			})
		case "error":
			writeJSON(map[string]any{
				"type":            "error",
				"content":         evt.Content,
				"conversation_id": convID,
			})
			return
		case "done":
			if fullResponse != "" {
				asstID := fmt.Sprintf("msg_%d_1", time.Now().UnixNano())
				h.store.DB.Exec(
					"INSERT INTO messages (id, conversation_id, role, content, created_at) VALUES (?, ?, ?, ?, ?)",
					asstID, convID, "assistant", fullResponse, time.Now().UTC().Format(time.RFC3339),
				)
			}
			h.store.DB.Exec("UPDATE conversations SET updated_at = datetime('now') WHERE id = ?", convID)
			writeJSON(map[string]any{
				"type":            "done",
				"conversation_id": convID,
			})
		}
	}
}

func (h *Handler) handleApprovalResponse(msg *WSMessage) {
	if msg.ToolCallID == "" || msg.Approved == nil {
		h.logger.Error("approval_response missing fields", "tool_call_id", msg.ToolCallID)
		return
	}
	h.engine.ResolveApproval(msg.ToolCallID, *msg.Approved)
}

func (h *Handler) handleOutputSubscription(ctx context.Context, msg *WSMessage, writeJSON func(v any)) {
	tcID := msg.ToolCallID
	if tcID == "" {
		return
	}

	exec, ok := h.engine.ExecMgr().Get(tcID)
	if !ok {
		writeJSON(map[string]any{
			"type":         "output_snapshot",
			"tool_call_id": tcID,
			"lines":        []string{},
			"finished":     true,
		})
		return
	}

	snapshot, liveCh, unsub := exec.Subscribe()

	writeJSON(map[string]any{
		"type":         "output_snapshot",
		"tool_call_id": tcID,
		"lines":        snapshot,
		"finished":     exec.IsFinished(),
	})

	if liveCh == nil {
		return
	}
	defer unsub()

	for {
		select {
		case <-ctx.Done():
			return
		case line, ok := <-liveCh:
			if !ok {
				writeJSON(map[string]any{
					"type":         "output_finished",
					"tool_call_id": tcID,
					"exit_code":    exec.ExitCode(),
				})
				return
			}
			writeJSON(map[string]any{
				"type":         "output_line",
				"tool_call_id": tcID,
				"line":         line,
			})
		}
	}
}

func (h *Handler) loadHistory(convID string) []agent.Message {
	if convID == "" {
		return nil
	}

	rows, err := h.store.DB.Query(
		"SELECT role, content, tool_calls, tool_call_id, tool_name FROM messages WHERE conversation_id = ? ORDER BY created_at ASC",
		convID,
	)
	if err != nil {
		h.logger.Error("load history", "error", err)
		return nil
	}
	defer rows.Close()

	var msgs []agent.Message
	for rows.Next() {
		var role string
		var content, toolCalls, toolCallID, toolName *string
		if err := rows.Scan(&role, &content, &toolCalls, &toolCallID, &toolName); err != nil {
			continue
		}

		switch role {
		case "system":
		case "user":
			if content != nil {
				msgs = append(msgs, agent.Message{Role: "user", Content: *content})
			}
		case "assistant":
			m := agent.Message{Role: "assistant"}
			if content != nil {
				m.Content = *content
			}
			if toolCalls != nil && *toolCalls != "" {
				var tcs []agent.ToolCall
				if err := json.Unmarshal([]byte(*toolCalls), &tcs); err == nil {
					m.ToolCalls = tcs
				}
			}
			msgs = append(msgs, m)
		case "tool":
			if toolCallID != nil && toolName != nil && content != nil {
				msgs = append(msgs, agent.Message{
					Role:       "tool",
					ToolCallID: *toolCallID,
					Content:    *content,
					Name:       *toolName,
				})
			}
		}
	}

	h.store.DB.Exec(
		"UPDATE conversations SET title = (SELECT substr(content, 1, 80) FROM messages WHERE conversation_id = ? AND role = 'user' ORDER BY created_at ASC LIMIT 1), updated_at = datetime('now') WHERE id = ? AND (title = '' OR title IS NULL)",
		convID, convID,
	)

	return msgs
}

func (h *Handler) storeToolMsg(convID, toolName, content, toolCallID string) {
	if convID == "" {
		return
	}
	id := fmt.Sprintf("msg_%d", time.Now().UnixNano())
	h.store.DB.Exec(
		"INSERT INTO messages (id, conversation_id, role, content, tool_call_id, tool_name, created_at) VALUES (?, ?, 'tool', ?, ?, ?, ?)",
		id, convID, content, toolCallID, toolName, time.Now().UTC().Format(time.RFC3339),
	)
}

func (h *Handler) storeToolCalls(convID string, data any) {
	if convID == "" {
		return
	}
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	id := fmt.Sprintf("msg_%d", time.Now().UnixNano())
	h.store.DB.Exec(
		"INSERT INTO messages (id, conversation_id, role, tool_calls, created_at) VALUES (?, ?, 'assistant', ?, ?)",
		id, convID, string(b), time.Now().UTC().Format(time.RFC3339),
	)
}

func FiberListConversations(c fiber.Ctx, store *db.Store) error {
	rows, err := store.DB.Query("SELECT id, title, model, created_at, updated_at FROM conversations ORDER BY updated_at DESC LIMIT 50")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	type Conv struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Model     string `json:"model"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}
	var convs []Conv
	for rows.Next() {
		var cv Conv
		rows.Scan(&cv.ID, &cv.Title, &cv.Model, &cv.CreatedAt, &cv.UpdatedAt)
		convs = append(convs, cv)
	}
	return c.JSON(convs)
}

func FiberGetConversation(c fiber.Ctx, store *db.Store) error {
	id := c.Params("id")
	rows, err := store.DB.Query(
		"SELECT id, conversation_id, role, content, tool_calls, tool_call_id, tool_name, created_at FROM messages WHERE conversation_id = ? ORDER BY created_at ASC",
		id,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	type Msg struct {
		ID             string  `json:"id"`
		ConversationID string  `json:"conversation_id"`
		Role           string  `json:"role"`
		Content        *string `json:"content"`
		ToolCalls      *string `json:"tool_calls"`
		ToolCallID     *string `json:"tool_call_id"`
		ToolName       *string `json:"tool_name"`
		CreatedAt      string  `json:"created_at"`
	}
	var msgs []Msg
	for rows.Next() {
		var m Msg
		rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.ToolCalls, &m.ToolCallID, &m.ToolName, &m.CreatedAt)
		msgs = append(msgs, m)
	}
	return c.JSON(msgs)
}

func FiberDeleteConversation(c fiber.Ctx, store *db.Store) error {
	id := c.Params("id")
	_, err := store.DB.Exec("DELETE FROM conversations WHERE id = ?", id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"status": "deleted"})
}
