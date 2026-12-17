package orders

import (
	"context"

	"gorm.io/gorm"

	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/documents"
	"trendmerch-api/internal/drops"
)

type TransactionRunner interface {
	Run(ctx context.Context, fn func(Repository, CatalogReader, DropReader, OrderDocumentIssuer) error) error
}

type OrderDocumentIssuer interface {
	ListForOrder(context.Context, string) ([]documents.DocumentSummary, error)
	IssueInvoice(context.Context, string, string, documents.Actor) (*documents.Document, error)
}

type postgresTransactionRunner struct {
	db *gorm.DB
}

func NewPostgresTransactionRunner(db *gorm.DB) TransactionRunner {
	return &postgresTransactionRunner{db: db}
}

func (r *postgresTransactionRunner) Run(ctx context.Context, fn func(Repository, CatalogReader, DropReader, OrderDocumentIssuer) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(NewRepository(tx), NewCatalogProductReader(catalog.NewRepository(tx)), NewDropCampaignReader(drops.NewRepository(tx)), documents.NewService(tx))
	})
}
