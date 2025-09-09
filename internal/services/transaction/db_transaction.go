package transaction

import (
	"context"
	"gorm.io/gorm"
	"identity/internal/domain"
	"log/slog"
)

type DBTransactionService struct {
	repo domain.TXRepo
}

func NewTXClient(ctx context.Context, client *gorm.DB) *domain.TXClient {
	return &domain.TXClient{
		Ctx:    ctx,
		Client: client,
	}
}

func NewDBTransaction(repo domain.TXRepo) *DBTransactionService {
	return &DBTransactionService{
		repo: repo,
	}
}

func (svc *DBTransactionService) CreateTransaction(ctx context.Context) (*domain.TXClient, error) {
	txc, err := svc.repo.CreateTransaction(ctx)
	if err != nil {
		slog.Error("transaction creation failed", err)
		return nil, err
	}
	return txc, nil
}
