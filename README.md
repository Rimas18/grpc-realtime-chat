# gRPC Realtime Chat

A small real-time chat project built with Go to practice **gRPC bidirectional streaming**, **WebSocket**, **REST**, and **gRPC-Gateway**.

The goal is not to build a production-ready chat system, but to demonstrate how different client types can communicate with the same backend using different protocols.

---

## Features

- Real-time chat with **gRPC bidirectional streaming**
- Browser chat with **WebSocket**
- Unary gRPC APIs for listing rooms and users
- Manual REST endpoints with `net/http`
- REST-to-gRPC mapping with **gRPC-Gateway**
- Shared in-memory Hub for rooms and connected users
- Simple HTML/CSS/JS chat UI
- Configurable ports
- Graceful shutdown for server and client

---

## Tech Stack

- Go
- gRPC
- Protocol Buffers
- gRPC-Gateway
- WebSocket
- net/http
- HTML, CSS, JavaScript

---

## Architecture

```mermaid
flowchart TD
    CLI[CLI Client] <-->|gRPC bidirectional stream| GRPC[gRPC Server :50051]

    Browser[Browser UI] <-->|WebSocket| HTTP[HTTP/WebSocket Server :8080]
    REST[REST Client] -->|Manual REST| HTTP

    GatewayClient[REST Client] -->|REST JSON| Gateway[gRPC-Gateway :8090]
    Gateway -->|gRPC unary call| GRPC

    GRPC --> Hub[In-memory Hub]
    HTTP --> Hub

    Hub --> Rooms[Rooms and Clients]
```

---

## How To Run

Start the server:

```bash
go run ./cmd/server
```

Default ports:

```text
gRPC server:          50051
HTTP/WebSocket:       8080
gRPC-Gateway:         8090
```

Custom ports:

```bash
go run ./cmd/server --grpc-port 50051 --http-port 8080 --gateway-port 8090
```

---

## Browser Chat

Open:

```text
http://localhost:8080/
```

Open two browser tabs, use the same room, different users, and click **Connect**.

Example:

```text
Tab 1: room=general, user=samir
Tab 2: room=general, user=reyhan
```

Messages are delivered in real time through WebSocket.

---

## CLI Chat

Open two terminals:

```bash
go run ./cmd/client --room general --user samir
```

```bash
go run ./cmd/client --room general --user ali
```

Type messages in either terminal.

Exit with:

```text
/exit
```

The client also handles `Ctrl + C` and tries to leave the chat cleanly.

---

## CLI Helper Commands

List active rooms:

```bash
go run ./cmd/client --list-rooms
```

List users in a room:

```bash
go run ./cmd/client --list-users --room general
```

---

## REST Endpoints

Manual REST endpoints:

```text
GET http://localhost:8080/rooms
GET http://localhost:8080/rooms/general/users
```

gRPC-Gateway endpoints:

```text
GET http://localhost:8090/gateway/rooms
GET http://localhost:8090/gateway/rooms/general/users
```

Main difference:

```text
Manual REST      -> calls Hub directly
gRPC-Gateway     -> converts REST request into gRPC call
```

---

## Proto Generation

Main proto file:

```text
proto/chat.proto
```

Regenerate protobuf, gRPC, and gRPC-Gateway files:

```powershell
protoc -I proto -I third_party `
  --go_out=pb --go_opt=paths=source_relative `
  --go-grpc_out=pb --go-grpc_opt=paths=source_relative `
  --grpc-gateway_out=pb --grpc-gateway_opt=paths=source_relative `
  chat.proto
```

Generated files:

```text
pb/chat.pb.go
pb/chat_grpc.pb.go
pb/chat.pb.gw.go
```

---

## Project Structure

```text
cmd/
  client/        CLI gRPC client
  server/        Server entrypoint

internal/server/
  chat_server.go gRPC chat service
  hub.go         In-memory rooms and clients
  http_server.go Manual REST handlers
  ws_server.go   WebSocket handler

proto/           Proto definitions
pb/              Generated protobuf/gRPC/gateway code
web/             Browser UI
third_party/     Google API proto files for gRPC-Gateway
```

---

## Limitations

This is an intentionally simple in-memory project.

Current limitations:

- No database
- No authentication
- No message persistence/history
- No private messages
- No distributed room state
- No Docker setup yet
- No automated tests yet

---

## Learning Focus

This project was built to practice:

- gRPC bidirectional streaming
- WebSocket-based browser communication
- REST and gRPC-Gateway compatibility
- Go goroutines and channels
- Basic graceful shutdown
- Simple real-time backend architecture

## Docker

Build and run with Docker:

```bash
docker build -t grpc-realtime-chat .
docker run --rm -p 8080:8080 -p 50051:50051 -p 8090:8090 grpc-realtime-chat
```

Or use Docker Compose:

docker compose up --build