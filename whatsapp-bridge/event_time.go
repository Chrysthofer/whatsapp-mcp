package main

import "time"

// Read-only fork (branch somente-leitura): chats.last_event_time keeps the time
// of the newest stanza WhatsApp delivered for a chat, stored as a row or not.
//
// Upstream #229 moved last_message_time so it only advances for stored rows,
// which is right for list_chats. A gap check, though, compares "the newest
// event WhatsApp sent" with "the newest row the bridge kept", and needs the
// first half, which last_message_time no longer gives. This column is only
// updated, never inserted, so a bare protocol stanza still creates no chat.
func (store *MessageStore) TouchChatEvent(jid string, eventTime time.Time) error {
	_, err := store.db.Exec(
		`UPDATE chats SET last_event_time = ?
		WHERE jid = ? AND (last_event_time IS NULL OR last_event_time < ?)`,
		eventTime, jid, eventTime,
	)
	return err
}
