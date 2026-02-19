package products

import (
	"context"
	"strconv"

	repo "github.com/dockyguy56/ecom/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	GetProductById(ctx context.Context, id string) (repo.Product, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(r repo.Querier) Service {
	return &svc{repo: r}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *svc) GetProductById(ctx context.Context, id string) (repo.Product, error) {
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return repo.Product{}, err
	}

	return s.repo.FindProductByID(ctx, idInt)
}
