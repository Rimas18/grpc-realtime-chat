package server

import (
	"encoding/json"
	"net/http"
	"strings"
)

type HTTPServer struct {
	hub *Hub
}

func NewHTTPServer(hub *Hub) *HTTPServer {
	return &HTTPServer{
		hub: hub,
	}
}

func (s *HTTPServer) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/rooms", s.handleListRooms)
	mux.HandleFunc("/rooms/", s.handleListUsers)
}

func (s *HTTPServer) handleListRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	roomIDs := s.hub.ListRooms()

	writeJSON(w, http.StatusOK, map[string]any{
		"room_ids": roomIDs,
	})
}

func (s *HTTPServer) handleListUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Expected path:
	// /rooms/{roomId}/users
	path := strings.TrimPrefix(r.URL.Path, "/rooms/")
	parts := strings.Split(path, "/")

	if len(parts) != 2 || parts[1] != "users" {
		writeJSONError(w, http.StatusNotFound, "not found")
		return
	}

	roomID := parts[0]
	if roomID == "" {
		writeJSONError(w, http.StatusBadRequest, "room id is required")
		return
	}

	userIDs := s.hub.ListUsers(roomID)

	writeJSON(w, http.StatusOK, map[string]any{
		"room_id":  roomID,
		"user_ids": userIDs,
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]any{
		"error": message,
	})
}
