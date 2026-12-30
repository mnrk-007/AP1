package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mnrk-007/assignment2/internal/model"
	"github.com/mnrk-007/assignment2/internal/store"
)

type Server struct {
	store     *store.Store[string, string]
	requests  atomic.Int64
	startTime time.Time
	mux       *http.ServeMux
}

func New(s *store.Store[string, string]) *Server {
	srv := &Server{
		store:     s,
		startTime: time.Now(),
		mux:       http.NewServeMux(),
	}
	srv.routes()
	return srv
}

func (s *Server) Handler() http.Handler {
	return s.countMiddleware(s.mux)
}

func (s *Server) Stats() (requests int64, keys int) {
	return s.requests.Load(), s.store.Len()
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /data", s.handlePostData)
	s.mux.HandleFunc("GET /data", s.handleGetAllData)
	s.mux.HandleFunc("GET /data/{key}", s.handleGetDataByKey)
	s.mux.HandleFunc("DELETE /data/{key}", s.handleDeleteDataByKey)
	s.mux.HandleFunc("GET /stats", s.handleGetStats)

	s.mux.HandleFunc("/data", methodNotAllowed("GET, HEAD, POST"))
	s.mux.HandleFunc("/data/{key}", methodNotAllowed("GET, HEAD, DELETE"))
	s.mux.HandleFunc("/stats", methodNotAllowed("GET, HEAD"))
	s.mux.HandleFunc("/", handleNotFound)
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		writeJSON(w, http.StatusMethodNotAllowed, model.ErrorResponse{Error: "method not allowed"})
	}
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "not found"})
}

func (s *Server) countMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handlePostData(w http.ResponseWriter, r *http.Request) {
	var kv model.KeyValue
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&kv); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON body"})
		return
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON body"})
		return
	}

	if strings.TrimSpace(kv.Key) == "" || strings.TrimSpace(kv.Value) == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "key and value are required"})
		return
	}

	s.store.Set(kv.Key, kv.Value)
	writeJSON(w, http.StatusCreated, kv)
}

func (s *Server) handleGetAllData(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}

func (s *Server) handleGetDataByKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	val, ok := s.store.Get(key)
	if !ok {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: fmt.Sprintf("key %s not found", key)})
		return
	}
	writeJSON(w, http.StatusOK, model.KeyValue{Key: key, Value: val})
}

func (s *Server) handleDeleteDataByKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !s.store.Delete(key) {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: fmt.Sprintf("key %s not found", key)})
		return
	}
	writeJSON(w, http.StatusOK, model.MessageResponse{Message: fmt.Sprintf("key %s deleted", key)})
}

func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	reqs, keys := s.Stats()
	resp := model.StatsResponse{
		Requests:      reqs,
		Keys:          keys,
		UptimeSeconds: int64(time.Since(s.startTime).Seconds()),
	}
	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
