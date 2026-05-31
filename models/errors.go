package models

import "errors"

var ErrProductNotFound = errors.New("product not found")
var ErrCategoryAlreadyExists = errors.New("category already exists")
