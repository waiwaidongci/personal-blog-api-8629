package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"personal-blog-api/internal/model"
	"personal-blog-api/internal/repository"
)

func TestArticleServiceLifecycle(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, err := svc.Create(ctx, CreateArticleInput{
		Title:   "Hello Blog",
		Summary: "First post",
		Content: "Post body",
		Tags:    []string{"intro", "go"},
	})
	if err != nil {
		t.Fatalf("create article: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected assigned id")
	}
	if created.Status != model.StatusDraft {
		t.Fatalf("expected draft status, got %s", created.Status)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Fatalf("expected timestamps, got created=%v updated=%v", created.CreatedAt, created.UpdatedAt)
	}

	published, err := svc.Publish(ctx, created.ID)
	if err != nil {
		t.Fatalf("publish article: %v", err)
	}
	if published.Status != model.StatusPublished {
		t.Fatalf("expected published status, got %s", published.Status)
	}

	publishedAgain, err := svc.Publish(ctx, created.ID)
	if err != nil {
		t.Fatalf("idempotent publish: %v", err)
	}
	if publishedAgain.Status != model.StatusPublished {
		t.Fatalf("expected published status after repeated publish, got %s", publishedAgain.Status)
	}

	unpublished, err := svc.Unpublish(ctx, created.ID)
	if err != nil {
		t.Fatalf("unpublish article: %v", err)
	}
	if unpublished.Status != model.StatusDraft {
		t.Fatalf("expected draft status, got %s", unpublished.Status)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete article: %v", err)
	}
	if _, err := svc.GetByID(ctx, created.ID); !errors.Is(err, ErrArticleNotFound) {
		t.Fatalf("expected ErrArticleNotFound after delete, got %v", err)
	}
}

func TestArticleServiceValidation(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.Create(ctx, CreateArticleInput{Title: "  ", Content: "body"})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for blank title, got %v", err)
	}

	_, err = svc.Create(ctx, CreateArticleInput{Title: "Title", Content: " "})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for blank content, got %v", err)
	}

	_, err = svc.Publish(ctx, 9999)
	if !errors.Is(err, ErrArticleNotFound) {
		t.Fatalf("expected ErrArticleNotFound for missing id, got %v", err)
	}
}

func TestArticleServiceList(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	for _, input := range []CreateArticleInput{
		{Title: "Go SQLite Guide", Summary: "one", Content: "body", Tags: []string{"go", "sqlite"}},
		{Title: "Gin Web Framework", Summary: "two", Content: "body", Tags: []string{"gin", "go"}},
		{Title: "Advanced Go Testing", Summary: "three", Content: "body", Tags: []string{"testing"}},
	} {
		if _, err := svc.Create(ctx, input); err != nil {
			t.Fatalf("create list fixture: %v", err)
		}
	}

	all, err := svc.List(ctx, ListParams{Page: 0, PageSize: 0})
	if err != nil {
		t.Fatalf("list articles: %v", err)
	}
	if all.Total != 3 || all.Page != 1 || all.PageSize != 10 || len(all.Items) != 3 {
		t.Fatalf("unexpected normalized list result: %#v", all)
	}

	goArticles, err := svc.List(ctx, ListParams{Tag: "go"})
	if err != nil {
		t.Fatalf("list go tag: %v", err)
	}
	if goArticles.Total != 2 {
		t.Fatalf("expected two go-tagged articles, got %d", goArticles.Total)
	}

	sqliteArticles, err := svc.List(ctx, ListParams{Keyword: "sqlite"})
	if err != nil {
		t.Fatalf("list sqlite keyword: %v", err)
	}
	if sqliteArticles.Total != 1 || sqliteArticles.Items[0].Title != "Go SQLite Guide" {
		t.Fatalf("unexpected keyword result: %#v", sqliteArticles)
	}
}

func newTestService(t *testing.T) *ArticleService {
	t.Helper()

	db, err := repository.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	if err := repository.Migrate(db); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return NewArticleService(repository.NewArticleRepository(db))
}
