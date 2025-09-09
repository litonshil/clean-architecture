package db

import (
	"context"
	"identity/internal/domain"
	"identity/internal/services/transaction"
	"log/slog"

	"gorm.io/gorm"
)

type Repository struct {
	client *gorm.DB
}

func NewRepository(client *gorm.DB) *Repository {
	return &Repository{
		client: client,
	}
}

func (repo *Repository) CreateTransaction(ctx context.Context) (*domain.TXClient, error) {
	tx := repo.client.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	slog.Info("transaction started...")
	return transaction.NewTXClient(ctx, tx), nil
}

func (repo *Repository) dbClient(txc *domain.TXClient) *gorm.DB {
	if txc == nil {
		return repo.client
	}

	return txc.Get().(*gorm.DB)
}
