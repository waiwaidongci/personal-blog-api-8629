package service

import (
	"errors"

	"personal-blog-api/internal/repository"
)

func IsArticleNotFound(err error) bool {
	return repository.IsNotFound(err) || errors.Is(err, ErrArticleNotFound)
}
