package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/models"
)

type Response struct {
	Products []ProductResponseItem `json:"products"`
	Total    int64                 `json:"total"`
}

type ProductResponseItem struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

type ProductLister interface {
	GetAllProducts(limit int, offset int, filter models.ProductFilter) ([]models.Product, int64, error)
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
	limit, offset, err := parsePagination(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	filter, err := parseFilters(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, total, err := h.productLister.GetAllProducts(limit, offset, filter)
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
		Total:    total,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func parsePagination(query url.Values) (limit int, offset int, err error) {
	limit = 10
	if limitStr := query.Get("limit"); limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			return 0, 0, errors.New("invalid limit")
		}
	}

	offset = 0
	if offsetStr := query.Get("offset"); offsetStr != "" {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil {
			return 0, 0, errors.New("invalid offset")
		}
	}

	if offset < 0 {
		return 0, 0, errors.New("offset must not be negative")
	}

	if limit == 0 {
		limit = 10
	} else if limit < 1 || limit > 100 {
		return 0, 0, errors.New("limit must be between 1 and 100")
	}

	return limit, offset, nil
}

func parseFilters(query url.Values) (models.ProductFilter, error) {
	filter := models.ProductFilter{
		Category: query.Get("category"),
	}

	if priceStr := query.Get("price_less_than"); priceStr != "" {
		price, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			return models.ProductFilter{}, errors.New("invalid price_less_than")
		}
		filter.PriceLessThan = &price
	}

	return filter, nil
}
