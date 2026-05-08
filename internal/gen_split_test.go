package golang

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/sqlc-dev/plugin-sdk-go/plugin"
)

func TestGenerateSplitPackages(t *testing.T) {
	opts := map[string]any{
		"package":             "querytest",
		"sql_package":         "pgx/v5",
		"out":                 "github.com/example/db/querytest",
		"emit_split_packages": true,
	}
	optBytes, _ := json.Marshal(opts)

	req := &plugin.GenerateRequest{
		PluginOptions: optBytes,
		SqlcVersion:   "v1.23.0",
		Settings:      &plugin.Settings{Engine: "postgresql"},
		Catalog: &plugin.Catalog{
			DefaultSchema: "public",
			Schemas: []*plugin.Schema{
				{
					Name: "public",
					Tables: []*plugin.Table{
						{
							Rel: &plugin.Identifier{Schema: "public", Name: "authors"},
							Columns: []*plugin.Column{
								{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true},
								{Name: "name", Type: &plugin.Identifier{Name: "text"}, NotNull: true},
							},
						},
					},
				},
			},
		},
		Queries: []*plugin.Query{
			{
				Name:     "svc1_GetAuthor",
				Cmd:      ":one",
				Text:     "SELECT id, name FROM authors WHERE id = $1",
				Filename: "query.sql",
				Columns: []*plugin.Column{
					{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true, Table: &plugin.Identifier{Schema: "public", Name: "authors"}},
					{Name: "name", Type: &plugin.Identifier{Name: "text"}, NotNull: true, Table: &plugin.Identifier{Schema: "public", Name: "authors"}},
				},
				Params: []*plugin.Parameter{
					{Number: 1, Column: &plugin.Column{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true}},
				},
			},
			{
				Name:     "svc1_ListAuthors",
				Cmd:      ":many",
				Text:     "SELECT id, name FROM authors ORDER BY name",
				Filename: "query.sql",
				Columns: []*plugin.Column{
					{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true, Table: &plugin.Identifier{Schema: "public", Name: "authors"}},
					{Name: "name", Type: &plugin.Identifier{Name: "text"}, NotNull: true, Table: &plugin.Identifier{Schema: "public", Name: "authors"}},
				},
			},
			{
				Name:     "svc2_DeleteAuthor",
				Cmd:      ":exec",
				Text:     "DELETE FROM authors WHERE id = $1",
				Filename: "query.sql",
				Params: []*plugin.Parameter{
					{Number: 1, Column: &plugin.Column{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true}},
				},
			},
		},
	}

	resp, err := Generate(context.Background(), req)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	fileNames := make([]string, len(resp.Files))
	fileContents := map[string]string{}
	for i, f := range resp.Files {
		fileNames[i] = f.Name
		fileContents[f.Name] = string(f.Contents)
	}
	sort.Strings(fileNames)

	// Verify expected files exist
	expectedFiles := []string{
		"models.go",
		"svc1/db.go",
		"svc1/query.sql.go",
		"svc2/db.go",
		"svc2/query.sql.go",
	}
	sort.Strings(expectedFiles)

	if len(fileNames) != len(expectedFiles) {
		t.Fatalf("expected %d files, got %d: %v", len(expectedFiles), len(fileNames), fileNames)
	}
	for i, expected := range expectedFiles {
		if fileNames[i] != expected {
			t.Errorf("file[%d] = %q, want %q", i, fileNames[i], expected)
		}
	}

	// Verify models.go is in root package
	if !strings.Contains(fileContents["models.go"], "package querytest") {
		t.Error("models.go should have package querytest")
	}

	// Verify sub-package names
	if !strings.Contains(fileContents["svc1/db.go"], "package svc1") {
		t.Error("svc1/db.go should have package svc1")
	}
	if !strings.Contains(fileContents["svc2/db.go"], "package svc2") {
		t.Error("svc2/db.go should have package svc2")
	}

	// Verify query names have prefix stripped
	svc1Query := fileContents["svc1/query.sql.go"]
	if !strings.Contains(svc1Query, "package svc1") {
		t.Error("svc1/query.sql.go should have package svc1")
	}
	if !strings.Contains(svc1Query, "func (q *Queries) GetAuthor(") {
		t.Error("svc1/query.sql.go should contain GetAuthor method (prefix stripped)")
	}
	if !strings.Contains(svc1Query, "func (q *Queries) ListAuthors(") {
		t.Error("svc1/query.sql.go should contain ListAuthors method (prefix stripped)")
	}
	if strings.Contains(svc1Query, "svc1_GetAuthor") {
		t.Error("svc1/query.sql.go should not contain prefixed method name svc1_GetAuthor")
	}

	svc2Query := fileContents["svc2/query.sql.go"]
	if !strings.Contains(svc2Query, "func (q *Queries) DeleteAuthor(") {
		t.Error("svc2/query.sql.go should contain DeleteAuthor method (prefix stripped)")
	}

	// Verify model types are referenced with parent package qualification
	// The svc1 queries return Author struct which is a model type
	if !strings.Contains(svc1Query, "querytest.Author") {
		t.Error("svc1/query.sql.go should reference querytest.Author (qualified model type)")
	}

	// Verify parent package import
	if !strings.Contains(svc1Query, `"github.com/example/db/querytest"`) {
		t.Error("svc1/query.sql.go should import parent models package")
	}
}

