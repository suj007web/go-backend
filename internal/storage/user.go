package storage

import (
    "context"
    "github.com/suj007web/crud/internal/types"
)

type UserStorage interface {
    Create(ctx context.Context, s *types.User) error
    GetByID(ctx context.Context, id string) (*types.User, error)
    GetAll(ctx context.Context) ([]*types.User, error)
    Update(ctx context.Context, s *types.User) error
    Delete(ctx context.Context, id string) error
}
