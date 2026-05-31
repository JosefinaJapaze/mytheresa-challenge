package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/catalog/mocks"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/mytheresa/go-hiring-challenge/test/testutil"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCatalogHandler_HandleGet(t *testing.T) {
	sampleProducts := []models.Product{
		{
			Code:     "PROD001",
			Price:    decimal.NewFromFloat(10.99),
			Category: models.ProductCategory{Code: "CLOTHING"},
		},
		{
			Code:     "PROD002",
			Price:    decimal.NewFromFloat(12.49),
			Category: models.ProductCategory{Code: "SHOES"},
		},
	}

	t.Run("returns products with code price and category", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(mock.Anything,10, 0, models.ProductFilter{}).Return(sampleProducts, int64(8), nil)

		rr := performCatalogRequest(t, mockLister, "")

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, []ProductResponseItem{
			{Code: "PROD001", Price: 10.99, Category: "CLOTHING"},
			{Code: "PROD002", Price: 12.49, Category: "SHOES"},
		}, response.Products)
		assert.Equal(t, int64(8), response.Total)
	})

	t.Run("returns empty list when no products", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(mock.Anything,10, 0, models.ProductFilter{}).Return([]models.Product{}, int64(0), nil)

		rr := performCatalogRequest(t, mockLister, "")

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Empty(t, response.Products)
		assert.Equal(t, int64(0), response.Total)
	})

	t.Run("returns 500 when product lister fails", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(mock.Anything,10, 0, models.ProductFilter{}).Return(nil, int64(0), errors.New("database unavailable"))

		rr := performCatalogRequest(t, mockLister, "")

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		testutil.AssertErrorJSON(t, rr, "internal server error")
	})

	t.Run("uses provided limit and offset", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(mock.Anything,5, 2, models.ProductFilter{}).Return(sampleProducts, int64(8), nil)

		rr := performCatalogRequest(t, mockLister, "limit=5&offset=2")

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Len(t, response.Products, 2)
		assert.Equal(t, int64(8), response.Total)
	})

	t.Run("defaults limit to 10 when limit is zero", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(mock.Anything,10, 0, models.ProductFilter{}).Return(sampleProducts, int64(8), nil)

		rr := performCatalogRequest(t, mockLister, "limit=0")

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("accepts minimum and maximum limit values", func(t *testing.T) {
		t.Run("limit=1", func(t *testing.T) {
			mockLister := mocks.NewMockProductLister(t)
			mockLister.EXPECT().GetAllProducts(mock.Anything,1, 0, models.ProductFilter{}).Return(sampleProducts[:1], int64(8), nil)

			rr := performCatalogRequest(t, mockLister, "limit=1")
			assert.Equal(t, http.StatusOK, rr.Code)
		})

		t.Run("limit=100", func(t *testing.T) {
			mockLister := mocks.NewMockProductLister(t)
			mockLister.EXPECT().GetAllProducts(mock.Anything,100, 0, models.ProductFilter{}).Return(sampleProducts, int64(8), nil)

			rr := performCatalogRequest(t, mockLister, "limit=100")
			assert.Equal(t, http.StatusOK, rr.Code)
		})
	})

	t.Run("returns 400 for invalid query parameters", func(t *testing.T) {
		tests := []struct {
			name  string
			query string
			body  string
		}{
			{name: "invalid limit", query: "limit=abc", body: "invalid limit"},
			{name: "invalid offset", query: "offset=abc", body: "invalid offset"},
			{name: "limit below minimum", query: "limit=-1", body: "limit must be between 1 and 100"},
			{name: "limit above maximum", query: "limit=101", body: "limit must be between 1 and 100"},
			{name: "negative offset", query: "offset=-1", body: "offset must not be negative"},
			{name: "invalid price_less_than", query: "price_less_than=abc", body: "invalid price_less_than"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mockLister := mocks.NewMockProductLister(t)

				rr := performCatalogRequest(t, mockLister, tt.query)

				assert.Equal(t, http.StatusBadRequest, rr.Code)
				testutil.AssertErrorJSON(t, rr, tt.body)
			})
		}
	})

	t.Run("filters products by category", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(mock.Anything,10, 0, models.ProductFilter{Category: "CLOTHING"}).
			Return([]models.Product{sampleProducts[0]}, int64(3), nil)

		rr := performCatalogRequest(t, mockLister, "category=CLOTHING")

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, []ProductResponseItem{
			{Code: "PROD001", Price: 10.99, Category: "CLOTHING"},
		}, response.Products)
		assert.Equal(t, int64(3), response.Total)
	})

	t.Run("filters products by price less than", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		priceLessThan := 11.00
		mockLister.EXPECT().GetAllProducts(mock.Anything,10, 0, models.ProductFilter{PriceLessThan: &priceLessThan}).
			Return([]models.Product{sampleProducts[0]}, int64(1), nil)

		rr := performCatalogRequest(t, mockLister, "price_less_than=11.00")

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, []ProductResponseItem{
			{Code: "PROD001", Price: 10.99, Category: "CLOTHING"},
		}, response.Products)
		assert.Equal(t, int64(1), response.Total)
	})

	t.Run("filters products by category and price less than", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		priceLessThan := 20.00
		mockLister.EXPECT().GetAllProducts(mock.Anything,10, 0, models.ProductFilter{
			Category:      "SHOES",
			PriceLessThan: &priceLessThan,
		}).Return([]models.Product{sampleProducts[1]}, int64(1), nil)

		rr := performCatalogRequest(t, mockLister, "category=SHOES&price_less_than=20.00")

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, []ProductResponseItem{
			{Code: "PROD002", Price: 12.49, Category: "SHOES"},
		}, response.Products)
		assert.Equal(t, int64(1), response.Total)
	})
}

