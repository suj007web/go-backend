package storage

import (
    "context"
    "github.com/suj007web/crud/internal/types"
)

type AuthStorage interface {
    Create(ctx context.Context, a *types.Auth) error
    GetByUsername(ctx context.Context, username string) (*types.Auth, error)
}
