package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

import (
	"context"
)

func (r *queryResolver) Echo(ctx context.Context, message string) (string, error) {
	return message, nil
}

type Resolver struct{}