func TestGenerateSplitPackages_RequiresPrefix(t *testing.T) {
	opts := map[string]any{
		"package":             "querytest",
		"sql_package":         "pgx/v5",
		"out":                 "github.com/example/db/querytest",
		"emit_split_packages": true,
	}
	optBytes, _ := json.Marshal(opts)

	req := &plugin.GenerateRequest{
		PluginOptions: optBytes,
		SqlcVersion:   "v1.23.0",
		Settings:      &plugin.Settings{Engine: "postgresql"},
		Catalog: &plugin.Catalog{
			DefaultSchema: "public",
			Schemas: []*plugin.Schema{
				{
					Name: "public",
					Tables: []*plugin.Table{
						{
							Rel: &plugin.Identifier{Schema: "public", Name: "authors"},
							Columns: []*plugin.Column{
								{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true},
							},
						},
					},
				},
			},
		},
		Queries: []*plugin.Query{
			{
				Name:     "GetAuthor",
				Cmd:      ":exec",
				Text:     "DELETE FROM authors WHERE id = $1",
				Filename: "query.sql",
				Params: []*plugin.Parameter{
					{Number: 1, Column: &plugin.Column{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true}},
				},
			},
		},
	}

	_, err := Generate(context.Background(), req)
	if err == nil {
		t.Fatal("expected error when query has no prefix with emit_split_packages enabled")
	}
	if !strings.Contains(err.Error(), "must have a package prefix") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGenerateSplitPackages_MultiLevelPrefix(t *testing.T) {
	opts := map[string]any{
		"package":             "querytest",
		"sql_package":         "pgx/v5",
		"out":                 "github.com/example/db/querytest",
		"emit_split_packages": true,
	}
	optBytes, _ := json.Marshal(opts)

	req := &plugin.GenerateRequest{
		PluginOptions: optBytes,
		SqlcVersion:   "v1.23.0",
		Settings:      &plugin.Settings{Engine: "postgresql"},
		Catalog: &plugin.Catalog{
			DefaultSchema: "public",
			Schemas: []*plugin.Schema{
				{
					Name: "public",
					Tables: []*plugin.Table{
						{
							Rel: &plugin.Identifier{Schema: "public", Name: "authors"},
							Columns: []*plugin.Column{
								{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true},
							},
						},
					},
				},
			},
		},
		Queries: []*plugin.Query{
			{
				Name:     "api_handler1_DeleteAuthor",
				Cmd:      ":exec",
				Text:     "DELETE FROM authors WHERE id = $1",
				Filename: "query.sql",
				Params: []*plugin.Parameter{
					{Number: 1, Column: &plugin.Column{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true}},
				},
			},
		},
	}

	resp, err := Generate(context.Background(), req)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	fileNames := make([]string, len(resp.Files))
	fileContents := map[string]string{}
	for i, f := range resp.Files {
		fileNames[i] = f.Name
		fileContents[f.Name] = string(f.Contents)
	}
	sort.Strings(fileNames)

	// Should create nested directories: api/handler1/
	expectedFiles := []string{
		"api/handler1/db.go",
		"api/handler1/query.sql.go",
		"models.go",
	}
	sort.Strings(expectedFiles)

	if len(fileNames) != len(expectedFiles) {
		t.Fatalf("expected %d files, got %d: %v", len(expectedFiles), len(fileNames), fileNames)
	}
	for i, expected := range expectedFiles {
		if fileNames[i] != expected {
			t.Errorf("file[%d] = %q, want %q", i, fileNames[i], expected)
		}
	}

	// Package name should be the last path segment
	queryFile := fileContents["api/handler1/query.sql.go"]
	if !strings.Contains(queryFile, "package handler1") {
		t.Error("api/handler1/query.sql.go should have package handler1")
	}
	if !strings.Contains(queryFile, "func (q *Queries) DeleteAuthor(") {
		t.Error("should contain DeleteAuthor method (prefix stripped)")
	}
}

func TestGenerateFlat_Unchanged(t *testing.T) {
	// Verify that without emit_split_packages, behavior is unchanged
	opts := map[string]any{
		"package":     "querytest",
		"sql_package": "pgx/v5",
	}
	optBytes, _ := json.Marshal(opts)

	req := &plugin.GenerateRequest{
		PluginOptions: optBytes,
		SqlcVersion:   "v1.23.0",
		Settings:      &plugin.Settings{Engine: "postgresql"},
		Catalog: &plugin.Catalog{
			DefaultSchema: "public",
			Schemas: []*plugin.Schema{
				{
					Name: "public",
					Tables: []*plugin.Table{
						{
							Rel: &plugin.Identifier{Schema: "public", Name: "authors"},
							Columns: []*plugin.Column{
								{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true},
								{Name: "name", Type: &plugin.Identifier{Name: "text"}, NotNull: true},
							},
						},
					},
				},
			},
		},
		Queries: []*plugin.Query{
			{
				Name:     "GetAuthor",
				Cmd:      ":one",
				Text:     "SELECT id, name FROM authors WHERE id = $1",
				Filename: "query.sql",
				Columns: []*plugin.Column{
					{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true, Table: &plugin.Identifier{Schema: "public", Name: "authors"}},
					{Name: "name", Type: &plugin.Identifier{Name: "text"}, NotNull: true, Table: &plugin.Identifier{Schema: "public", Name: "authors"}},
				},
				Params: []*plugin.Parameter{
					{Number: 1, Column: &plugin.Column{Name: "id", Type: &plugin.Identifier{Name: "bigint"}, NotNull: true}},
				},
			},
		},
	}

	resp, err := Generate(context.Background(), req)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	fileNames := make([]string, len(resp.Files))
	for i, f := range resp.Files {
		fileNames[i] = f.Name
	}
	sort.Strings(fileNames)

	// Flat mode should generate files in root
	expectedFiles := []string{
		"db.go",
		"models.go",
		"query.sql.go",
	}
	sort.Strings(expectedFiles)

	if len(fileNames) != len(expectedFiles) {
		t.Fatalf("expected %d files, got %d: %v", len(expectedFiles), len(fileNames), fileNames)
	}
	for i, expected := range expectedFiles {
		if fileNames[i] != expected {
			t.Errorf("file[%d] = %q, want %q", i, fileNames[i], expected)
		}
	}
}
