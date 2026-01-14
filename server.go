package main

import (
	"context"
	"log"
	"net"

	pb "github.com/everestp/grpc_server/proto/gen"
	"google.golang.org/grpc"
)

/*
============================================================
Future Reference: gRPC Server Structure
------------------------------------------------------------
- In Go, a gRPC server is created by:
  1. Defining a struct that implements the generated service interface
  2. Embedding the Unimplemented<Service>Server for forward compatibility
  3. Registering the service with a grpc.Server instance
============================================================
*/

// server implements the Calculate gRPC service.
// Embedding UnimplementedCalculateServer ensures
// forward compatibility when new RPCs are added.
type server struct {
	pb.UnimplementedCalculateServer
}

/*
============================================================
Future Reference: Context in gRPC
------------------------------------------------------------
- context.Context carries deadlines, cancellation signals,
  and metadata across API boundaries.
- In gRPC:
  - ctx.Done() closes when the client cancels or times out
  - ctx.Value(...) can hold auth or tracing data
- Always accept context as the first parameter in RPC handlers.
============================================================
*/

// Add handles the Add RPC request.
// It receives two integers and returns their sum.
func (s *server) Add(
	ctx context.Context,
	req *pb.AddRequest,
) (*pb.AddResponse, error) {

	// Business logic: simple addition.
	// Keep handlers minimal; move complex logic to services.
	sum := req.A + req.B

	// Return a properly constructed protobuf response.
	return &pb.AddResponse{
		Sum: sum,
	}, nil
}

func main() {
	// Network address where the gRPC server will listen.
	// Conventionally, gRPC uses ports like 50051.
	const port = ":50051"

	/*
		----------------------------------------------------
		Step 1: Create a TCP listener
		----------------------------------------------------
		- net.Listen opens a socket for incoming connections
		- gRPC runs over HTTP/2 on top of TCP
	*/
	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", port, err)
	}

	/*
		----------------------------------------------------
		Step 2: Create a gRPC server instance
		----------------------------------------------------
		- grpc.NewServer() initializes a gRPC server
		- Interceptors (logging, auth, metrics) can be added here
	*/
	grpcServer := grpc.NewServer()

	/*
		----------------------------------------------------
		Step 3: Register service implementation
		----------------------------------------------------
		- Binds the Calculate service to our server struct
		- Without this, gRPC won't route requests correctly
	*/
	pb.RegisterCalculateServer(grpcServer, &server{})

	log.Printf("gRPC server running on %s", port)

	/*
		----------------------------------------------------
		Step 4: Start serving requests
		----------------------------------------------------
		- Serve is blocking
		- Each request is handled concurrently by gRPC
	*/
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("failed to serve gRPC server: %v", err)
	}
}
