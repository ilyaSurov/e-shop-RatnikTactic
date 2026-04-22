// internal/service/product_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
)

// ProductListParams — параметры витринного списка товаров.
type ProductListParams struct {
	Limit       int
	Offset      int
	CategoryIDs []uint
	Search      string
	Sort        string
}

type ProductService struct {
	productRepo               *repository.ProductRepository
	productCharacteristicRepo *repository.ProductCharacteristicRepository
}

func NewProductService(
	productRepo *repository.ProductRepository,
	productCharacteristicRepo *repository.ProductCharacteristicRepository,
) *ProductService {
	return &ProductService{
		productRepo:               productRepo,
		productCharacteristicRepo: productCharacteristicRepo,
	}
}

func (s *ProductService) CreateProduct(ctx context.Context, p *model.Product) error {
	return s.productRepo.CreateProduct(ctx, p)
}

func (s *ProductService) UpdateProduct(ctx context.Context, p *model.Product) error {
	return s.productRepo.UpdateProduct(ctx, p)
}

func (s *ProductService) DeleteProduct(ctx context.Context, productID uint) error {
	return s.productRepo.DeleteProduct(ctx, productID)
}

func (s *ProductService) GetProductByID(ctx context.Context, productID uint) (*model.Product, error) {
	p, err := s.productRepo.GetProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	if err := s.attachCharacteristics(ctx, []*model.Product{p}); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductService) ListProducts(ctx context.Context, p ProductListParams) ([]model.Product, error) {
	if p.Limit <= 0 {
		p.Limit = 20
	}
	if p.Limit > 200 {
		p.Limit = 200
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	products, err := s.productRepo.ListProducts(ctx, p.Limit, p.Offset, p.CategoryIDs, p.Search, p.Sort)
	if err != nil {
		return nil, err
	}
	ptrs := make([]*model.Product, len(products))
	for i := range products {
		ptrs[i] = &products[i]
	}
	if err := s.attachCharacteristics(ctx, ptrs); err != nil {
		return nil, err
	}
	return products, nil
}

func (s *ProductService) attachCharacteristics(ctx context.Context, products []*model.Product) error {
	if len(products) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(products))
	for _, p := range products {
		ids = append(ids, p.ID)
	}
	rows, err := s.productCharacteristicRepo.ListWithTitlesByProductIDs(ctx, ids)
	if err != nil {
		return err
	}
	byProduct := make(map[uint][]model.ProductCharacteristicItem)
	for _, row := range rows {
		byProduct[row.ProductID] = append(byProduct[row.ProductID], model.ProductCharacteristicItem{
			ID:               row.ID,
			CharacteristicID: row.CharacteristicID,
			Title:            row.Title,
			Value:            row.Value,
		})
	}
	for _, p := range products {
		if list, ok := byProduct[p.ID]; ok {
			p.Characteristics = list
		}
	}
	return nil
}
