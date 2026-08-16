package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"personal-blog-api/internal/model"
	"personal-blog-api/internal/repository"
)

var (
	ErrArticleNotFound   = errors.New("article not found")
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidTransition = errors.New("invalid status transition")
)

type ArticleRepository interface {
	Create(ctx context.Context, article *model.Article) error
	GetByID(ctx context.Context, id int64) (*model.Article, error)
	Update(ctx context.Context, article *model.Article) error
	UpdateStatus(ctx context.Context, id int64, status model.ArticleStatus, updatedAt time.Time) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, opts repository.ListOptions) ([]model.Article, int64, error)
}

type CreateArticleInput struct {
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type UpdateArticleInput struct {
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type ListParams struct {
	Page     int
	PageSize int
	Tag      string
	Keyword  string
}

type ArticleList struct {
	Items    []model.Article `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type ArticleService struct {
	repo ArticleRepository
}

func NewArticleService(repo ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

func (s *ArticleService) Create(ctx context.Context, input CreateArticleInput) (*model.Article, error) {
	if err := validateArticleInput(input.Title, input.Content, input.Tags); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	article := &model.Article{
		Title:     strings.TrimSpace(input.Title),
		Summary:   strings.TrimSpace(input.Summary),
		Content:   strings.TrimSpace(input.Content),
		Tags:      normalizeTags(input.Tags),
		Status:    model.StatusDraft,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, article); err != nil {
		return nil, err
	}
	return article, nil
}

func (s *ArticleService) GetByID(ctx context.Context, id int64) (*model.Article, error) {
	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if IsArticleNotFound(err) {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	if article == nil {
		return nil, ErrArticleNotFound
	}
	return article, nil
}

func (s *ArticleService) List(ctx context.Context, params ListParams) (*ArticleList, error) {
	page, pageSize := normalizePagination(params.Page, params.PageSize)
	items, total, err := s.repo.List(ctx, repository.ListOptions{
		Tag:      strings.TrimSpace(params.Tag),
		Keyword:  strings.TrimSpace(params.Keyword),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	return &ArticleList{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *ArticleService) Update(ctx context.Context, id int64, input UpdateArticleInput) (*model.Article, error) {
	if err := validateArticleInput(input.Title, input.Content, input.Tags); err != nil {
		return nil, err
	}

	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if IsArticleNotFound(err) {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	if article == nil {
		return nil, ErrArticleNotFound
	}

	article.Title = strings.TrimSpace(input.Title)
	article.Summary = strings.TrimSpace(input.Summary)
	article.Content = strings.TrimSpace(input.Content)
	article.Tags = normalizeTags(input.Tags)
	article.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, article); err != nil {
		if IsArticleNotFound(err) {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	return article, nil
}

func (s *ArticleService) Publish(ctx context.Context, id int64) (*model.Article, error) {
	return s.transition(ctx, id, model.StatusDraft, model.StatusPublished)
}

func (s *ArticleService) Unpublish(ctx context.Context, id int64) (*model.Article, error) {
	return s.transition(ctx, id, model.StatusPublished, model.StatusDraft)
}

func (s *ArticleService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if IsArticleNotFound(err) {
			return ErrArticleNotFound
		}
		return err
	}
	return nil
}

func (s *ArticleService) transition(ctx context.Context, id int64, from, to model.ArticleStatus) (*model.Article, error) {
	article, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if IsArticleNotFound(err) {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	if article == nil {
		return nil, ErrArticleNotFound
	}

	if article.Status == to {
		return article, nil
	}
	if article.Status != from {
		return nil, ErrInvalidTransition
	}

	now := time.Now().UTC()
	if err := s.repo.UpdateStatus(ctx, id, to, now); err != nil {
		if IsArticleNotFound(err) {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	article.Status = to
	article.UpdatedAt = now
	return article, nil
}

func validateArticleInput(title, content string, tags []string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("%w: content is required", ErrInvalidInput)
	}
	for _, tag := range tags {
		if strings.TrimSpace(tag) == "" {
			return fmt.Errorf("%w: tag cannot be blank", ErrInvalidInput)
		}
	}
	return nil
}

func normalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(tags))
	normalized := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, tag)
	}
	return normalized
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
