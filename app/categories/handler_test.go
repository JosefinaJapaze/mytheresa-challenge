package categories

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/app/categories/mocks"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoriesHandler_HandleGet(t *testing.T) {
	sampleCategories := []models.ProductCategory{
		{Code: "ACCESSORIES"},
		{Code: "CLOTHING"},
		{Code: "SHOES"},
	}

	t.Run("returns categories with code", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)
		mockRepo.EXPECT().GetAllCategories().Return(sampleCategories, nil)

		rr := performCategoriesGetRequest(t, mockRepo)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, []CategoriesResponseItem{
			{Code: "ACCESSORIES"},
			{Code: "CLOTHING"},
			{Code: "SHOES"},
		}, response.Categories)
	})

	t.Run("returns empty list when no categories", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)
		mockRepo.EXPECT().GetAllCategories().Return([]models.ProductCategory{}, nil)

		rr := performCategoriesGetRequest(t, mockRepo)

		assert.Equal(t, http.StatusOK, rr.Code)

		var response Response
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Empty(t, response.Categories)
	})

	t.Run("returns 500 when categories repository fails", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)
		mockRepo.EXPECT().GetAllCategories().Return(nil, errors.New("database unavailable"))

		rr := performCategoriesGetRequest(t, mockRepo)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assertErrorJSON(t, rr, "internal server error")
	})
}

func TestCategoriesHandler_HandlePost(t *testing.T) {
	t.Run("creates category and returns 201 with code", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)
		mockRepo.EXPECT().CreateCategory(models.ProductCategory{Code: "BAGS"}).Return(nil)

		rr := performCategoriesPostRequest(t, mockRepo, `{"code":"BAGS"}`)

		assert.Equal(t, http.StatusCreated, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response CategoriesResponseItem
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, CategoriesResponseItem{Code: "BAGS"}, response)
	})

	t.Run("trims whitespace from code", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)
		mockRepo.EXPECT().CreateCategory(models.ProductCategory{Code: "BAGS"}).Return(nil)

		rr := performCategoriesPostRequest(t, mockRepo, `{"code":"  BAGS  "}`)

		assert.Equal(t, http.StatusCreated, rr.Code)

		var response CategoriesResponseItem
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
		assert.Equal(t, CategoriesResponseItem{Code: "BAGS"}, response)
	})

	t.Run("returns 400 for invalid request body", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)

		rr := performCategoriesPostRequest(t, mockRepo, `{invalid`)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assertErrorJSON(t, rr, "invalid request body")
	})

	t.Run("returns 400 when code is empty", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)

		rr := performCategoriesPostRequest(t, mockRepo, `{"code":""}`)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assertErrorJSON(t, rr, "code is required")
	})

	t.Run("returns 400 when code is whitespace only", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)

		rr := performCategoriesPostRequest(t, mockRepo, `{"code":"   "}`)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assertErrorJSON(t, rr, "code is required")
	})

	t.Run("returns 409 when category already exists", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)
		mockRepo.EXPECT().CreateCategory(models.ProductCategory{Code: "CLOTHING"}).Return(models.ErrCategoryAlreadyExists)

		rr := performCategoriesPostRequest(t, mockRepo, `{"code":"CLOTHING"}`)

		assert.Equal(t, http.StatusConflict, rr.Code)
		assertErrorJSON(t, rr, "category already exists")
	})

	t.Run("returns 500 when repository fails", func(t *testing.T) {
		mockRepo := mocks.NewMockCategoryStore(t)
		mockRepo.EXPECT().CreateCategory(models.ProductCategory{Code: "BAGS"}).Return(errors.New("database unavailable"))

		rr := performCategoriesPostRequest(t, mockRepo, `{"code":"BAGS"}`)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assertErrorJSON(t, rr, "internal server error")
	})
}

func performCategoriesGetRequest(t *testing.T, repo CategoryStore) *httptest.ResponseRecorder {
	t.Helper()

	handler := NewCategoriesHandler(repo)

	req, err := http.NewRequest(http.MethodGet, "/categories", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	handler.HandleGet(rr, req)

	return rr
}

func performCategoriesPostRequest(t *testing.T, repo CategoryStore, body string) *httptest.ResponseRecorder {
	t.Helper()

	handler := NewCategoriesHandler(repo)

	req, err := http.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler.HandlePost(rr, req)

	return rr
}

func assertErrorJSON(t *testing.T, rr *httptest.ResponseRecorder, message string) {
	t.Helper()

	expected, err := json.Marshal(map[string]string{"error": message})
	require.NoError(t, err)
	assert.JSONEq(t, string(expected), rr.Body.String())
}
