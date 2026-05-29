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
	t.Run("returns products with code price and category", func(t *testing.T) {
		products := []models.Product{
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

		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts().Return(products, nil)

		rr := performCatalogRequest(t, mockLister)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, []ProductResponseItem{
			{Code: "PROD001", Price: 10.99, Category: "CLOTHING"},
			{Code: "PROD002", Price: 12.49, Category: "SHOES"},
		}, response.Products)
	})

	t.Run("returns empty list when no products", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts().Return([]models.Product{}, nil)

		rr := performCatalogRequest(t, mockLister)

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Empty(t, response.Products)
	})

	t.Run("returns 500 when product lister fails", func(t *testing.T) {
		mockLister := mocks.NewMockProductLister(t)
		mockLister.EXPECT().GetAllProducts().Return(nil, errors.New("database unavailable"))

		rr := performCatalogRequest(t, mockLister)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assert.Contains(t, rr.Body.String(), "database unavailable")
	})
}

func performCatalogRequest(t *testing.T, lister ProductLister) *httptest.ResponseRecorder {
	t.Helper()

	handler := NewCatalogHandler(lister)

	req, err := http.NewRequest(http.MethodGet, "/catalog", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	handler.HandleGet(rr, req)

	return rr
}
