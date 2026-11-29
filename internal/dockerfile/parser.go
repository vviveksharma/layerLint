package dockerfile

import (
	"io"
	"os"
	"strings"

	"github.com/moby/buildkit/frontend/dockerfile/parser"
	"github.com/vviveksharma/layerLint/internal/models"
)

func Parse(path string) ([]models.Instruction, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return parseReader(file)
}

// ParseContent parses Dockerfile content held in memory. It never touches the
// filesystem, so callers can lint unsaved input without a temp file.
func ParseContent(content string) ([]models.Instruction, error) {
	return parseReader(strings.NewReader(content))
}

func parseReader(r io.Reader) ([]models.Instruction, error) {
	result, err := parser.Parse(r)
	if err != nil {
		return nil, err
	}

	var instructions []models.Instruction

	for _, node := range result.AST.Children {
		instructions = append(instructions, models.Instruction{
			Command: strings.ToUpper(node.Value),
			Args:    node.Original,
			Line:    node.StartLine,
		})
	}

	return instructions, nil
}
