package orders

import (
	"context"

	"gorm.io/gorm"

	"trendmerch-api/internal/catalog"
)

type TransactionRunner interface {
	Run(ctx context.Context, fn func(Repository, CatalogReader) error) error
}

type postgresTransactionRunner struct {
	db *gorm.DB
}

func NewPostgresTransactionRunner(db *gorm.DB) TransactionRunner {
	return &postgresTransactionRunner{db: db}
}

func (r *postgresTransactionRunner) Run(ctx context.Context, fn func(Repository, CatalogReader) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(NewRepository(tx), NewCatalogProductReader(catalog.NewRepository(tx)))
	})
}
