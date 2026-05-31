package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/app/api"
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

type ProductDetailResponse struct {
	Code     string                `json:"code"`
	Price    float64               `json:"price"`
	Category string                `json:"category"`
	Variants []VariantResponseItem `json:"variants"`
}

type VariantResponseItem struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type ProductLister interface {
	GetAllProducts(ctx context.Context, limit int, offset int, filter models.ProductFilter) ([]models.Product, int64, error)
	GetProductByCode(ctx context.Context, code string) (models.Product, error)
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
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	filter, err := parseFilters(r.URL.Query())
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	res, total, err := h.productLister.GetAllProducts(r.Context(), limit, offset, filter)
	if err != nil {
		api.LogInternalError("get all products", err)
		api.InternalServerError(w)
		return
	}

	products := make([]ProductResponseItem, len(res))
	for i, p := range res {
		products[i] = ProductResponseItem{
			Code:     p.Code,
			Price:    p.Price.InexactFloat64(),
			Category: p.Category.Code,
		}
	}

	api.OKResponse(w, Response{
		Products: products,
		Total:    total,
	})
}

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	product, err := h.productLister.GetProductByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, models.ErrProductNotFound) {
			api.ErrorResponse(w, http.StatusNotFound, "product not found")
			return
		}
		api.LogInternalError("get product by code", err)
		api.InternalServerError(w)
		return
	}

	variants := make([]VariantResponseItem, len(product.Variants))
	for i, v := range product.Variants {
		variants[i] = VariantResponseItem{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: v.EffectivePrice(product.Price),
		}
	}

	api.OKResponse(w, ProductDetailResponse{
		Code:     product.Code,
		Price:    product.Price.InexactFloat64(),
		Category: product.Category.Code,
		Variants: variants,
	})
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
