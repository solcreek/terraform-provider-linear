package linear

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

func TestDocumentsMatchLinearSchema(t *testing.T) {
	schemaPath := filepath.Join("..", "..", "graphql", "schema.graphql")
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read schema %s: %v", schemaPath, err)
	}

	schema, schemaErr := gqlparser.LoadSchema(&ast.Source{
		Name:  "graphql/schema.graphql",
		Input: string(raw),
	})
	if schemaErr != nil {
		t.Fatalf("load schema: %v", schemaErr)
	}

	for name, doc := range AllDocuments {
		t.Run(name, func(t *testing.T) {
			if _, errs := gqlparser.LoadQuery(schema, doc); len(errs) > 0 {
				t.Fatalf("document %s failed schema validation: %v", name, errs)
			}
		})
	}
}
