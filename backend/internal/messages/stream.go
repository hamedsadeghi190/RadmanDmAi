package messages

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/hamedsadeghi190/RadmanDmAi/backend/internal/auth"
)

type streamCursor struct {
	CreatedAt time.Time
	ID        string
}

type streamMessage struct {
	ID                string     `json:"id"`
	AccountID         string     `json:"accountId"`
	AccountUsername   string     `json:"accountUsername"`
	ExternalMessageID string     `json:"externalMessageId"`
	SenderID          string     `json:"senderId"`
	Text              string     `json:"text"`
	SentAt            *time.Time `json:"sentAt"`
	Status            string     `json:"status"`
	AttachmentCount   int        `json:"attachmentCount"`
	CreatedAt         time.Time  `json:"-"`
}

var streamSlots = make(chan struct{}, 128)
var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func encodeStreamCursor(v streamCursor) string {
	raw := v.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + v.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeStreamCursor(raw string) (streamCursor, error) {
	var cursor streamCursor
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return cursor, err
	}
	parts := strings.SplitN(string(decoded), "|", 2)
	if len(parts) != 2 || !uuidPattern.MatchString(parts[1]) {
		return cursor, fmt.Errorf("invalid stream cursor")
	}
	cursor.CreatedAt, err = time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return cursor, err
	}
	cursor.ID = parts[1]
	return cursor, nil
}

func (h Handler) stream(w http.ResponseWriter, r *http.Request) {
	select {
	case streamSlots <- struct{}{}:
		defer func() { <-streamSlots }()
	default:
		w.Header().Set("Retry-After", "10")
		writeError(w, http.StatusServiceUnavailable, "stream_capacity_reached")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming_not_supported")
		return
	}
	userID := auth.UserIDFromContext(r.Context())
	var cursor streamCursor
	if raw := r.Header.Get("Last-Event-ID"); raw != "" {
		parsed, err := decodeStreamCursor(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_event_cursor")
			return
		}
		cursor = parsed
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		err := h.DB.QueryRowContext(ctx, "SELECT now()").Scan(&cursor.CreatedAt)
		cancel()
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "message_stream_unavailable")
			return
		}
		cursor.ID = "00000000-0000-0000-0000-000000000000"
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	poll := time.NewTicker(2 * time.Second)
	defer poll.Stop()
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": keep-alive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-poll.C:
			next, err := h.readStreamMessages(r.Context(), userID, cursor, 100)
			if err != nil {
				return
			}
			for _, item := range next {
				id := encodeStreamCursor(streamCursor{CreatedAt: item.CreatedAt, ID: item.ID})
				payload, err := json.Marshal(item)
				if err != nil {
					continue
				}
				if _, err := fmt.Fprintf(w, "id: %s\nevent: message\ndata: %s\n\n", id, payload); err != nil {
					return
				}
				cursor = streamCursor{CreatedAt: item.CreatedAt, ID: item.ID}
			}
			if len(next) > 0 {
				flusher.Flush()
			}
		}
	}
}

func (h Handler) readStreamMessages(ctx context.Context, userID string, cursor streamCursor, limit int) ([]streamMessage, error) {
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := h.DB.QueryContext(queryCtx, `
		SELECT m.id::text, m.instagram_account_id::text, a.username,
		       m.external_message_id, m.sender_id, m.message_text, m.sent_at,
		       m.processing_status, m.created_at,
		       (SELECT count(*) FROM instagram_message_attachments x WHERE x.message_id=m.id)
		FROM instagram_messages m
		JOIN instagram_accounts a ON a.id=m.instagram_account_id
		WHERE m.user_id=$1 AND (m.created_at,m.id) > ($2,$3::uuid)
		ORDER BY m.created_at ASC,m.id ASC
		LIMIT $4`, userID, cursor.CreatedAt, cursor.ID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]streamMessage, 0)
	for rows.Next() {
		var item streamMessage
		if err := rows.Scan(&item.ID, &item.AccountID, &item.AccountUsername,
			&item.ExternalMessageID, &item.SenderID, &item.Text, &item.SentAt,
			&item.Status, &item.CreatedAt, &item.AttachmentCount); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
