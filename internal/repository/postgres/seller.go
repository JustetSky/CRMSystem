package postgres

import (
	"context"
	"errors"
	"fmt"

	"crm-system/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SellerRepository provides database operations for sellers.
type SellerRepository struct {
	pool *pgxpool.Pool
}

// NewSellerRepository creates a new SellerRepository.
func NewSellerRepository(pool *pgxpool.Pool) *SellerRepository {
	return &SellerRepository{pool: pool}
}

// Create inserts a new seller into the database.
func (r *SellerRepository) Create(
	ctx context.Context,
	seller *domain.Seller,
) error {
	query := `
		INSERT INTO sellers (name, contact_info)
		VALUES ($1, $2)
		RETURNING id, registration_date
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		seller.Name,
		seller.ContactInfo,
	).Scan(&seller.ID, &seller.RegistrationDate)
	if err != nil {
		return fmt.Errorf("create seller: %w", err)
	}

	return nil
}

// GetByID retrieves a seller by its ID.
func (r *SellerRepository) GetByID(
	ctx context.Context,
	id int64,
) (*domain.Seller, error) {
	query := `
		SELECT id, name, contact_info, registration_date
		FROM sellers
		WHERE id = $1
	`

	var seller domain.Seller

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&seller.ID,
		&seller.Name,
		&seller.ContactInfo,
		&seller.RegistrationDate,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get seller by ID: %w", err)
	}

	return &seller, nil
}

// GetAll retrieves all sellers from the database.
func (r *SellerRepository) GetAll(
	ctx context.Context,
) ([]domain.Seller, error) {
	query := `
		SELECT id, name, contact_info, registration_date
		FROM sellers
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get sellers: %w", err)
	}
	defer rows.Close()

	sellers := make([]domain.Seller, 0)

	for rows.Next() {
		var seller domain.Seller

		err := rows.Scan(
			&seller.ID,
			&seller.Name,
			&seller.ContactInfo,
			&seller.RegistrationDate,
		)
		if err != nil {
			return nil, fmt.Errorf("scan seller: %w", err)
		}

		sellers = append(sellers, seller)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sellers: %w", err)
	}

	return sellers, nil
}

// Update modifies an existing seller in the database.
func (r *SellerRepository) Update(
	ctx context.Context,
	seller *domain.Seller,
) error {
	query := `
		UPDATE sellers
		SET name = $1, contact_info = $2
		WHERE id = $3
	`

	result, err := r.pool.Exec(
		ctx,
		query,
		seller.Name,
		seller.ContactInfo,
		seller.ID,
	)
	if err != nil {
		return fmt.Errorf("update seller: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

// Delete removes a seller from the database by its ID.
func (r *SellerRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `DELETE FROM sellers WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete seller: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}
