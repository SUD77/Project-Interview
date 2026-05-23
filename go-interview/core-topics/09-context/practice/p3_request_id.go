package practice

import "context"

// P3. Request ID in context
//
// Define a typed key (not a plain string — avoids collisions across packages).
// Write:
//   WithRequestID(ctx context.Context, id string) context.Context
//     — stores the request ID in ctx
//
//   GetRequestID(ctx context.Context) string
//     — retrieves it; returns "" if not set

type contextKey string

const requestIDKey contextKey = "requestID"

func WithRequestID(ctx context.Context, id string) context.Context {
	// TODO: implement using context.WithValue
	return ctx
}

func GetRequestID(ctx context.Context) string {
	// TODO: implement
	return ""
}
