package categories

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

const maxCategoryCodeLen = 32

type Response struct {
	Categories []CategoriesResponseItem `json:"categories"`
}

type CategoriesResponseItem struct {
	Code string `json:"code"`
}

type CategoryStore interface {
	GetAllCategories(ctx context.Context) ([]models.ProductCategory, error)
	CreateCategory(ctx context.Context, category models.ProductCategory) error
}

type CategoriesHandler struct {
	categoryStore CategoryStore
}

type CreateCategoryRequest struct {
	Code string `json:"code"`
}

func NewCategoriesHandler(categoryStore CategoryStore) *CategoriesHandler {
	return &CategoriesHandler{
		categoryStore: categoryStore,
	}
}

func (h *CategoriesHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	res, err := h.categoryStore.GetAllCategories(r.Context())
	if err != nil {
		api.LogInternalError("get all categories", err)
		api.InternalServerError(w)
		return
	}

	categories := make([]CategoriesResponseItem, len(res))
	for i, c := range res {
		categories[i] = CategoriesResponseItem{
			Code: c.Code,
		}
	}

	api.OKResponse(w, Response{
		Categories: categories,
	})
}

func (h *CategoriesHandler) HandlePost(w http.ResponseWriter, r *http.Request) {
	var request CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	request.Code = strings.ToUpper(strings.TrimSpace(request.Code))

	if request.Code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "code is required")
		return
	}

	if len(request.Code) > maxCategoryCodeLen {
		api.ErrorResponse(w, http.StatusBadRequest, "code must be at most 32 characters")
		return
	}

	category := models.ProductCategory{
		Code: request.Code,
	}

	if err := h.categoryStore.CreateCategory(r.Context(), category); err != nil {
		if errors.Is(err, models.ErrCategoryAlreadyExists) {
			api.ErrorResponse(w, http.StatusConflict, err.Error())
			return
		}
		api.LogInternalError("create category", err)
		api.InternalServerError(w)
		return
	}

	api.CreatedResponse(w, CategoriesResponseItem{
		Code: category.Code,
	})
}
