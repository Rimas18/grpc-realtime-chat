package server

import (
	"log"
	"net/http"
	"time"

	"grpc-realtime-chat/pb"

	"github.com/gorilla/websocket"
)

type WebSocketServer struct {
	hub *Hub
}

func NewWebSocketServer(hub *Hub) *WebSocketServer {
	return &WebSocketServer{
		hub: hub,
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (s *WebSocketServer) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/ws/chat", s.handleChat)
}

func (s *WebSocketServer) handleChat(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room")
	userID := r.URL.Query().Get("user")

	if roomID == "" {
		http.Error(w, "room is required", http.StatusBadRequest)
		return
	}

	if userID == "" {
		http.Error(w, "user is required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("websocket upgrade error:", err)
		return
	}

	room := s.hub.GetOrCreateRoom(roomID)
	client := NewClient(userID)

	if ok := room.JoinIfUsernameAvailable(client); !ok {
		log.Printf("websocket duplicate username: room=%s user=%s\n", roomID, userID)

		_ = conn.WriteJSON(map[string]string{
			"type":    "error",
			"message": "Username is already used in this room. Please choose another username.",
		})

		_ = conn.WriteMessage(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "username already exists"),
		)

		_ = conn.Close()
		return
	}
	log.Printf("websocket user joined: room=%s user=%s\n", roomID, userID)

	joinMsg := &pb.ChatMessage{
		RoomId:    roomID,
		UserId:    "system",
		Text:      userID + " joined the room",
		Timestamp: time.Now().Unix(),
		Type:      pb.MessageType_JOIN,
	}

	room.BroadcastExcept(joinMsg, client)

	go func() {
		for msg := range client.send {
			if err := conn.WriteJSON(msg); err != nil {
				log.Println("websocket write error:", err)
				return
			}
		}
	}()

	for {
		var incoming struct {
			Text string `json:"text"`
		}

		if err := conn.ReadJSON(&incoming); err != nil {
			log.Println("websocket read error:", err)
			break
		}

		msg := &pb.ChatMessage{
			RoomId:    roomID,
			UserId:    userID,
			Text:      incoming.Text,
			Timestamp: time.Now().Unix(),
			Type:      pb.MessageType_MESSAGE,
		}

		log.Printf("websocket message received: room=%s user=%s text=%s\n",
			roomID,
			userID,
			incoming.Text,
		)
		room.Broadcast(msg)
	}

	room.Leave(client)
	log.Printf("websocket user left: room=%s user=%s\n", roomID, userID)

	leaveMsg := &pb.ChatMessage{
		RoomId:    roomID,
		UserId:    "system",
		Text:      userID + " left the room",
		Timestamp: time.Now().Unix(),
		Type:      pb.MessageType_LEAVE,
	}

	room.BroadcastExcept(leaveMsg, client)

	if err := conn.Close(); err != nil {
		log.Println("websocket close error:", err)
	}
}
