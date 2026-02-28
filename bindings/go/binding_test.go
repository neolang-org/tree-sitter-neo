package tree_sitter_cinnabar_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_cinnabar "codeberg.org/cinnabar-lang/cinnabar/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_cinnabar.Language())
	if language == nil {
		t.Errorf("Error loading Cinnabar grammar")
	}
}
