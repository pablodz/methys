package tools

import (
	"context"
	"sync"
	"time"
)

type Execution struct {
	ToolCallID    string
	ToolName      string
	Cancel        context.CancelFunc
	startedAt     time.Time
	finishedAt    *time.Time
	exitCode      int
	finished      bool
	stoppedByUser bool

	mu          sync.RWMutex
	lines       []string
	subscribers map[chan string]struct{}
}

func newExecution(toolCallID, toolName string, cancel context.CancelFunc) *Execution {
	return &Execution{
		ToolCallID:  toolCallID,
		ToolName:    toolName,
		Cancel:      cancel,
		startedAt:   time.Now(),
		lines:       make([]string, 0, 256),
		subscribers: make(map[chan string]struct{}),
	}
}

func (e *Execution) AppendLine(line string) {
	e.mu.Lock()
	e.lines = append(e.lines, line)
	if len(e.lines) > 2000 {
		e.lines = e.lines[len(e.lines)-2000:]
	}
	// Copy subscribers to avoid holding lock during send
	subs := make([]chan string, 0, len(e.subscribers))
	for ch := range e.subscribers {
		subs = append(subs, ch)
	}
	e.mu.Unlock()

	for _, ch := range subs {
		select {
		case ch <- line:
		default:
		}
	}
}

func (e *Execution) Finish(code int) {
	e.mu.Lock()
	now := time.Now()
	e.finishedAt = &now
	e.exitCode = code
	e.finished = true
	// Close all subscriber channels
	for ch := range e.subscribers {
		close(ch)
	}
	e.subscribers = nil
	e.mu.Unlock()
}

// Subscribe returns all accumulated lines and a channel for live updates.
// Returns (snapshot, liveCh, unsubscribeFunc).
func (e *Execution) Subscribe() ([]string, chan string, func()) {
	e.mu.Lock()
	defer e.mu.Unlock()

	snapshot := make([]string, len(e.lines))
	copy(snapshot, e.lines)

	if e.finished {
		return snapshot, nil, nil
	}

	ch := make(chan string, 64)
	e.subscribers[ch] = struct{}{}
	unsub := func() {
		e.mu.Lock()
		delete(e.subscribers, ch)
		e.mu.Unlock()
	}
	return snapshot, ch, unsub
}

func (e *Execution) IsFinished() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.finished
}

func (e *Execution) ExitCode() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.exitCode
}

func (e *Execution) Lines() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]string{}, e.lines...)
}

func (e *Execution) Stop() {
	e.mu.Lock()
	e.stoppedByUser = true
	e.mu.Unlock()
	e.Cancel()
}

func (e *Execution) WasStoppedByUser() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.stoppedByUser
}

type ExecutionManager struct {
	mu    sync.RWMutex
	execs map[string]*Execution // toolCallID -> execution
}

func NewExecutionManager() *ExecutionManager {
	return &ExecutionManager{
		execs: make(map[string]*Execution),
	}
}

func (m *ExecutionManager) Start(toolCallID, toolName string, cancel context.CancelFunc) *Execution {
	exec := newExecution(toolCallID, toolName, cancel)
	m.mu.Lock()
	// Cancel previous execution with same ID if any
	if old, ok := m.execs[toolCallID]; ok {
		old.Cancel()
	}
	m.execs[toolCallID] = exec
	m.mu.Unlock()
	return exec
}

func (m *ExecutionManager) Get(toolCallID string) (*Execution, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	exec, ok := m.execs[toolCallID]
	return exec, ok
}

func (m *ExecutionManager) Remove(toolCallID string) {
	m.mu.Lock()
	delete(m.execs, toolCallID)
	m.mu.Unlock()
}

func (m *ExecutionManager) Stop(toolCallID string) {
	m.mu.RLock()
	exec, ok := m.execs[toolCallID]
	m.mu.RUnlock()
	if ok {
		exec.Stop()
	}
}

func (m *ExecutionManager) CancelOther(skipToolCallID string) {
	m.mu.Lock()
	for id, exec := range m.execs {
		if id != skipToolCallID {
			exec.Cancel()
		}
	}
	m.mu.Unlock()
}
