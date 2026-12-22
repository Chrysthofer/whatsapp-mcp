package main

import (
	"testing"
	"time"
)

// Read-only fork: chats.last_event_time follows every stanza, stored or not,
// while last_message_time keeps upstream #229's rule (stored rows only).
func TestTouchChatEventKeepsLastMessageTime(t *testing.T) {
	store := newTestMessageStore(t)
	if err := ensureColumn(store.db, "chats", "last_event_time", "TIMESTAMP"); err != nil {
		t.Fatalf("ensureColumn: %v", err)
	}
	jid := "5511999999999@s.whatsapp.net"
	stored := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)
	later := stored.Add(2 * time.Hour)
	earlier := stored.Add(-2 * time.Hour)

	if err := store.StoreChat(jid, "Fulano", stored); err != nil {
		t.Fatalf("StoreChat: %v", err)
	}
	if err := store.TouchChatEvent(jid, later); err != nil {
		t.Fatalf("TouchChatEvent: %v", err)
	}
	if err := store.TouchChatEvent(jid, earlier); err != nil {
		t.Fatalf("TouchChatEvent (older): %v", err)
	}

	var lastMessage, lastEvent time.Time
	if err := store.db.QueryRow(
		"SELECT last_message_time, last_event_time FROM chats WHERE jid = ?", jid,
	).Scan(&lastMessage, &lastEvent); err != nil {
		t.Fatalf("query: %v", err)
	}
	if !lastMessage.Equal(stored) {
		t.Errorf("last_message_time = %v, want %v (only stored rows move it)", lastMessage, stored)
	}
	if !lastEvent.Equal(later) {
		t.Errorf("last_event_time = %v, want %v (newest event, never moved back)", lastEvent, later)
	}
}

func TestTouchChatEventCreatesNoChat(t *testing.T) {
	store := newTestMessageStore(t)
	if err := ensureColumn(store.db, "chats", "last_event_time", "TIMESTAMP"); err != nil {
		t.Fatalf("ensureColumn: %v", err)
	}
	if err := store.TouchChatEvent("5511888888888@s.whatsapp.net", time.Now()); err != nil {
		t.Fatalf("TouchChatEvent: %v", err)
	}
	var n int
	if err := store.db.QueryRow("SELECT COUNT(*) FROM chats").Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Errorf("chats rows = %d, want 0: a bare event must not create a chat (upstream #229)", n)
	}
}
