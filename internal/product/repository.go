package product

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api/internal/apierr"

	"github.com/google/uuid"
)

// Repository define o contrato — o que a camada de banco precisa fazer.
// O service depende dessa interface, não da implementação concreta.
type Repository interface {
	FindAll(ctx context.Context) ([]Product, error)
	FindByID(ctx context.Context, id string) (Product, error)
	Create(ctx context.Context, p Product) (Product, error)
	Update(ctx context.Context, p Product) (Product, error)
	Delete(ctx context.Context, id string) error
}

// sqliteRepository é a implementação concreta para SQLite.
// É privada — ninguém de fora instancia isso diretamente.
type sqliteRepository struct {
	db *sql.DB
}

// NewRepository é o construtor — recebe a conexão e retorna a interface.
// Retornar a interface (não o ponteiro concreto) força o uso do contrato.
func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

func (r *sqliteRepository) FindAll(ctx context.Context) ([]Product, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, price, stock, created_at, updated_at
		FROM products
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		var createdAt, updatedAt string

		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description,
			&p.Price, &p.Stock, &createdAt, &updatedAt,
		); err != nil {
			return nil, err
		}

		// SQLite guarda datetime como string — precisamos converter
		p.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		p.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		products = append(products, p)
	}

	// rows.Err() captura erros que aconteceram durante a iteração
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *sqliteRepository) FindByID(ctx context.Context, id string) (Product, error) {
	var p Product
	var createdAt, updatedAt string

	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, description, price, stock, created_at, updated_at
		FROM products WHERE id = $1
	`, id).Scan(
		&p.ID, &p.Name, &p.Description,
		&p.Price, &p.Stock, &createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Product{}, apierr.ErrNotFound
		}
		return Product{}, err
	}

	p.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	p.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return p, nil
}

func (r *sqliteRepository) Create(ctx context.Context, p Product) (Product, error) {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO products (id, name, description, price, stock, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`,
		p.ID, p.Name, p.Description,
		p.Price, p.Stock,
		p.CreatedAt.Format(time.RFC3339),
		p.UpdatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return Product{}, err
	}

	return p, nil
}

func (r *sqliteRepository) Update(ctx context.Context, p Product) (Product, error) {
	p.UpdatedAt = time.Now().UTC()

	result, err := r.db.ExecContext(ctx, `
		UPDATE products
		SET name = $1, description = $2, price = $3, stock = $4, updated_at = $5
		WHERE id = $6
	`,
		p.Name, p.Description, p.Price,
		p.Stock, p.UpdatedAt.Format(time.RFC3339),
		p.ID,
	)
	if err != nil {
		return Product{}, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return Product{}, err
	}
	if rowsAffected == 0 {
		return Product{}, apierr.ErrNotFound
	}

	return p, nil
}

func (r *sqliteRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM products WHERE id = $1
	`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return apierr.ErrNotFound
	}

	return nil
}
