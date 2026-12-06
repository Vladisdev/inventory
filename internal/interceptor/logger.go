package interceptor

import (
	"context"
	"log"
	"path"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func Logger() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		method := path.Base(info.FullMethod)

		log.Println("Handling gRPC method:", method)

		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)

		if err != nil {
			st, _ := status.FromError(err)
			log.Printf("Error in %v: %v (took %v)\n", method, st.Code(), duration)
		} else {
			log.Printf("Response in %v: %v (took %v)\n", method, duration, duration)
		}

		return resp, err
	}
}
