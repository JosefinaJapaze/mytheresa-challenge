package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/catalog/mocks"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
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
		mockLister.EXPECT().GetAllProducts(10, 0).Return(sampleProducts, int64(8), nil)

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
		mockLister.EXPECT().GetAllProducts(10, 0).Return([]models.Product{}, int64(0), nil)

		rr := performCatalogRequest(t, mockLister, "")

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Empty(t, response.Products)
		assert.Equal(t, int64(0), response.Total)
	})

	t.Run("returns 500 when product lister fails", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(10, 0).Return(nil, int64(0), errors.New("database unavailable"))

		rr := performCatalogRequest(t, mockLister, "")

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assert.Contains(t, rr.Body.String(), "database unavailable")
	})

	t.Run("uses provided limit and offset", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(5, 2).Return(sampleProducts, int64(8), nil)

		rr := performCatalogRequest(t, mockLister, "limit=5&offset=2")

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Len(t, response.Products, 2)
		assert.Equal(t, int64(8), response.Total)
	})

	t.Run("defaults limit to 10 when limit is zero", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts(10, 0).Return(sampleProducts, int64(8), nil)

		rr := performCatalogRequest(t, mockLister, "limit=0")

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("accepts minimum and maximum limit values", func(t *testing.T) {
		t.Run("limit=1", func(t *testing.T) {
			mockLister := mocks.NewMockProductLister(t)
			mockLister.EXPECT().GetAllProducts(1, 0).Return(sampleProducts[:1], int64(8), nil)

			rr := performCatalogRequest(t, mockLister, "limit=1")
			assert.Equal(t, http.StatusOK, rr.Code)
		})

		t.Run("limit=100", func(t *testing.T) {
			mockLister := mocks.NewMockProductLister(t)
			mockLister.EXPECT().GetAllProducts(100, 0).Return(sampleProducts, int64(8), nil)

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
			{name: "negative offset", query: "offset=-1", body: "offset must be greater than 0"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mockLister := mocks.NewMockProductLister(t)

				rr := performCatalogRequest(t, mockLister, tt.query)

				assert.Equal(t, http.StatusBadRequest, rr.Code)
				assert.Contains(t, rr.Body.String(), tt.body)
			})
		}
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
