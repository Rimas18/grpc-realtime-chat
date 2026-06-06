package server

import (
	"sync"

	pb "grpc-realtime-chat/pb"
)

type Client struct {
	userID string
	send   chan *pb.ChatMessage
}

type Room struct {
	id      string
	clients map[*Client]bool
	mu      sync.RWMutex
}

type Hub struct {
	rooms map[string]*Room
	mu    sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]*Room),
	}
}

func NewClient(userID string) *Client {
	return &Client{
		userID: userID,
		send:   make(chan *pb.ChatMessage, 10),
	}
}

func (h *Hub) GetOrCreateRoom(roomID string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()

	room, exists := h.rooms[roomID]
	if exists {
		return room
	}

	room = &Room{
		id:      roomID,
		clients: make(map[*Client]bool),
	}

	h.rooms[roomID] = room
	return room
}

func (r *Room) HasUser(userID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for client := range r.clients {
		if client.userID == userID {
			return true
		}
	}

	return false
}

func (r *Room) JoinIfUsernameAvailable(client *Client) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	for existingClient := range r.clients {
		if existingClient.userID == client.userID {
			return false
		}
	}

	r.clients[client] = true
	return true
}

func (r *Room) Leave(client *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.clients, client)
	close(client.send)
}

func (r *Room) Broadcast(msg *pb.ChatMessage) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for client := range r.clients {
		select {
		case client.send <- msg:
		default:
			// Client-in send channel-i doludursa, server bloklanmasın.
		}
	}
}

func (r *Room) BroadcastExcept(msg *pb.ChatMessage, excludedClient *Client) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for client := range r.clients {
		if client == excludedClient {
			continue
		}

		select {
		case client.send <- msg:
		default:
			// Client-in send channel-i doludursa, server bloklanmasın.
		}
	}
}

func (h *Hub) ListRooms() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	roomIDs := make([]string, 0, len(h.rooms))

	for roomID := range h.rooms {
		roomIDs = append(roomIDs, roomID)
	}

	return roomIDs
}

func (h *Hub) ListUsers(roomID string) []string {
	h.mu.RLock()
	room, exists := h.rooms[roomID]
	h.mu.RUnlock()

	if !exists {
		return []string{}
	}

	room.mu.RLock()
	defer room.mu.RUnlock()

	userIDs := make([]string, 0, len(room.clients))

	for client := range room.clients {
		userIDs = append(userIDs, client.userID)
	}

	return userIDs
}
