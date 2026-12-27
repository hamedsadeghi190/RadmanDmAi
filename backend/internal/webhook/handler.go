package webhook

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Handler struct { DB *sql.DB; VerifyToken, AppSecret string; MaxBodyBytes int64 }

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method { case http.MethodGet: h.verify(w, r); case http.MethodPost: h.receive(w, r); default: w.Header().Set("Allow", "GET, POST"); http.Error(w, "method not allowed", http.StatusMethodNotAllowed) }
}
func (h Handler) verify(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query(); mode, token, challenge := q.Get("hub.mode"), q.Get("hub.verify_token"), q.Get("hub.challenge")
	if mode != "subscribe" || h.VerifyToken == "" || !constantTimeEqual(token, h.VerifyToken) || challenge == "" { http.Error(w, "forbidden", http.StatusForbidden); return }
	w.Header().Set("Content-Type", "text/plain; charset=utf-8"); w.WriteHeader(http.StatusOK); _, _ = io.WriteString(w, challenge)
}
func (h Handler) receive(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil { http.Error(w, "webhook persistence unavailable", http.StatusServiceUnavailable); return }
	limit := h.MaxBodyBytes; if limit <= 0 { limit = 1 << 20 }
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit)); if err != nil { http.Error(w, "invalid or oversized payload", http.StatusRequestEntityTooLarge); return }
	if !VerifySignature(h.AppSecret, body, r.Header.Get("X-Hub-Signature-256")) { http.Error(w, "invalid signature", http.StatusUnauthorized); return }
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil { http.Error(w, "invalid JSON", http.StatusBadRequest); return }
	if payload["object"] != "instagram" { http.Error(w, "unsupported webhook object", http.StatusBadRequest); return }
	sum := sha256.Sum256(body); eventKey := hex.EncodeToString(sum[:])
	ctx, cancel := timeContext(r); defer cancel()
	_, err = h.DB.ExecContext(ctx, `INSERT INTO instagram_webhook_events (event_key, object_type, payload, received_at) VALUES ($1, $2, $3::jsonb, now()) ON CONFLICT (event_key) DO NOTHING`, eventKey, "instagram", string(body))
	if err != nil { http.Error(w, "could not persist webhook", http.StatusServiceUnavailable); return }
	w.Header().Set("Content-Type", "application/json"); w.WriteHeader(http.StatusOK); _, _ = io.WriteString(w, `{"received":true}`)
}
func constantTimeEqual(a,b string) bool { if len(a)!=len(b) { return false }; var diff byte; for i:=range a { diff |= a[i]^b[i] }; return diff==0 }
func timeContext(r *http.Request) (interface{ Done() <-chan struct{}; Err() error; Deadline() (time.Time,bool); Value(any) any }, func()) { ctx,cancel:=context.WithTimeout(r.Context(), 5*time.Second); return ctx,cancel }
var _ = strconv.IntSize
var _ = strings.TrimSpace
