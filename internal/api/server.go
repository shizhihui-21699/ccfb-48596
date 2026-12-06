// Package api 提供配鱼顾问的 HTTP 接口与静态页面服务。
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"aquarium-advisor/internal/advisor"
	"aquarium-advisor/internal/catalog"
)

// Server 持有路由与静态资源。
type Server struct {
	mux      *http.ServeMux
	staticFS http.FileSystem
}

// New 创建 API 服务器；staticFS 为 Vue 构建产物根目录（可为 nil 仅跑 API）。
func New(staticFS http.FileSystem) *Server {
	s := &Server{mux: http.NewServeMux(), staticFS: staticFS}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/catalog", s.handleCatalog)
	s.mux.HandleFunc("POST /api/plan", s.handlePlan)
	s.mux.HandleFunc("/", s.handleStatic)
}

// Handler 返回 http.Handler。
func (s *Server) Handler() http.Handler {
	return logRequests(s.mux)
}

func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
		log.Printf("%s %s", r.Method, r.URL.Path)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "aquarium-advisor"})
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"species": catalog.SpeciesCatalog,
		"media":   catalog.MediaCatalog,
		"count":   len(catalog.SpeciesCatalog),
	})
}

func (s *Server) handlePlan(w http.ResponseWriter, r *http.Request) {
	var req advisor.PlanRequest
	dec := json.NewDecoder(r.Body)
	// 不使用 DisallowUnknownFields：允许调用方携带额外字段（如客户端版本、备注）。
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求 JSON 解析失败: "+err.Error())
		return
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

// handleStatic 提供嵌入的 Vue 页面；找不到的非 API 路径回退 index.html（SPA）。
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if s.staticFS == nil {
		writeError(w, http.StatusNotFound, "static assets not built")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}
	// 尝试直接打开请求文件。
	if f, err := s.staticFS.Open(path); err == nil {
		_ = f.Close()
		http.FileServer(s.staticFS).ServeHTTP(w, r)
		return
	}
	// 静态资源缺失（如客户端路由）→ 回退首页。
	r.URL.Path = "/"
	http.FileServer(s.staticFS).ServeHTTP(w, r)
}
