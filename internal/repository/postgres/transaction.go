package postgres

import (
	"context"
	"errors"
	"fmt"

	"crm-system/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(
	pool *pgxpool.Pool,
) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

func (r *TransactionRepository) Create(
	ctx context.Context,
	transaction *domain.Transaction,
) error {
	query := `
		INSERT INTO transactions (seller_id, amount, payment_type)
		VALUES ($1, $2, $3)
		RETURNING id, transaction_date
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		transaction.SellerID,
		transaction.Amount,
		transaction.PaymentType,
	).Scan(&transaction.ID, &transaction.TransactionDate)

	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}

	return nil
}

func (r *TransactionRepository) GetByID(
	ctx context.Context,
	id int64,
) (*domain.Transaction, error) {
	query := `
		SELECT id, seller_id, amount, payment_type, transaction_date
		FROM transactions
		WHERE id = $1
	`

	var transaction domain.Transaction

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&transaction.ID,
		&transaction.SellerID,
		&transaction.Amount,
		&transaction.PaymentType,
		&transaction.TransactionDate,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get transaction by ID: %w", err)
	}

	return &transaction, nil
}

func (r *TransactionRepository) GetAll(
	ctx context.Context,
) ([]domain.Transaction, error) {
	query := `
		SELECT id, seller_id, amount, payment_type, transaction_date
		FROM transactions
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get transactions: %w", err)
	}
	defer rows.Close()

	transactions := make([]domain.Transaction, 0)

	for rows.Next() {
		var transaction domain.Transaction

		err := rows.Scan(
			&transaction.ID,
			&transaction.SellerID,
			&transaction.Amount,
			&transaction.PaymentType,
			&transaction.TransactionDate,
		)
		if err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}

		transactions = append(transactions, transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}

	return transactions, nil
}

func (r *TransactionRepository) Update(
	ctx context.Context,
	transaction *domain.Transaction,
) error {
	query := `
		UPDATE transactions
		SET seller_id = $1,
		    amount = $2,
		    payment_type = $3
		WHERE id = $4
	`

	result, err := r.pool.Exec(
		ctx,
		query,
		transaction.SellerID,
		transaction.Amount,
		transaction.PaymentType,
		transaction.ID,
	)
	if err != nil {
		return fmt.Errorf("update transaction: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *TransactionRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `DELETE FROM transactions WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}
