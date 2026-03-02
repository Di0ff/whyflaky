package universal

import (
	"context"
	"fmt"

	sitter "github.com/smacker/go-tree-sitter"
)

type Parser struct {
	parser    *sitter.Parser
	languages map[string]*sitter.Language
}

func NewParser() *Parser {
	return &Parser{
		parser:    sitter.NewParser(),
		languages: initLanguages(),
	}
}

func (p *Parser) Parse(language string, code []byte) (*sitter.Node, error) {
	lang, ok := p.languages[language]
	if !ok {
		return nil, fmt.Errorf("unsupported language: %s", language)
	}

	p.parser.SetLanguage(lang)
	tree, err := p.parser.ParseCtx(context.TODO(), nil, code)
	if err != nil {
		return nil, fmt.Errorf("failed to parse code: %w", err)
	}

	if tree == nil {
		return nil, fmt.Errorf("parsing returned nil tree")
	}

	return tree.RootNode(), nil
}

func (p *Parser) Query(language string, node *sitter.Node, queryStr string) ([]*sitter.QueryMatch, error) {
	lang, ok := p.languages[language]
	if !ok {
		return nil, fmt.Errorf("unsupported language: %s", language)
	}

	query, err := sitter.NewQuery([]byte(queryStr), lang)
	if err != nil {
		return nil, fmt.Errorf("failed to create query: %w", err)
	}
	defer query.Close()

	qc := sitter.NewQueryCursor()
	defer qc.Close()

	qc.Exec(query, node)

	var matches []*sitter.QueryMatch
	for {
		match, ok := qc.NextMatch()
		if !ok {
			break
		}
		matches = append(matches, match)
	}

	return matches, nil
}

func (p *Parser) GetLanguage(language string) (*sitter.Language, bool) {
	lang, ok := p.languages[language]
	return lang, ok
}
