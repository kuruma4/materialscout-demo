package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type server struct{ db *sql.DB }

type material struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Specification string `json:"specification"`
	Unit          string `json:"unit"`
}
type offer struct {
	ID           int     `json:"id"`
	Supplier     string  `json:"supplier"`
	Material     string  `json:"material"`
	Price        float64 `json:"price"`
	Quantity     int     `json:"quantity"`
	DeliveryDays int     `json:"deliveryDays"`
	QualityScore int     `json:"qualityScore"`
	Status       string  `json:"status"`
}

type searchRequest struct {
	Query string `json:"query"`
	Q     string `json:"q"`
}

func main() {
	db, err := sql.Open("postgres", databaseURL())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := waitForDB(ctx, db); err != nil {
		log.Fatal(err)
	}
	if err := migrate(db); err != nil {
		log.Fatal(err)
	}
	s := &server{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /api/dashboard", s.dashboard)
	mux.HandleFunc("GET /api/materials", s.materials)
	mux.HandleFunc("GET /api/offers", s.offers)
	mux.HandleFunc("POST /api/search", s.search)
	addr := ":" + env("PORT", "8080")
	log.Printf("MaterialScout API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, cors(mux)))
}

func databaseURL() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	return "host=" + env("PGHOST", "localhost") + " port=" + env("PGPORT", "5432") + " user=" + env("PGUSER", "materialscout") + " password=" + env("PGPASSWORD", "materialscout") + " dbname=" + env("PGDATABASE", "materialscout") + " sslmode=" + env("PGSSLMODE", "disable")
}
func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
func waitForDB(ctx context.Context, db *sql.DB) error {
	for {
		if err := db.PingContext(ctx); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return errors.New("database unavailable: " + ctx.Err().Error())
		case <-time.After(time.Second):
		}
	}
}
func migrate(db *sql.DB) error {
	dir := env("MIGRATIONS_DIR", "migrations")
	files := []string{"001_init.sql", "002_seed.sql"}
	for _, name := range files {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if _, err = db.Exec(string(b)); err != nil {
			return err
		}
	}
	return nil
}
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func jsonResponse(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
func (s *server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.db.PingContext(r.Context()); err != nil {
		http.Error(w, `{"status":"down"}`, http.StatusServiceUnavailable)
		return
	}
	jsonResponse(w, map[string]string{"status": "ok"})
}
func (s *server) materials(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	query := `SELECT id,name,specification,unit FROM materials WHERE ($1='' OR name ILIKE '%'||$1||'%' OR specification ILIKE '%'||$1||'%') ORDER BY id`
	rows, err := s.db.QueryContext(r.Context(), query, q)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	out := []material{}
	for rows.Next() {
		var m material
		if err := rows.Scan(&m.ID, &m.Name, &m.Specification, &m.Unit); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		out = append(out, m)
	}
	jsonResponse(w, out)
}
func (s *server) offers(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	query := `SELECT o.id,s.name,m.name,o.price,o.quantity,o.delivery_days,o.quality_score,o.status FROM offers o JOIN suppliers s ON s.id=o.supplier_id JOIN materials m ON m.id=o.material_id WHERE ($1='' OR m.name ILIKE '%'||$1||'%' OR m.specification ILIKE '%'||$1||'%') ORDER BY o.price LIMIT 100`
	rows, err := s.db.QueryContext(r.Context(), query, q)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	out := []offer{}
	for rows.Next() {
		var o offer
		if err := rows.Scan(&o.ID, &o.Supplier, &o.Material, &o.Price, &o.Quantity, &o.DeliveryDays, &o.QualityScore, &o.Status); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		out = append(out, o)
	}
	jsonResponse(w, out)
}
func (s *server) search(w http.ResponseWriter, r *http.Request) {
	var req searchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	q := strings.TrimSpace(req.Query)
	if q == "" {
		q = strings.TrimSpace(req.Q)
	}
	if q == "" {
		http.Error(w, "query is required", 400)
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `SELECT o.id,s.name,m.name,o.price,o.quantity,o.delivery_days,o.quality_score,o.status FROM offers o JOIN suppliers s ON s.id=o.supplier_id JOIN materials m ON m.id=o.material_id WHERE m.name ILIKE '%'||$1||'%' OR m.specification ILIKE '%'||$1||'%' ORDER BY o.price LIMIT 100`, q)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	out := []offer{}
	for rows.Next() {
		var o offer
		if err := rows.Scan(&o.ID, &o.Supplier, &o.Material, &o.Price, &o.Quantity, &o.DeliveryDays, &o.QualityScore, &o.Status); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		out = append(out, o)
	}
	_, _ = s.db.ExecContext(r.Context(), `INSERT INTO search_history(query,results_count) VALUES($1,$2)`, q, len(out))
	jsonResponse(w, map[string]any{"query": q, "offers": out})
}
func (s *server) dashboard(w http.ResponseWriter, r *http.Request) {
	var materials, suppliers, offers, requests int
	err := s.db.QueryRowContext(r.Context(), `SELECT (SELECT count(*) FROM materials),(SELECT count(*) FROM suppliers),(SELECT count(*) FROM offers),(SELECT count(*) FROM requests)`).Scan(&materials, &suppliers, &offers, &requests)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	jsonResponse(w, map[string]int{"materials": materials, "suppliers": suppliers, "offers": offers, "requests": requests, "activeRequests": requests})
}
