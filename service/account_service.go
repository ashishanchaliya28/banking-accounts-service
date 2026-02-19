package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/banking-superapp/accounts-service/model"
	"github.com/banking-superapp/accounts-service/repository"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var ErrAccountNotFound = errors.New("account not found")
var ErrUnauthorized = errors.New("unauthorized")

type AccountService interface {
	GetAccounts(ctx context.Context, userID string) (*model.AccountSummary, error)
	GetAccount(ctx context.Context, userID, accountID string) (*model.Account, error)
	GetTransactions(ctx context.Context, userID, accountID string, page, limit int64) ([]model.Transaction, int64, error)
	ToggleMask(ctx context.Context, userID, accountID string) (*model.Account, error)
}

type accountService struct {
	accountRepo     repository.AccountRepo
	transactionRepo repository.TransactionRepo
}

func NewAccountService(ar repository.AccountRepo, tr repository.TransactionRepo) AccountService {
	return &accountService{accountRepo: ar, transactionRepo: tr}
}

func (s *accountService) GetAccounts(ctx context.Context, userID string) (*model.AccountSummary, error) {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}

	accounts, err := s.accountRepo.FindByUserID(ctx, oid)
	if err != nil {
		return nil, err
	}

	var total float64
	views := make([]model.AccountView, 0, len(accounts))
	for _, a := range accounts {
		total += a.Balance
		views = append(views, toAccountView(a))
	}

	return &model.AccountSummary{
		TotalAccounts:      len(accounts),
		TotalRelationValue: total,
		Accounts:           views,
	}, nil
}

func (s *accountService) GetAccount(ctx context.Context, userID, accountID string) (*model.Account, error) {
	aid, err := bson.ObjectIDFromHex(accountID)
	if err != nil {
		return nil, ErrAccountNotFound
	}

	account, err := s.accountRepo.FindByID(ctx, aid)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}

	if account.UserID.Hex() != userID {
		return nil, ErrUnauthorized
	}

	return account, nil
}

func (s *accountService) GetTransactions(ctx context.Context, userID, accountID string, page, limit int64) ([]model.Transaction, int64, error) {
	aid, err := bson.ObjectIDFromHex(accountID)
	if err != nil {
		return nil, 0, ErrAccountNotFound
	}

	account, err := s.accountRepo.FindByID(ctx, aid)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, 0, ErrAccountNotFound
		}
		return nil, 0, err
	}

	if account.UserID.Hex() != userID {
		return nil, 0, ErrUnauthorized
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	return s.transactionRepo.FindByAccountID(ctx, aid, page, limit)
}

func (s *accountService) ToggleMask(ctx context.Context, userID, accountID string) (*model.Account, error) {
	account, err := s.GetAccount(ctx, userID, accountID)
	if err != nil {
		return nil, err
	}

	aid, _ := bson.ObjectIDFromHex(accountID)
	if err := s.accountRepo.UpdateMask(ctx, aid, !account.Masked); err != nil {
		return nil, err
	}

	account.Masked = !account.Masked
	return account, nil
}

// SeedDemoAccount creates a demo account for a new user (called by auth service or admin)
func SeedDemoAccount(ctx context.Context, ar repository.AccountRepo, tr repository.TransactionRepo, userID string) error {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	accNum := fmt.Sprintf("9%010d", time.Now().UnixNano()%10000000000)
	account := &model.Account{
		UserID:        oid,
		AccountNumber: accNum,
		IFSC:          "BANK0001234",
		BankName:      "Digital Bank",
		BranchName:    "Main Branch",
		AccountType:   "savings",
		Status:        "active",
		Balance:       50000.00,
		Currency:      "INR",
		Masked:        false,
	}

	if err := ar.Create(ctx, account); err != nil {
		return err
	}

	// Seed some demo transactions
	txns := []model.Transaction{
		{
			AccountID:       account.ID,
			UserID:          oid,
			ReferenceNumber: strings.ToUpper(uuid.New().String()[:8]),
			Type:            "credit",
			Amount:          50000.00,
			Balance:         50000.00,
			Description:     "Account Opening Balance",
			Category:        "transfer",
			Channel:         "branch",
			Status:          "success",
			TransactionDate: time.Now().AddDate(0, -1, 0),
		},
	}

	for i := range txns {
		_ = tr.Create(ctx, &txns[i])
	}

	return nil
}

func toAccountView(a model.Account) model.AccountView {
	num := a.AccountNumber
	masked := "XXXX XXXX " + num[len(num)-4:]
	return model.AccountView{
		ID:            a.ID.Hex(),
		AccountNumber: a.AccountNumber,
		MaskedNumber:  masked,
		AccountType:   a.AccountType,
		Balance:       a.Balance,
		Currency:      a.Currency,
		Status:        a.Status,
		BankName:      a.BankName,
		Masked:        a.Masked,
	}
}
