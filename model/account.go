package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Account struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID        bson.ObjectID `bson:"user_id" json:"user_id"`
	AccountNumber string        `bson:"account_number" json:"account_number"`
	IFSC          string        `bson:"ifsc" json:"ifsc"`
	BankName      string        `bson:"bank_name" json:"bank_name"`
	BranchName    string        `bson:"branch_name" json:"branch_name"`
	AccountType   string        `bson:"account_type" json:"account_type"` // savings | current
	Status        string        `bson:"status" json:"status"`             // active | closed | frozen
	Balance       float64       `bson:"balance" json:"balance"`
	Currency      string        `bson:"currency" json:"currency"`
	Masked        bool          `bson:"masked" json:"masked"`
	CreatedAt     time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time     `bson:"updated_at" json:"updated_at"`
}

type Transaction struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	AccountID       bson.ObjectID `bson:"account_id" json:"account_id"`
	UserID          bson.ObjectID `bson:"user_id" json:"user_id"`
	ReferenceNumber string        `bson:"reference_number" json:"reference_number"`
	Type            string        `bson:"type" json:"type"` // credit | debit
	Amount          float64       `bson:"amount" json:"amount"`
	Balance         float64       `bson:"balance" json:"balance"`
	Description     string        `bson:"description" json:"description"`
	Category        string        `bson:"category" json:"category"`
	Channel         string        `bson:"channel" json:"channel"` // upi | neft | imps | atm
	Status          string        `bson:"status" json:"status"`
	TransactionDate time.Time     `bson:"transaction_date" json:"transaction_date"`
	CreatedAt       time.Time     `bson:"created_at" json:"created_at"`
}

type AccountSummary struct {
	TotalAccounts      int           `json:"total_accounts"`
	TotalRelationValue float64       `json:"total_relationship_value"`
	Accounts           []AccountView `json:"accounts"`
}

type AccountView struct {
	ID            string  `json:"id"`
	AccountNumber string  `json:"account_number"`
	MaskedNumber  string  `json:"masked_number"`
	AccountType   string  `json:"account_type"`
	Balance       float64 `json:"balance"`
	Currency      string  `json:"currency"`
	Status        string  `json:"status"`
	BankName      string  `json:"bank_name"`
	Masked        bool    `json:"masked"`
}
