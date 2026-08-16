package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"personal-blog-api/internal/model"
)

var ErrNotFound = errors.New("not found")

type ArticleRepository struct {
	db *sql.DB
}

type ListOptions struct {
	Tag      string
	Keyword  string
	Page     int
	PageSize int
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(ctx context.Context, article *model.Article) error {
	tagsJSON, err := json.Marshal(article.Tags)
	if err != nil {
		return fmt.Errorf("marshal tags: %w", err)
	}

	result, err := r.db.ExecContext(
		ctx,
		`INSERT INTO articles (title, summary, content, tags, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		article.Title,
		article.Summary,
		article.Content,
		string(tagsJSON),
		string(article.Status),
		article.CreatedAt,
		article.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert article: %w", err)
	}

	article.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	return nil
}

func (r *ArticleRepository) GetByID(ctx context.Context, id int64) (*model.Article, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, title, summary, content, tags, status, created_at, updated_at
		 FROM articles WHERE id = ?`,
		id,
	)
	return scanArticle(row)
}

func (r *ArticleRepository) Update(ctx context.Context, article *model.Article) error {
	tagsJSON, err := json.Marshal(article.Tags)
	if err != nil {
		return fmt.Errorf("marshal tags: %w", err)
	}

	result, err := r.db.ExecContext(
		ctx,
		`UPDATE articles
		 SET title = ?, summary = ?, content = ?, tags = ?, updated_at = ?
		 WHERE id = ?`,
		article.Title,
		article.Summary,
		article.Content,
		string(tagsJSON),
		article.UpdatedAt,
		article.ID,
	)
	if err != nil {
		return fmt.Errorf("update article: %w", err)
	}
	if err := requireOne(result); err != nil {
		return err
	}
	return nil
}

func (r *ArticleRepository) UpdateStatus(ctx context.Context, id int64, status model.ArticleStatus, updatedAt time.Time) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE articles SET status = ?, updated_at = ? WHERE id = ?`,
		string(status),
		updatedAt,
		id,
	)
	if err != nil {
		return fmt.Errorf("update article status: %w", err)
	}
	if err := requireOne(result); err != nil {
		return err
	}
	return nil
}

func (r *ArticleRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM articles WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete article: %w", err)
	}
	if err := requireOne(result); err != nil {
		return err
	}
	return nil
}

func (r *ArticleRepository) List(ctx context.Context, opts ListOptions) ([]model.Article, int64, error) {
	where, args := buildWhere(opts)

	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM articles WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count articles: %w", err)
	}

	query := `SELECT id, title, summary, content, tags, status, created_at, updated_at
		FROM articles WHERE ` + where + ` ORDER BY updated_at DESC, id DESC LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), opts.PageSize, (opts.Page-1)*opts.PageSize)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list articles: %w", err)
	}
	defer rows.Close()

	articles := make([]model.Article, 0)
	for rows.Next() {
		article, err := scanArticle(rows)
		if err != nil {
			return nil, 0, err
		}
		articles = append(articles, *article)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate articles: %w", err)
	}

	return articles, total, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanArticle(row rowScanner) (*model.Article, error) {
	var article model.Article
	var tagsJSON string

	err := row.Scan(
		&article.ID,
		&article.Title,
		&article.Summary,
		&article.Content,
		&tagsJSON,
		&article.Status,
		&article.CreatedAt,
		&article.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("scan article: %w", ErrNotFound)
		}
		return nil, fmt.Errorf("scan article: %w", err)
	}

	if err := json.Unmarshal([]byte(tagsJSON), &article.Tags); err != nil {
		return nil, fmt.Errorf("unmarshal tags: %w", err)
	}
	if article.Tags == nil {
		article.Tags = []string{}
	}

	return &article, nil
}

func buildWhere(opts ListOptions) (string, []any) {
	where := "1 = 1"
	args := make([]any, 0, 2)

	if opts.Tag != "" {
		where += ` AND EXISTS (SELECT 1 FROM json_each(articles.tags) WHERE json_each.value = ?)`
		args = append(args, opts.Tag)
	}
	if opts.Keyword != "" {
		where += ` AND title LIKE ? COLLATE NOCASE`
		args = append(args, "%"+opts.Keyword+"%")
	}

	return where, args
}

func requireOne(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("rows affected: %w", ErrNotFound)
	}
	return nil
}
