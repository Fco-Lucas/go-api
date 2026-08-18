package product

import (
	"context"
	"fmt"
	"net/http"

	"api/internal/apierr"
)

type Service interface {
	List(ctx context.Context) ([]ProductResponse, error)
	GetByID(ctx context.Context, id string) (ProductResponse, error)
	Create(ctx context.Context, req CreateProductRequest) (ProductResponse, error)
	Update(ctx context.Context, id string, req UpdateProductRequest) (ProductResponse, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) List(ctx context.Context) ([]ProductResponse, error) {
	products, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	// Se não tiver produtos, retorna slice vazio — nunca nil.
	// nil vira null no JSON, []ProductResponse{} vira [].
	resp := make([]ProductResponse, len(products))
	for i, p := range products {
		resp[i] = toResponse(p)
	}
	return resp, nil
}

func (s *service) GetByID(ctx context.Context, id string) (ProductResponse, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return ProductResponse{}, err
	}
	return toResponse(p), nil
}

func (s *service) Create(ctx context.Context, req CreateProductRequest) (ProductResponse, error) {
	// Validação de domínio — além das tags do validator no DTO.
	// Regras de negócio que não cabem em uma tag simples ficam aqui.
	if req.Price <= 0 {
		return ProductResponse{}, apierr.New(
			http.StatusUnprocessableEntity,
			"price must be greater than zero",
		)
	}

	// Mapeia o DTO de entrada para a entidade de domínio.
	// O repository não conhece DTOs — só conhece Product.
	p := Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}

	created, err := s.repo.Create(ctx, p)
	if err != nil {
		return ProductResponse{}, fmt.Errorf("create product: %w", err)
	}

	return toResponse(created), nil
}

func (s *service) Update(ctx context.Context, id string, req UpdateProductRequest) (ProductResponse, error) {
	// Busca o produto existente antes de atualizar.
	// Se não existir, o repository já retorna apierr.ErrNotFound.
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return ProductResponse{}, err
	}

	// Merge — só sobrescreve os campos que vieram preenchidos.
	// Assim o cliente pode enviar só o que quer alterar.
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.Price > 0 {
		existing.Price = req.Price
	}
	if req.Stock >= 0 {
		existing.Stock = req.Stock
	}

	updated, err := s.repo.Update(ctx, existing)
	if err != nil {
		return ProductResponse{}, fmt.Errorf("update product: %w", err)
	}

	return toResponse(updated), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	return nil
}
