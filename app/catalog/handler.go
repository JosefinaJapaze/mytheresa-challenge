package catalog

import (
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/models"
)

type Response struct {
	Products []ProductResponseItem `json:"products"`
}

type ProductResponseItem struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

type ProductLister interface {
	GetAllProducts() ([]models.Product, error)
}

type CatalogHandler struct {
	productLister ProductLister
}

func NewCatalogHandler(productLister ProductLister) *CatalogHandler {
	return &CatalogHandler{
		productLister: productLister,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	res, err := h.productLister.GetAllProducts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Map response
	products := make([]ProductResponseItem, len(res))
	for i, p := range res {
		products[i] = ProductResponseItem{
			Code:     p.Code,
			Price:    p.Price.InexactFloat64(),
			Category: p.Category.Code,
		}
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Products: products,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
