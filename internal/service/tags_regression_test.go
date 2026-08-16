package service

import (
	"context"
	"reflect"
	"testing"
)

func TestTagNormalizationAndCaseInsensitiveFilter(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	input := CreateArticleInput{
		Title:   "Tag Case",
		Summary: "summary",
		Content: "body",
		Tags:    []string{" Go ", "go", "gin"},
	}
	original := append([]string(nil), input.Tags...)

	article, err := svc.Create(ctx, input)
	if err != nil {
		t.Fatalf("create article: %v", err)
	}
	if !reflect.DeepEqual(input.Tags, original) {
		t.Fatalf("input tags were mutated: got %#v want %#v", input.Tags, original)
	}
	if !reflect.DeepEqual(article.Tags, []string{"Go", "gin"}) {
		t.Fatalf("unexpected normalized tags: %#v", article.Tags)
	}

	goResult, err := svc.List(ctx, ListParams{Tag: "GO"})
	if err != nil {
		t.Fatalf("list go tag: %v", err)
	}
	if goResult.Total != 1 {
		t.Fatalf("expected one go article, got %d", goResult.Total)
	}

	ginResult, err := svc.List(ctx, ListParams{Tag: "GIN"})
	if err != nil {
		t.Fatalf("list gin tag: %v", err)
	}
	if ginResult.Total != 1 {
		t.Fatalf("expected one gin article, got %d", ginResult.Total)
	}
}
