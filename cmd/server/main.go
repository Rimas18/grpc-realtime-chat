package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"grpc-realtime-chat/internal/server"
	"grpc-realtime-chat/pb"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	grpcPort := flag.String("grpc-port", "50051", "gRPC server port")
	httpPort := flag.String("http-port", "8080", "manual HTTP/WebSocket server port")
	gatewayPort := flag.String("gateway-port", "8090", "gRPC-Gateway server port")

	flag.Parse()

	hub := server.NewHub()

	grpcAddr := fmt.Sprintf(":%s", *grpcPort)
	httpAddr := fmt.Sprintf(":%s", *httpPort)
	gatewayAddr := fmt.Sprintf(":%s", *gatewayPort)

	grpcEndpoint := fmt.Sprintf("localhost:%s", *grpcPort)

	grpcServer, grpcListener := createGRPCServer(hub, grpcAddr)
	manualHTTPServer := createManualHTTPServer(hub, httpAddr)
	gatewayHTTPServer := createGRPCGatewayServer(gatewayAddr, grpcEndpoint)

	go func() {
		log.Println("gRPC server listening on", grpcAddr)

		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Println("gRPC server stopped:", err)
		}
	}()

	go func() {
		log.Println("Manual HTTP/WebSocket server listening on", httpAddr)

		if err := manualHTTPServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Println("manual HTTP/WebSocket server error:", err)
		}
	}()

	go func() {
		log.Println("gRPC-Gateway server listening on", gatewayAddr)
		log.Println("gRPC-Gateway connected to gRPC endpoint", grpcEndpoint)

		if err := gatewayHTTPServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Println("gRPC-Gateway server error:", err)
		}
	}()

	waitForShutdown(grpcServer, manualHTTPServer, gatewayHTTPServer)
}

func createGRPCServer(hub *server.Hub, addr string) (*grpc.Server, net.Listener) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("failed to listen:", err)
	}

	grpcServer := grpc.NewServer()

	chatServer := server.NewChatServer(hub)

	pb.RegisterChatServiceServer(grpcServer, chatServer)

	return grpcServer, lis
}

func createManualHTTPServer(hub *server.Hub, addr string) *http.Server {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("web")))

	httpServer := server.NewHTTPServer(hub)
	httpServer.RegisterRoutes(mux)

	wsServer := server.NewWebSocketServer(hub)
	wsServer.RegisterRoutes(mux)

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}

func createGRPCGatewayServer(addr string, grpcEndpoint string) *http.Server {
	ctx := context.Background()
	mux := runtime.NewServeMux()

	err := pb.RegisterChatServiceHandlerFromEndpoint(
		ctx,
		mux,
		grpcEndpoint,
		[]grpc.DialOption{
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		},
	)
	if err != nil {
		log.Fatal("failed to register gRPC gateway:", err)
	}

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}

func waitForShutdown(
	grpcServer *grpc.Server,
	manualHTTPServer *http.Server,
	gatewayHTTPServer *http.Server,
) {
	stop := make(chan os.Signal, 1)

	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop

	log.Println("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("shutting down manual HTTP/WebSocket server")
	if err := manualHTTPServer.Shutdown(ctx); err != nil {
		log.Println("manual HTTP/WebSocket shutdown error:", err)
	}

	log.Println("shutting down gRPC-Gateway server")
	if err := gatewayHTTPServer.Shutdown(ctx); err != nil {
		log.Println("gRPC-Gateway shutdown error:", err)
	}

	log.Println("shutting down gRPC server")
	grpcServer.GracefulStop()

	log.Println("server stopped gracefully")
}
