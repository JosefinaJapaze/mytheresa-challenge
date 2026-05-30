package models

import (
	"errors"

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

func (r *ProductsRepository) GetAllProducts(limit int, offset int, filter ProductFilter) ([]Product, int64, error) {
	query := r.applyFilters(r.db.Model(&Product{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []Product
	if err := r.applyFilters(r.db.Preload("Category").Preload("Variants"), filter).
		Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

func (r *ProductsRepository) GetProductByCode(code string) (Product, error) {
	var product Product
	err := r.db.Preload("Category").Preload("Variants").Where("code = ?", code).First(&product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Product{}, ErrProductNotFound
		}
		return Product{}, err
	}
	return product, nil
}

func (r *ProductsRepository) applyFilters(db *gorm.DB, filter ProductFilter) *gorm.DB {
	if filter.Category != "" {
		db = db.Where("category_id IN (?)", r.db.Model(&ProductCategory{}).Select("id").Where("code = ?", filter.Category))
	}
	if filter.PriceLessThan != nil {
		db = db.Where("price < ?", filter.PriceLessThan)
	}
	return db
}
