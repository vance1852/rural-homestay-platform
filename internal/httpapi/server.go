package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/vance1852/rural-homestay-platform/internal/middleware"
	"github.com/vance1852/rural-homestay-platform/internal/service"
)

type Server struct {
	authService    *service.AuthService
	bookingService *service.BookingService
	mux            *http.ServeMux
}

func NewServer(authService *service.AuthService, bookingService *service.BookingService) *Server {
	s := &Server{
		authService:    authService,
		bookingService: bookingService,
		mux:            http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/health", s.handleHealth)
	s.mux.HandleFunc("/ready", s.handleReady)
	s.mux.HandleFunc("/api/auth/login", s.handleLogin)
	s.mux.HandleFunc("/api/auth/logout", middleware.RequireAuth(s.authService, s.handleLogout))
	s.mux.HandleFunc("/api/bookings", middleware.RequireAuth(s.authService, s.handleCreateBooking))
	s.mux.HandleFunc("/api/bookings/", middleware.RequireAuth(s.authService, s.handleBookingByID))
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	handler := middleware.RequestID(middleware.Recovery(middleware.Logging(s.mux)))
	handler.ServeHTTP(w, r)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "invalid request", http.StatusBadRequest, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	session, err := s.authService.Login(ctx, req.Username, req.Password)
	if err != nil {
		respondError(w, "login failed", http.StatusUnauthorized, r)
		return
	}
	respondJSON(w, map[string]interface{}{"session_id": session.ID, "expires_at": session.ExpiresAt}, http.StatusOK)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sessionID := r.Header.Get("X-Session-ID")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.authService.Logout(ctx, sessionID); err != nil {
		log.Printf("logout error: %v", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Implementation omitted for brevity
	w.WriteHeader(http.StatusNotImplemented)
}

func (s *Server) handleBookingByID(w http.ResponseWriter, r *http.Request) {
	// Implementation omitted for brevity
	w.WriteHeader(http.StatusNotImplemented)
}

func respondJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, message string, status int, r *http.Request) {
	requestID := r.Context().Value(middleware.RequestIDKey)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]interface{}{
			"message":    message,
			"request_id": fmt.Sprintf("%v", requestID),
		},
	})
}
