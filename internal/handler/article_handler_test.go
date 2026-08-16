package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"personal-blog-api/internal/handler"
	"personal-blog-api/internal/model"
	"personal-blog-api/internal/repository"
	"personal-blog-api/internal/router"
	"personal-blog-api/internal/service"
)

func TestArticleAPIEndToEnd(t *testing.T) {
	engine := newTestEngine(t)

	firstID := createArticle(t, engine, map[string]any{
		"title":   "Go SQLite Guide",
		"summary": "Build an API with Go and SQLite",
		"content": "Detailed guide content",
		"tags":    []string{"go", "sqlite"},
	})
	secondID := createArticle(t, engine, map[string]any{
		"title":   "Gin Web Framework",
		"summary": "HTTP routing with Gin",
		"content": "Gin router content",
		"tags":    []string{"gin"},
	})

	list := doRequest(t, engine, http.MethodGet, "/api/v1/articles?page=1&page_size=1", nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listBody struct {
		Items    []model.Article `json:"items"`
		Total    int64           `json:"total"`
		Page     int             `json:"page"`
		PageSize int             `json:"page_size"`
	}
	decodeJSON(t, list, &listBody)
	if listBody.Total != 2 || listBody.Page != 1 || listBody.PageSize != 1 || len(listBody.Items) != 1 {
		t.Fatalf("unexpected pagination body: %#v", listBody)
	}

	tagResponse := doRequest(t, engine, http.MethodGet, "/api/v1/articles?tag=sqlite", nil)
	if tagResponse.Code != http.StatusOK {
		t.Fatalf("tag filter status=%d body=%s", tagResponse.Code, tagResponse.Body.String())
	}
	var tagBody struct {
		Total int64 `json:"total"`
	}
	decodeJSON(t, tagResponse, &tagBody)
	if tagBody.Total != 1 {
		t.Fatalf("expected one sqlite article, got %d", tagBody.Total)
	}

	keywordResponse := doRequest(t, engine, http.MethodGet, "/api/v1/articles?keyword=GIN", nil)
	if keywordResponse.Code != http.StatusOK {
		t.Fatalf("keyword filter status=%d body=%s", keywordResponse.Code, keywordResponse.Body.String())
	}
	var keywordBody struct {
		Total int64 `json:"total"`
	}
	decodeJSON(t, keywordResponse, &keywordBody)
	if keywordBody.Total != 1 {
		t.Fatalf("expected one keyword article, got %d", keywordBody.Total)
	}

	update := doRequest(t, engine, http.MethodPut, "/api/v1/articles/"+formatID(firstID), map[string]any{
		"title":   "Updated Go SQLite Guide",
		"summary": "Updated summary",
		"content": "Updated content",
		"tags":    []string{"go", "database"},
	})
	if update.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", update.Code, update.Body.String())
	}
	var updated model.Article
	decodeJSON(t, update, &updated)
	if updated.Title != "Updated Go SQLite Guide" || updated.Tags[1] != "database" {
		t.Fatalf("unexpected updated article: %#v", updated)
	}

	publish := doRequest(t, engine, http.MethodPost, "/api/v1/articles/"+formatID(firstID)+"/publish", nil)
	if publish.Code != http.StatusOK {
		t.Fatalf("publish status=%d body=%s", publish.Code, publish.Body.String())
	}
	var published model.Article
	decodeJSON(t, publish, &published)
	if published.Status != model.StatusPublished {
		t.Fatalf("expected published status, got %s", published.Status)
	}

	unpublish := doRequest(t, engine, http.MethodPost, "/api/v1/articles/"+formatID(firstID)+"/unpublish", nil)
	if unpublish.Code != http.StatusOK {
		t.Fatalf("unpublish status=%d body=%s", unpublish.Code, unpublish.Body.String())
	}
	var unpublished model.Article
	decodeJSON(t, unpublish, &unpublished)
	if unpublished.Status != model.StatusDraft {
		t.Fatalf("expected draft status, got %s", unpublished.Status)
	}

	deleteResponse := doRequest(t, engine, http.MethodDelete, "/api/v1/articles/"+formatID(secondID), nil)
	if deleteResponse.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", deleteResponse.Code, deleteResponse.Body.String())
	}

	getDeleted := doRequest(t, engine, http.MethodGet, "/api/v1/articles/"+formatID(secondID), nil)
	if getDeleted.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for deleted article, got %d body=%s", getDeleted.Code, getDeleted.Body.String())
	}
}

func newTestEngine(t *testing.T) *gin.Engine {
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
	articleService := service.NewArticleService(repository.NewArticleRepository(db))
	return router.New(handler.NewArticleHandler(articleService))
}

func createArticle(t *testing.T, engine *gin.Engine, body any) int64 {
	t.Helper()
	response := doRequest(t, engine, http.MethodPost, "/api/v1/articles", body)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", response.Code, response.Body.String())
	}
	var article model.Article
	decodeJSON(t, response, &article)
	return article.ID
}

func doRequest(t *testing.T, engine *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(payload)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, req)
	return recorder
}

func decodeJSON(t *testing.T, recorder *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), target); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, recorder.Body.String())
	}
}

func formatID(id int64) string {
	return strconv.FormatInt(id, 10)
}
