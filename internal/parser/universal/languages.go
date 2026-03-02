package universal

import (
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/typescript/tsx"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

func initLanguages() map[string]*sitter.Language {
	return map[string]*sitter.Language{
		"go":         golang.GetLanguage(),
		"typescript": typescript.GetLanguage(),
		"tsx":        tsx.GetLanguage(),
		"javascript": typescript.GetLanguage(),
		"jsx":        tsx.GetLanguage(),
	}
}
