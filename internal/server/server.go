package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/crz0614/assetledger/internal/audit"
	"github.com/crz0614/assetledger/internal/hashutil"
	"github.com/crz0614/assetledger/internal/ledger"
	"github.com/crz0614/assetledger/internal/model"
	"github.com/crz0614/assetledger/internal/report"
)

//go:embed web/*
var webFS embed.FS

type stored struct {
	Report *model.Report
}

// Server is the local web UI backend.
type Server struct {
	mu      sync.Mutex
	reports map[string]stored
	seq     int
}

func New() *Server {
	return &Server{reports: map[string]stored{}}
}

func ListenAndServe(addr string) error {
	s := New()
	return http.ListenAndServe(addr, s.Handler())
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/favicon.svg", http.StatusFound)
	})
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/scan", s.handleScan)
	mux.HandleFunc("/api/report/", s.handleReport)
	mux.HandleFunc("/api/ledger", s.handleLedger)
	mux.HandleFunc("/api/ledger/init", s.handleLedgerInit)
	mux.HandleFunc("/api/ledger/approve", s.handleLedgerApprove)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": audit.Version})
}

type scanRequest struct {
	Target string `json:"target"`
	Brand  string `json:"brand"`
	Client string `json:"client"`
	Lang   string `json:"lang"`
	Strict bool   `json:"strict"`
	Ledger string `json:"ledger"`
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	opts := model.ScanOptions{Brand: "AssetLedger", Lang: model.LangBilingual, LedgerPath: ledger.DefaultPath}
	var rep *model.Report
	var err error

	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid upload: "+err.Error())
			return
		}
		opts.Brand = first(r.FormValue("brand"), opts.Brand)
		opts.Client = r.FormValue("client")
		opts.Lang = first(r.FormValue("lang"), opts.Lang)
		opts.Strict = r.FormValue("strict") == "true" || r.FormValue("strict") == "1"
		opts.LedgerPath = first(r.FormValue("ledger"), opts.LedgerPath)
		target := strings.TrimSpace(r.FormValue("target"))
		file, hdr, ferr := r.FormFile("file")
		if ferr == nil {
			defer file.Close()
			data, rerr := io.ReadAll(io.LimitReader(file, 32<<20+1))
			if rerr != nil {
				writeErr(w, http.StatusBadRequest, rerr.Error())
				return
			}
			if len(data) > 32<<20 {
				writeErr(w, http.StatusBadRequest, "upload too large")
				return
			}
			rep, err = audit.ScanZipBytes(hdr.Filename, data, opts)
		} else if target != "" {
			opts.Target = target
			rep, err = audit.Scan(opts)
		} else {
			writeErr(w, http.StatusBadRequest, "provide a ZIP upload, local path, or URL")
			return
		}
	} else {
		var req scanRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		opts.Target = strings.TrimSpace(req.Target)
		opts.Brand = first(req.Brand, opts.Brand)
		opts.Client = req.Client
		opts.Lang = first(req.Lang, opts.Lang)
		opts.Strict = req.Strict
		opts.LedgerPath = first(req.Ledger, opts.LedgerPath)
		if opts.Target == "" {
			writeErr(w, http.StatusBadRequest, "target is required")
			return
		}
		rep, err = audit.Scan(opts)
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, friendlyScanError(err))
		return
	}
	id := s.store(rep)
	writeJSON(w, http.StatusOK, map[string]any{
		"id":     id,
		"report": rep,
		"html":   report.HTML(rep),
	})
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/report/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeErr(w, http.StatusNotFound, "missing report id")
		return
	}
	id := parts[0]
	s.mu.Lock()
	st, ok := s.reports[id]
	s.mu.Unlock()
	if !ok {
		writeErr(w, http.StatusNotFound, "report not found")
		return
	}
	format := "json"
	if len(parts) > 1 {
		format = parts[1]
	} else if q := r.URL.Query().Get("format"); q != "" {
		format = q
	}
	rep := st.Report
	if lang := r.URL.Query().Get("lang"); lang != "" {
		cp := *st.Report
		cp.Lang = lang
		rep = &cp
	}
	data, ctype, err := report.Render(rep, format)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", ctype)
	if format == "html" {
		w.Header().Set("Content-Disposition", "inline; filename=\"compliance-certificate.html\"")
	} else if format == "json" {
		w.Header().Set("Content-Disposition", "attachment; filename=\"assetledger-report.json\"")
	} else if format == "md" {
		w.Header().Set("Content-Disposition", "attachment; filename=\"assetledger-report.md\"")
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleLedger(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		path = ledger.DefaultPath
	}
	led, err := ledger.Load(path)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, led)
}

func (s *Server) handleLedgerInit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	path := ledger.DefaultPath
	if err := ledger.Init(path); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "initialized", "path": path})
}

func (s *Server) handleLedgerApprove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	license := r.FormValue("license")
	note := r.FormValue("note")
	ledPath := first(r.FormValue("ledger"), ledger.DefaultPath)
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 32<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	tmp, err := os.CreateTemp("", "assetledger-approve-*"+filepath.Ext(hdr.Filename))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	tmp.Close()
	rec, err := ledger.Approve(ledPath, tmpName, note, license)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	rec.Path = hdr.Filename
	rec.SHA256 = hashutil.SHA256Bytes(data)
	if led, loadErr := ledger.Load(ledPath); loadErr == nil {
		if stored, ok := led.Records[rec.SHA256]; ok {
			stored.Path = hdr.Filename
			led.Records[rec.SHA256] = stored
			_ = led.Save(ledPath)
		}
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) store(rep *model.Report) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	id := fmt.Sprintf("%d-%d", time.Now().Unix(), s.seq)
	s.reports[id] = stored{Report: rep}
	return id
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func first(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func friendlyScanError(err error) string {
	if err == nil {
		return ""
	}
	if os.IsNotExist(err) {
		return "Target not found. Check the local path, ZIP file, or URL and try again."
	}
	msg := err.Error()
	if strings.Contains(msg, "no such file or directory") {
		return "Target not found. Check the local path, ZIP file, or URL and try again."
	}
	return msg
}
