package db

import (
	"os"
	"testing"
)

func TestOpenAndMigrate(t *testing.T) {
	path := "/tmp/methys_test.db"
	os.Remove(path)

	store, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()
	defer os.Remove(path)

	var count int
	err = store.DB.QueryRow("SELECT COUNT(*) FROM conversations").Scan(&count)
	if err != nil {
		t.Fatalf("conversations table: %v", err)
	}

	err = store.DB.QueryRow("SELECT COUNT(*) FROM messages").Scan(&count)
	if err != nil {
		t.Fatalf("messages table: %v", err)
	}

	err = store.DB.QueryRow("SELECT COUNT(*) FROM tool_executions").Scan(&count)
	if err != nil {
		t.Fatalf("tool_executions table: %v", err)
	}

	_, err = store.DB.Exec("INSERT INTO conversations (id, title, model) VALUES ('test1', 'test', 'deepseek')")
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	_, err = store.DB.Exec("INSERT INTO messages (id, conversation_id, role, content) VALUES ('msg1', 'test1', 'user', 'hello')")
	if err != nil {
		t.Fatalf("insert message: %v", err)
	}

	var content string
	err = store.DB.QueryRow("SELECT content FROM messages WHERE id = 'msg1'").Scan(&content)
	if err != nil {
		t.Fatalf("query message: %v", err)
	}
	if content != "hello" {
		t.Fatalf("expected 'hello', got '%s'", content)
	}

	// Test FK cascade
	_, err = store.DB.Exec("DELETE FROM conversations WHERE id = 'test1'")
	if err != nil {
		t.Fatalf("delete conversation: %v", err)
	}

	err = store.DB.QueryRow("SELECT COUNT(*) FROM messages WHERE conversation_id = 'test1'").Scan(&count)
	if err != nil {
		t.Fatalf("count messages: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 messages after cascade, got %d", count)
	}
}

func TestReopenPreservesData(t *testing.T) {
	path := "/tmp/methys_reopen.db"
	os.Remove(path)

	store1, err := Open(path)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	store1.DB.Exec("INSERT INTO conversations (id, title, model) VALUES ('c1', 'test', 'deepseek')")
	store1.Close()

	store2, err := Open(path)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	defer store2.Close()
	defer os.Remove(path)

	var count int
	store2.DB.QueryRow("SELECT COUNT(*) FROM conversations").Scan(&count)
	if count != 1 {
		t.Fatalf("expected 1 conversation, got %d", count)
	}
}

func TestOpenNoDir(t *testing.T) {
	path := "/tmp/methys_nodir/sub/db.db"
	os.RemoveAll("/tmp/methys_nodir")

	store, err := Open(path)
	if err != nil {
		t.Fatalf("Open with missing dirs: %v", err)
	}
	defer store.Close()
	defer os.RemoveAll("/tmp/methys_nodir")
}
