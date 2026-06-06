package server

import (
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
	"log"
	"time"

	pb "grpc-realtime-chat/pb"
)

type ChatServer struct {
	pb.UnimplementedChatServiceServer
	hub *Hub
}

func NewChatServer(hub *Hub) *ChatServer {
	return &ChatServer{
		hub: hub,
	}
}

func (s *ChatServer) Chat(stream pb.ChatService_ChatServer) error {
	log.Println("new chat stream connected")

	firstMsg, err := stream.Recv()
	if err == io.EOF {
		log.Println("client closed stream before joining")
		return nil
	}
	if err != nil {
		log.Println("receive first message error:", err)
		return err
	}
	if firstMsg.Type != pb.MessageType_JOIN {
		log.Println("first message must be JOIN")
		return nil
	}

	roomID := firstMsg.RoomId
	userID := firstMsg.UserId

	room := s.hub.GetOrCreateRoom(roomID)
	client := NewClient(userID)

	if ok := room.JoinIfUsernameAvailable(client); !ok {
		log.Printf("duplicate username: room=%s user=%s\n", roomID, userID)

		return status.Errorf(
			codes.AlreadyExists,
			"username %q is already used in room %q",
			userID,
			roomID,
		)
	}

	defer func() {
		room.Leave(client)

		leaveSystemMsg := &pb.ChatMessage{
			RoomId:    roomID,
			UserId:    "system",
			Text:      userID + " left the room",
			Timestamp: time.Now().Unix(),
			Type:      pb.MessageType_LEAVE,
		}

		room.BroadcastExcept(leaveSystemMsg, client)
	}()

	log.Printf("user joined room: room=%s user=%s\n", roomID, userID)

	joinSystemMsg := &pb.ChatMessage{
		RoomId:    roomID,
		UserId:    "system",
		Text:      userID + " joined the room",
		Timestamp: time.Now().Unix(),
		Type:      pb.MessageType_JOIN,
	}

	room.BroadcastExcept(joinSystemMsg, client)

	go func() {
		for msg := range client.send {
			if err := stream.Send(msg); err != nil {
				log.Println("send error:", err)
				return
			}
		}
	}()

	//room.Broadcast(firstMsg)

	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			log.Printf("client closed stream: room=%s user=%s\n", roomID, userID)
			return nil
		}
		if err != nil {
			log.Printf("receive error: room=%s user=%s err=%v\n", roomID, userID, err)
			return err
		}
		if msg.Type == pb.MessageType_LEAVE {
			log.Printf("user left: room=%s user=%s\n", roomID, userID)
			return nil
		}
		if msg.Type != pb.MessageType_MESSAGE {
			log.Printf("ignored non-message event: room=%s user=%s type=%s\n",
				msg.RoomId,
				msg.UserId,
				msg.Type.String(),
			)
			continue
		}

		log.Printf("received message: room=%s user=%s text=%s\n",
			msg.RoomId,
			msg.UserId,
			msg.Text,
		)

		room.Broadcast(msg)
	}
}

func (s *ChatServer) ListRooms(ctx context.Context, req *pb.ListRoomsRequest) (*pb.ListRoomsResponse, error) {
	roomIDs := s.hub.ListRooms()

	return &pb.ListRoomsResponse{
		RoomIds: roomIDs,
	}, nil
}

func (s *ChatServer) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	userIDs := s.hub.ListUsers(req.RoomId)

	return &pb.ListUsersResponse{
		UserIds: userIDs,
	}, nil
}
