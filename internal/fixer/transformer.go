package fixer

import (
	"fmt"
	"strings"
)

type Transformer struct{}

func NewTransformer() *Transformer {
	return &Transformer{}
}

func (t *Transformer) ApplyFix(code string, fix Fix) (string, error) {
	if fix.OldCode == "" || fix.NewCode == "" {
		return code, fmt.Errorf("empty old or new code")
	}

	if !strings.Contains(code, fix.OldCode) {
		return code, fmt.Errorf("old code not found in file")
	}

	newCode := strings.Replace(code, fix.OldCode, fix.NewCode, 1)

	return newCode, nil
}

func (t *Transformer) ApplyMultipleFixes(code string, fixes []Fix) (string, error) {
	result := code

	for _, fix := range fixes {
		var err error
		result, err = t.ApplyFix(result, fix)
		if err != nil {
			return "", fmt.Errorf("failed to apply fix at line %d: %w", fix.LineStart, err)
		}
	}

	return result, nil
}

func (t *Transformer) GenerateDiff(oldCode, newCode string) string {
	oldLines := strings.Split(oldCode, "\n")
	newLines := strings.Split(newCode, "\n")

	var diff strings.Builder
	diff.WriteString("--- old\n")
	diff.WriteString("+++ new\n")

	maxLines := len(oldLines)
	if len(newLines) > maxLines {
		maxLines = len(newLines)
	}

	for i := 0; i < maxLines; i++ {
		if i < len(oldLines) && i < len(newLines) {
			if oldLines[i] != newLines[i] {
				diff.WriteString(fmt.Sprintf("-%s\n", oldLines[i]))
				diff.WriteString(fmt.Sprintf("+%s\n", newLines[i]))
			} else {
				diff.WriteString(fmt.Sprintf(" %s\n", oldLines[i]))
			}
		} else if i < len(oldLines) {
			diff.WriteString(fmt.Sprintf("-%s\n", oldLines[i]))
		} else if i < len(newLines) {
			diff.WriteString(fmt.Sprintf("+%s\n", newLines[i]))
		}
	}

	return diff.String()
}