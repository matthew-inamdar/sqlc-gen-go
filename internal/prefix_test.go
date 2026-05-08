package golang

import (
	"testing"
)

func TestParseQueryPrefix(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantPath  string
		wantQuery string
	}{
		{
			name:      "single prefix",
			input:     "svc1_GetUser",
			wantPath:  "svc1",
			wantQuery: "GetUser",
		},
		{
			name:      "multi-level prefix",
			input:     "api_handler1_CreateAccount",
			wantPath:  "api/handler1",
			wantQuery: "CreateAccount",
		},
		{
			name:      "no prefix",
			input:     "GetUser",
			wantPath:  "",
			wantQuery: "GetUser",
		},
		{
			name:      "three-level prefix",
			input:     "a_b_c_DoSomething",
			wantPath:  "a/b/c",
			wantQuery: "DoSomething",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotPath, gotQuery := ParseQueryPrefix(tc.input)
			if gotPath != tc.wantPath {
				t.Errorf("ParseQueryPrefix(%q) pkgPath = %q, want %q", tc.input, gotPath, tc.wantPath)
			}
			if gotQuery != tc.wantQuery {
				t.Errorf("ParseQueryPrefix(%q) queryName = %q, want %q", tc.input, gotQuery, tc.wantQuery)
			}
		})
	}
}

func TestPackageNameFromPath(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"svc1", "svc1"},
		{"api/handler1", "handler1"},
		{"a/b/c", "c"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := PackageNameFromPath(tc.input)
			if got != tc.want {
				t.Errorf("PackageNameFromPath(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestQualifyModelTypes(t *testing.T) {
	modelTypes := map[string]struct{}{
		"Author": {},
		"Status": {},
	}

	t.Run("qualifies non-emitted return struct", func(t *testing.T) {
		queries := []Query{
			{
				MethodName: "GetAuthor",
				Ret: QueryValue{
					Name:   "i",
					Struct: &Struct{Name: "Author"},
					Emit:   false,
				},
			},
		}
		result := qualifyModelTypes(queries, modelTypes, "models")
		if result[0].Ret.Struct.Name != "models.Author" {
			t.Errorf("expected models.Author, got %s", result[0].Ret.Struct.Name)
		}
	})

	t.Run("qualifies emitted return struct field types", func(t *testing.T) {
		queries := []Query{
			{
				MethodName: "GetInfo",
				Ret: QueryValue{
					Name: "i",
					Struct: &Struct{
						Name: "GetInfoRow",
						Fields: []Field{
							{Name: "Author", Type: "Author"},
							{Name: "Name", Type: "string"},
						},
					},
					Emit: true,
				},
			},
		}
		result := qualifyModelTypes(queries, modelTypes, "models")
		if result[0].Ret.Struct.Fields[0].Type != "models.Author" {
			t.Errorf("expected models.Author, got %s", result[0].Ret.Struct.Fields[0].Type)
		}
		if result[0].Ret.Struct.Fields[1].Type != "string" {
			t.Errorf("expected string, got %s", result[0].Ret.Struct.Fields[1].Type)
		}
	})

	t.Run("qualifies pointer and slice types", func(t *testing.T) {
		queries := []Query{
			{
				MethodName: "GetAuthors",
				Ret: QueryValue{
					Name: "i",
					Typ:  "[]Author",
				},
			},
		}
		result := qualifyModelTypes(queries, modelTypes, "models")
		if result[0].Ret.Typ != "[]models.Author" {
			t.Errorf("expected []models.Author, got %s", result[0].Ret.Typ)
		}
	})

	t.Run("qualifies emitted arg struct field types", func(t *testing.T) {
		queries := []Query{
			{
				MethodName: "UpdateAuthor",
				Arg: QueryValue{
					Name: "arg",
					Struct: &Struct{
						Name: "UpdateAuthorParams",
						Fields: []Field{
							{Name: "Status", Type: "Status"},
							{Name: "ID", Type: "int64"},
						},
					},
					Emit: true,
				},
			},
		}
		result := qualifyModelTypes(queries, modelTypes, "models")
		if result[0].Arg.Struct.Fields[0].Type != "models.Status" {
			t.Errorf("expected models.Status, got %s", result[0].Arg.Struct.Fields[0].Type)
		}
		if result[0].Arg.Struct.Fields[1].Type != "int64" {
			t.Errorf("expected int64, got %s", result[0].Arg.Struct.Fields[1].Type)
		}
	})

	t.Run("does not modify non-model types", func(t *testing.T) {
		queries := []Query{
			{
				MethodName: "GetCount",
				Ret: QueryValue{
					Name: "count",
					Typ:  "int64",
				},
			},
		}
		result := qualifyModelTypes(queries, modelTypes, "models")
		if result[0].Ret.Typ != "int64" {
			t.Errorf("expected int64, got %s", result[0].Ret.Typ)
		}
	})

	t.Run("does not mutate original queries", func(t *testing.T) {
		original := []Query{
			{
				MethodName: "GetAuthor",
				Ret: QueryValue{
					Name:   "i",
					Struct: &Struct{Name: "Author"},
					Emit:   false,
				},
			},
		}
		_ = qualifyModelTypes(original, modelTypes, "models")
		if original[0].Ret.Struct.Name != "Author" {
			t.Errorf("original was mutated: expected Author, got %s", original[0].Ret.Struct.Name)
		}
	})
}
