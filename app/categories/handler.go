package categories

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type Response struct {
	Categories []CategoriesResponseItem `json:"categories"`
}

type CategoriesResponseItem struct {
	Code string `json:"code"`
}

type CategoriesRepository interface {
	GetAllCategories() ([]models.ProductCategory, error)
	CreateCategory(category models.ProductCategory) error
}

type CategoriesHandler struct {
	categoriesRepository CategoriesRepository
}

type CreateCategoryRequest struct {
	Code string `json:"code"`
}

func NewCategoriesHandler(categoriesRepository CategoriesRepository) *CategoriesHandler {
	return &CategoriesHandler{
		categoriesRepository: categoriesRepository,
	}
}

func (h *CategoriesHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	res, err := h.categoriesRepository.GetAllCategories()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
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

	if request.Code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "code is required")
		return
	}

	category := models.ProductCategory{
		Code: request.Code,
	}

	if err := h.categoriesRepository.CreateCategory(category); err != nil {
		if errors.Is(err, models.ErrCategoryAlreadyExists) {
			api.ErrorResponse(w, http.StatusConflict, err.Error())
			return
		}
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	api.CreatedResponse(w, CategoriesResponseItem{Code: category.Code})
}
