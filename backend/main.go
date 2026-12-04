package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

type ctxKey string

const requestIDKey ctxKey = "request_id"

type Rekening struct {
	ID            int64     `json:"id"`
	NomorRekening string    `json:"nomor_rekening"`
	NamaNasabah   string    `json:"nama_nasabah"`
	JenisAkad     string    `json:"jenis_akad"`
	KodeCabang    string    `json:"kode_cabang"`
	Saldo         int64     `json:"saldo"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type RekeningInput struct {
	NomorRekening string `json:"nomor_rekening"`
	NamaNasabah   string `json:"nama_nasabah"`
	JenisAkad     string `json:"jenis_akad"`
	KodeCabang    string `json:"kode_cabang"`
	Saldo         int64  `json:"saldo"`
	Status        string `json:"status"`
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

var (
	logger       *slog.Logger
	db           *sql.DB
	instanceName string
	rekeningRegex = regexp.MustCompile(`^[0-9]{8,20}$`)
)

func generateRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}

func getRequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok && v != "" {
		return v
	}
	return "unknown"
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, ctx context.Context, status int, msg string) {
	writeJSON(w, status, map[string]any{
		"error":      msg,
		"request_id": getRequestID(ctx),
	})
}

func validateRekening(in *RekeningInput, isUpdate bool) string {
	in.NomorRekening = strings.TrimSpace(in.NomorRekening)
	in.NamaNasabah = strings.TrimSpace(in.NamaNasabah)
	in.JenisAkad = strings.TrimSpace(in.JenisAkad)
	in.KodeCabang = strings.ToUpper(strings.TrimSpace(in.KodeCabang))
	in.Status = strings.ToUpper(strings.TrimSpace(in.Status))

	if !isUpdate && !rekeningRegex.MatchString(in.NomorRekening) {
		return "nomor_rekening wajib berupa 8-20 digit angka"
	}
	if len(in.NamaNasabah) < 3 {
		return "nama_nasabah minimal 3 karakter"
	}
	switch in.JenisAkad {
	case "Wadiah", "Mudharabah", "Murabahah", "Musyarakah":
	default:
		return "jenis_akad harus salah satu dari: Wadiah, Mudharabah, Murabahah, Musyarakah"
	}
	if len(in.KodeCabang) < 3 {
		return "kode_cabang wajib diisi (contoh: CBG-BGR)"
	}
	if in.Saldo < 0 {
		return "saldo tidak boleh bernilai negatif"
	}
	if in.Status == "" {
		in.Status = "AKTIF"
	}
	if in.Status != "AKTIF" && in.Status != "NONAKTIF" {
		return "status harus AKTIF atau NONAKTIF"
	}
	return ""
}

func loggingAndCORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = generateRequestID()
		}
		w.Header().Set("X-Request-ID", reqID)
		w.Header().Set("X-Served-By", instanceName)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Request-ID")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		ctx := context.WithValue(r.Context(), requestIDKey, reqID)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r.WithContext(ctx))

		logger.Info("http_request",
			"request_id", reqID,
			"instance", instanceName,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func handleHealthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		logger.Error("healthz_failed", "request_id", getRequestID(r.Context()), "error", err.Error())
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status":   "unhealthy",
			"database": "disconnected",
			"instance": instanceName,
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"database": "connected",
		"instance": instanceName,
	})
}

func handleListRekening(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := db.QueryContext(ctx, `
		SELECT id, nomor_rekening, nama_nasabah, jenis_akad, kode_cabang, saldo, status, created_at, updated_at
		FROM rekening
		ORDER BY id ASC
	`)
	if err != nil {
		logger.Error("query_list_failed", "request_id", getRequestID(ctx), "error", err.Error())
		writeError(w, ctx, http.StatusInternalServerError, "gagal mengambil daftar rekening")
		return
	}
	defer rows.Close()

	list := make([]Rekening, 0)
	for rows.Next() {
		var item Rekening
		if err := rows.Scan(
			&item.ID, &item.NomorRekening, &item.NamaNasabah,
			&item.JenisAkad, &item.KodeCabang, &item.Saldo,
			&item.Status, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			logger.Error("scan_row_failed", "request_id", getRequestID(ctx), "error", err.Error())
			writeError(w, ctx, http.StatusInternalServerError, "gagal membaca data rekening")
			return
		}
		list = append(list, item)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data":       list,
		"instance":   instanceName,
		"request_id": getRequestID(ctx),
	})
}

func handleGetRekening(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, ctx, http.StatusBadRequest, "id rekening tidak valid")
		return
	}

	var item Rekening
	err = db.QueryRowContext(ctx, `
		SELECT id, nomor_rekening, nama_nasabah, jenis_akad, kode_cabang, saldo, status, created_at, updated_at
		FROM rekening
		WHERE id = $1
	`, id).Scan(
		&item.ID, &item.NomorRekening, &item.NamaNasabah,
		&item.JenisAkad, &item.KodeCabang, &item.Saldo,
		&item.Status, &item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, ctx, http.StatusNotFound, "rekening tidak ditemukan")
		return
	}
	if err != nil {
		logger.Error("query_detail_failed", "request_id", getRequestID(ctx), "error", err.Error())
		writeError(w, ctx, http.StatusInternalServerError, "gagal mengambil detail rekening")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data":       item,
		"instance":   instanceName,
		"request_id": getRequestID(ctx),
	})
}

func handleCreateRekening(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in RekeningInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, ctx, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	if msg := validateRekening(&in, false); msg != "" {
		logger.Warn("validation_failed", "request_id", getRequestID(ctx), "reason", msg)
		writeError(w, ctx, http.StatusBadRequest, msg)
		return
	}

	var created Rekening
	err := db.QueryRowContext(ctx, `
		INSERT INTO rekening (nomor_rekening, nama_nasabah, jenis_akad, kode_cabang, saldo, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, nomor_rekening, nama_nasabah, jenis_akad, kode_cabang, saldo, status, created_at, updated_at
	`, in.NomorRekening, in.NamaNasabah, in.JenisAkad, in.KodeCabang, in.Saldo, in.Status).Scan(
		&created.ID, &created.NomorRekening, &created.NamaNasabah,
		&created.JenisAkad, &created.KodeCabang, &created.Saldo,
		&created.Status, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			writeError(w, ctx, http.StatusConflict, "nomor_rekening sudah terdaftar")
			return
		}
		logger.Error("insert_failed", "request_id", getRequestID(ctx), "error", err.Error())
		writeError(w, ctx, http.StatusInternalServerError, "gagal menyimpan rekening baru")
		return
	}

	logger.Info("rekening_created",
		"request_id", getRequestID(ctx),
		"rekening_id", created.ID,
		"nomor_rekening", created.NomorRekening,
		"jenis_akad", created.JenisAkad,
	)

	writeJSON(w, http.StatusCreated, map[string]any{
		"data":       created,
		"instance":   instanceName,
		"request_id": getRequestID(ctx),
	})
}

func handleUpdateRekening(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, ctx, http.StatusBadRequest, "id rekening tidak valid")
		return
	}

	var in RekeningInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, ctx, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	if msg := validateRekening(&in, true); msg != "" {
		logger.Warn("validation_failed", "request_id", getRequestID(ctx), "reason", msg)
		writeError(w, ctx, http.StatusBadRequest, msg)
		return
	}

	var updated Rekening
	err = db.QueryRowContext(ctx, `
		UPDATE rekening
		SET nama_nasabah = $1,
		    jenis_akad = $2,
		    kode_cabang = $3,
		    saldo = $4,
		    status = $5,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING id, nomor_rekening, nama_nasabah, jenis_akad, kode_cabang, saldo, status, created_at, updated_at
	`, in.NamaNasabah, in.JenisAkad, in.KodeCabang, in.Saldo, in.Status, id).Scan(
		&updated.ID, &updated.NomorRekening, &updated.NamaNasabah,
		&updated.JenisAkad, &updated.KodeCabang, &updated.Saldo,
		&updated.Status, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, ctx, http.StatusNotFound, "rekening tidak ditemukan")
		return
	}
	if err != nil {
		logger.Error("update_failed", "request_id", getRequestID(ctx), "error", err.Error())
		writeError(w, ctx, http.StatusInternalServerError, "gagal memperbarui rekening")
		return
	}

	logger.Info("rekening_updated",
		"request_id", getRequestID(ctx),
		"rekening_id", updated.ID,
		"saldo", updated.Saldo,
		"status", updated.Status,
	)

	writeJSON(w, http.StatusOK, map[string]any{
		"data":       updated,
		"instance":   instanceName,
		"request_id": getRequestID(ctx),
	})
}

func handleDeleteRekening(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, ctx, http.StatusBadRequest, "id rekening tidak valid")
		return
	}

	res, err := db.ExecContext(ctx, `DELETE FROM rekening WHERE id = $1`, id)
	if err != nil {
		logger.Error("delete_failed", "request_id", getRequestID(ctx), "error", err.Error())
		writeError(w, ctx, http.StatusInternalServerError, "gagal menghapus rekening")
		return
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, ctx, http.StatusNotFound, "rekening tidak ditemukan")
		return
	}

	logger.Info("rekening_deleted", "request_id", getRequestID(ctx), "rekening_id", id)

	writeJSON(w, http.StatusOK, map[string]any{
		"message":    "rekening berhasil dihapus",
		"id":         id,
		"instance":   instanceName,
		"request_id": getRequestID(ctx),
	})
}

func connectDBWithRetry(dsn string) (*sql.DB, error) {
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	for i := 1; i <= 15; i++ {
		if err = conn.Ping(); err == nil {
			return conn, nil
		}
		logger.Warn("waiting_for_postgres", "attempt", i, "error", err.Error())
		time.Sleep(2 * time.Second)
	}
	return nil, err
}

func main() {
	logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	instanceName, _ = os.Hostname()
	if instanceName == "" {
		instanceName = "bank-api"
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logger.Error("missing_env", "variable", "DATABASE_URL")
		os.Exit(1)
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	var err error
	db, err = connectDBWithRetry(dsn)
	if err != nil {
		logger.Error("db_connection_failed", "error", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /api/healthz", handleHealthz)
	mux.HandleFunc("GET /api/rekening", handleListRekening)
	mux.HandleFunc("GET /api/rekening/{id}", handleGetRekening)
	mux.HandleFunc("POST /api/rekening", handleCreateRekening)
	mux.HandleFunc("PUT /api/rekening/{id}", handleUpdateRekening)
	mux.HandleFunc("DELETE /api/rekening/{id}", handleDeleteRekening)

	logger.Info("server_started", "port", port, "instance", instanceName)
	if err := http.ListenAndServe(":"+port, loggingAndCORSMiddleware(mux)); err != nil {
		logger.Error("server_stopped", "error", err.Error())
		os.Exit(1)
	}
}
