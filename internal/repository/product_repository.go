package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/pna/management-app-backend/internal/domain/entity"
)

type ProductRepository interface {
	GetAllQuery(ctx context.Context, categoryFilter string, operationTypeFilter string, tx *sqlx.Tx) ([]entity.Product, error)
	GetAllWithPaginationQuery(ctx context.Context, categoryFilter string, operationTypeFilter string, searchTerm string, lowStock bool, customerId int, page int, limit int, tx *sqlx.Tx) ([]entity.Product, int, error)
	GetOneByIDQuery(ctx context.Context, id int, tx *sqlx.Tx) (*entity.Product, error)
	GetOneByCodeQuery(ctx context.Context, code string, tx *sqlx.Tx) (*entity.Product, error)
	CreateCommand(ctx context.Context, product *entity.Product, tx *sqlx.Tx) error
	UpdateCommand(ctx context.Context, product *entity.Product, tx *sqlx.Tx) error
	SoftDeleteCommand(ctx context.Context, id int, tx *sqlx.Tx) error
}
