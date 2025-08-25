package inventory

import (
	"gorm.io/gorm"
)

type Repository interface {
	CreateProduct(product *Product) error
	GetProductByID(id uint) (*Product, error)
	GetAllProducts() ([]Product, error)
	UpdateProduct(product *Product) error
	DeleteProduct(id uint) error
}
type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}

}
func (r *repository) CreateProduct(product *Product) error {
	return r.db.Create(product).Error
}
func (r *repository) GetProductByID(id uint) (*Product, error) {
	var product Product
	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}
func (r *repository) GetAllProducts() ([]Product, error) {
	var products []Product
	err := r.db.Find(&products).Error
	return products, err
}
func (r *repository) UpdateProduct(product *Product) error {
	return r.db.Save(product).Error
}
func (r *repository) DeleteProduct(id uint) error {
	return r.db.Delete(&Product{}, id).Error
}
