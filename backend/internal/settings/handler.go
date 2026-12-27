package settings

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/hamedsadeghi190/RadmanDmAi/backend/internal/auth"
)

type Handler struct { DB *sql.DB }

type Preferences struct {
	Locale string `json:"locale"`
	Theme string `json:"theme"`
	MediaRetentionDays int `json:"mediaRetentionDays"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type updateRequest struct {
	Locale string `json:"locale"`
	Theme string `json:"theme"`
	MediaRetentionDays int `json:"mediaRetentionDays"`
}

func (h Handler) Register(mux *http.ServeMux, requireAuth func(http.Handler) http.Handler) {
	mux.Handle("GET /api/v1/settings", requireAuth(http.HandlerFunc(h.get)))
	mux.Handle("PUT /api/v1/settings", requireAuth(http.HandlerFunc(h.update)))
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil { writeError(w, http.StatusServiceUnavailable, "service_unavailable"); return }
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second); defer cancel()
	userID := auth.UserIDFromContext(ctx)
	_, err := h.DB.ExecContext(ctx, `INSERT INTO user_settings(user_id) VALUES($1) ON CONFLICT(user_id) DO NOTHING`, userID)
	if err != nil { writeError(w, 500, "settings_unavailable"); return }
	var p Preferences
	err = h.DB.QueryRowContext(ctx, `SELECT locale,theme,media_retention_days,updated_at FROM user_settings WHERE user_id=$1`, userID).
		Scan(&p.Locale, &p.Theme, &p.MediaRetentionDays, &p.UpdatedAt)
	if err != nil { writeError(w, 500, "settings_unavailable"); return }
	writeJSON(w, 200, p)
}

func (h Handler) update(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil { writeError(w, http.StatusServiceUnavailable, "service_unavailable"); return }
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var in updateRequest
	if err := decoder.Decode(&in); err != nil { writeError(w, 400, "invalid_request_body"); return }
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, context.Canceled) && err == nil {
		writeError(w, 400, "invalid_request_body"); return
	}
	if !valid(in) { writeError(w, 400, "invalid_settings"); return }

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second); defer cancel()
	userID := auth.UserIDFromContext(ctx)
	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil { writeError(w, 500, "settings_update_failed"); return }
	defer tx.Rollback()
	var p Preferences
	err = tx.QueryRowContext(ctx, `
		INSERT INTO user_settings(user_id,locale,theme,media_retention_days)
		VALUES($1,$2,$3,$4)
		ON CONFLICT(user_id) DO UPDATE SET
			locale=EXCLUDED.locale, theme=EXCLUDED.theme,
			media_retention_days=EXCLUDED.media_retention_days, updated_at=now()
		RETURNING locale,theme,media_retention_days,updated_at`,
		userID, in.Locale, in.Theme, in.MediaRetentionDays).
		Scan(&p.Locale, &p.Theme, &p.MediaRetentionDays, &p.UpdatedAt)
	if err != nil { writeError(w, 500, "settings_update_failed"); return }
	metadata, _ := json.Marshal(map[string]any{
		"locale": p.Locale, "theme": p.Theme, "mediaRetentionDays": p.MediaRetentionDays,
	})
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO audit_logs(user_id,action,resource_type,resource_id,metadata)
		VALUES($1,'settings.updated','user_settings',$1,$2::jsonb)`, userID, string(metadata)); err != nil {
		writeError(w, 500, "settings_update_failed"); return
	}
	if err = tx.Commit(); err != nil { writeError(w, 500, "settings_update_failed"); return }
	writeJSON(w, 200, p)
}

func valid(in updateRequest) bool {
	localeOK := in.Locale == "en" || in.Locale == "fa"
	themeOK := in.Theme == "light" || in.Theme == "dark" || in.Theme == "system"
	return localeOK && themeOK && in.MediaRetentionDays >= 1 && in.MediaRetentionDays <= 3650
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
