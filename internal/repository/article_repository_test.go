package repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"personal-blog-api/internal/model"
)

func TestArticleRepositoryCRUDAndFilters(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().UTC()

	first := &model.Article{
		Title:     "Go SQLite Guide",
		Summary:   "Build an API with Go and SQLite",
		Content:   "Detailed guide content",
		Tags:      []string{"go", "sqlite"},
		Status:    model.StatusDraft,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("create first article: %v", err)
	}

	second := &model.Article{
		Title:     "Gin Web Framework",
		Summary:   "HTTP routing with Gin",
		Content:   "Gin router content",
		Tags:      []string{"go", "gin"},
		Status:    model.StatusDraft,
		CreatedAt: now.Add(time.Minute),
		UpdatedAt: now.Add(time.Minute),
	}
	if err := repo.Create(ctx, second); err != nil {
		t.Fatalf("create second article: %v", err)
	}

	third := &model.Article{
		Title:     "Advanced Go Testing",
		Summary:   "Testing techniques in Go",
		Content:   "Testing content",
		Tags:      []string{"go", "testing"},
		Status:    model.StatusPublished,
		CreatedAt: now.Add(2 * time.Minute),
		UpdatedAt: now.Add(2 * time.Minute),
	}
	if err := repo.Create(ctx, third); err != nil {
		t.Fatalf("create third article: %v", err)
	}

	got, err := repo.GetByID(ctx, first.ID)
	if err != nil {
		t.Fatalf("get article: %v", err)
	}
	if got.Title != first.Title || len(got.Tags) != 2 {
		t.Fatalf("unexpected article: %#v", got)
	}

	items, total, err := repo.List(ctx, ListOptions{Tag: "sqlite", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list by tag: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != first.ID {
		t.Fatalf("unexpected tag filter result: total=%d items=%#v", total, items)
	}

	items, total, err = repo.List(ctx, ListOptions{Keyword: "go", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list by keyword: %v", err)
	}
	if total != 2 {
		t.Fatalf("expected two keyword matches, got %d", total)
	}

	pageOne, total, err := repo.List(ctx, ListOptions{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("list first page: %v", err)
	}
	pageTwo, total, err := repo.List(ctx, ListOptions{Page: 2, PageSize: 2})
	if err != nil {
		t.Fatalf("list second page: %v", err)
	}
	if total != 3 || len(pageOne) != 2 || len(pageTwo) != 1 {
		t.Fatalf("unexpected pagination: total=%d page1=%d page2=%d", total, len(pageOne), len(pageTwo))
	}

	first.Title = "Updated Go SQLite Guide"
	first.Tags = []string{"go", "database"}
	first.UpdatedAt = time.Now().UTC()
	if err := repo.Update(ctx, first); err != nil {
		t.Fatalf("update article: %v", err)
	}
	got, err = repo.GetByID(ctx, first.ID)
	if err != nil {
		t.Fatalf("get updated article: %v", err)
	}
	if got.Title != "Updated Go SQLite Guide" || got.Tags[1] != "database" {
		t.Fatalf("unexpected updated article: %#v", got)
	}

	if err := repo.UpdateStatus(ctx, first.ID, model.StatusPublished, time.Now().UTC()); err != nil {
		t.Fatalf("update status: %v", err)
	}
	got, err = repo.GetByID(ctx, first.ID)
	if err != nil {
		t.Fatalf("get after status update: %v", err)
	}
	if got.Status != model.StatusPublished {
		t.Fatalf("expected published status, got %s", got.Status)
	}

	if err := repo.Delete(ctx, second.ID); err != nil {
		t.Fatalf("delete article: %v", err)
	}
	if _, err := repo.GetByID(ctx, second.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func newTestRepository(t *testing.T) *ArticleRepository {
	t.Helper()

	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	if err := Migrate(db); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return NewArticleRepository(db)
}