func performCatalogRequest(t *testing.T, lister ProductLister, query string) *httptest.ResponseRecorder {
	t.Helper()

	handler := NewCatalogHandler(lister)

	url := "/catalog"
	if query != "" {
		url += "?" + query
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	handler.HandleGet(rr, req)

	return rr
}

func TestCatalogHandler_HandleGetByCode(t *testing.T) {
	variantPrice := decimal.NewFromFloat(11.99)
	sampleProduct := models.Product{
		Code:     "PROD001",
		Price:    decimal.NewFromFloat(10.99),
		Category: models.ProductCategory{Code: "CLOTHING"},
		Variants: []models.Variant{
			{Name: "Variant A", SKU: "SKU001A", Price: &variantPrice},
			{Name: "Variant B", SKU: "SKU001B"},
		},
	}

	t.Run("returns product details with category and variants", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetProductByCode(mock.Anything, "PROD001").Return(sampleProduct, nil)

		rr := performProductDetailRequest(t, mockLister, "PROD001")

		assert.Equal(t, http.StatusOK, rr.Code)

		var response ProductDetailResponse
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, ProductDetailResponse{
			Code:     "PROD001",
			Price:    10.99,
			Category: "CLOTHING",
			Variants: []VariantResponseItem{
				{Name: "Variant A", SKU: "SKU001A", Price: 11.99},
				{Name: "Variant B", SKU: "SKU001B", Price: 10.99},
			},
		}, response)
	})

	t.Run("returns 404 when product is not found", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetProductByCode(mock.Anything, "UNKNOWN").Return(models.Product{}, models.ErrProductNotFound)

		rr := performProductDetailRequest(t, mockLister, "UNKNOWN")

		assert.Equal(t, http.StatusNotFound, rr.Code)
		testutil.AssertErrorJSON(t, rr, "product not found")
	})

	t.Run("returns 400 when product code is empty", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)

		rr := performProductDetailRequest(t, mockLister, "")

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		testutil.AssertErrorJSON(t, rr, "product code is required")
	})

	t.Run("returns 500 when product lister fails", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetProductByCode(mock.Anything, "PROD001").Return(models.Product{}, errors.New("database unavailable"))

		rr := performProductDetailRequest(t, mockLister, "PROD001")

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		testutil.AssertErrorJSON(t, rr, "internal server error")
	})
}

func performProductDetailRequest(t *testing.T, lister ProductLister, code string) *httptest.ResponseRecorder {
	t.Helper()

	handler := NewCatalogHandler(lister)

	req, err := http.NewRequest(http.MethodGet, "/catalog/"+code, nil)
	require.NoError(t, err)
	req.SetPathValue("code", code)

	rr := httptest.NewRecorder()
	handler.HandleGetByCode(rr, req)

	return rr
}
