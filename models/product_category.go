package models

type ProductCategory struct {
	ID   string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Code string `gorm:"size:32;uniqueIndex;not null"`
}

func (ProductCategory) TableName() string {
	return "product_categories"
}
