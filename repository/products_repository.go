package repository

import (
	"context"
	"errors"

	"github.com/mytheresa/go-hiring-challenge/models"
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetAllProducts(ctx context.Context, limit int, offset int, filter models.ProductFilter) ([]models.Product, int64, error) {
	query := r.applyFilters(r.db.WithContext(ctx).Model(&models.Product{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []models.Product
	if err := r.applyFilters(r.db.WithContext(ctx).Preload("Category").Preload("Variants"), filter).
		Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

func (r *ProductsRepository) GetProductByCode(ctx context.Context, code string) (models.Product, error) {
	var product models.Product
	err := r.db.WithContext(ctx).Preload("Category").Preload("Variants").Where("code = ?", code).First(&product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.Product{}, models.ErrProductNotFound
		}
		return models.Product{}, err
	}
	return product, nil
}

func (r *ProductsRepository) applyFilters(db *gorm.DB, filter models.ProductFilter) *gorm.DB {
	if filter.Category != "" {
		db = db.Where("category_id IN (?)", r.db.Model(&models.ProductCategory{}).Select("id").Where("code = ?", filter.Category))
	}
	if filter.PriceLessThan != nil {
		db = db.Where("price < ?", filter.PriceLessThan)
	}
	return db
}
