package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	pb "grpc-realtime-chat/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	addr := flag.String("addr", "localhost:50051", "gRPC server address")
	roomID := flag.String("room", "general", "room id")
	userID := flag.String("user", "anonymous", "user id")

	listRooms := flag.Bool("list-rooms", false, "list active rooms")
	listUsers := flag.Bool("list-users", false, "list users in a room")

	flag.Parse()

	conn, err := grpc.NewClient(
		*addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal("failed to connect:", err)
	}
	defer conn.Close()

	client := pb.NewChatServiceClient(conn)
	if *listRooms {
		resp, err := client.ListRooms(context.Background(), &pb.ListRoomsRequest{})
		if err != nil {
			log.Fatal("list rooms error:", err)
		}

		fmt.Println("Active rooms:")
		for _, roomID := range resp.RoomIds {
			fmt.Println("-", roomID)
		}

		return
	}
	if *listUsers {
		resp, err := client.ListUsers(context.Background(), &pb.ListUsersRequest{
			RoomId: *roomID,
		})
		if err != nil {
			log.Fatal("list users error:", err)
		}

		fmt.Println("Users in room:", *roomID)
		for _, userID := range resp.UserIds {
			fmt.Println("-", userID)
		}

		return
	}

	stream, err := client.Chat(context.Background())
	if err != nil {
		log.Fatal("failed to open chat stream:", err)
	}
	var closeOnce sync.Once

	sendLeaveAndClose := func() {
		closeOnce.Do(func() {
			leaveMsg := &pb.ChatMessage{
				RoomId:    *roomID,
				UserId:    *userID,
				Text:      "left",
				Timestamp: time.Now().Unix(),
				Type:      pb.MessageType_LEAVE,
			}

			if err := stream.Send(leaveMsg); err != nil {
				log.Println("send leave error:", err)
			}

			if err := stream.CloseSend(); err != nil {
				log.Println("close send error:", err)
			}
		})
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-stop

		fmt.Println("\nShutting down client...")
		sendLeaveAndClose()

		time.Sleep(300 * time.Millisecond)

		os.Exit(0)
	}()

	joinMsg := &pb.ChatMessage{
		RoomId: *roomID,
		UserId: *userID,
		//Text:      "",
		Timestamp: time.Now().Unix(),
		Type:      pb.MessageType_JOIN,
	}

	if err := stream.Send(joinMsg); err != nil {
		log.Fatal("failed to send join message:", err)
	}

	go func() {
		for {
			msg, err := stream.Recv()
			if err != nil {
				st, ok := status.FromError(err)
				if ok && st.Code() == codes.AlreadyExists {
					log.Println("join failed:", st.Message())
					os.Exit(1)
				}

				log.Println("receive error:", err)
				os.Exit(1)
			}

			fmt.Printf("\n[%s]: %s\n> ", msg.UserId, msg.Text)
		}
	}()

	fmt.Printf("Connected as user=%s room=%s\n", *userID, *roomID)
	fmt.Println("Type message and press Enter:")
	fmt.Print("> ")

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		text := scanner.Text()

		if text == "/exit" {
			sendLeaveAndClose()
			return
		}

		msg := &pb.ChatMessage{
			RoomId:    *roomID,
			UserId:    *userID,
			Text:      text,
			Timestamp: time.Now().Unix(),
			Type:      pb.MessageType_MESSAGE,
		}

		if err := stream.Send(msg); err != nil {
			log.Println("send error:", err)
			return
		}

		fmt.Print("> ")
	}

	if err := scanner.Err(); err != nil {
		log.Println("scanner error:", err)
	}
}
