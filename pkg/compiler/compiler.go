package compiler

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/phillip-england/lean/pkg/tokenizer"
)

var argsRegex = regexp.MustCompile(`(?:(\w+)=["'](.*?)["'])|(?:"(.*?)"|'(.*?)'|(\S+))`)

func parseArgs(raw string) (string, map[string]string) {
	mainArg := ""
	props := make(map[string]string)
	matches := argsRegex.FindAllStringSubmatch(raw, -1)
	for _, match := range matches {
		if match[1] != "" {
			props[match[1]] = match[2]
		} else {
			val := match[3] // double quoted
			if val == "" {
				val = match[4] // single quoted
			}
			if val == "" {
				val = match[5] // unquoted
			}
			if mainArg == "" && val != "" {
				mainArg = val
			}
		}
	}
	return mainArg, props
}

func Compile(tokens []tokenizer.Token, projectPath string) (string, error) {
	return compileRecursive(tokens, projectPath, nil, nil)
}

func compileRecursive(tokens []tokenizer.Token, projectPath string, blocks map[string]string, props map[string]string) (string, error) {
	var builder strings.Builder
	i := 0
	for i < len(tokens) {
		token := tokens[i]
		switch token.Type {
		case tokenizer.RAWHTML:
			builder.WriteString(token.Content)
			i++
		case tokenizer.INCLUDE:
			pathStr, newProps := parseArgs(token.Content)
			mergedProps := make(map[string]string)
			for k, v := range props {
				mergedProps[k] = v
			}
			for k, v := range newProps {
				mergedProps[k] = v
			}
			path := filepath.Join(projectPath, pathStr)
			cleanPath, err := filepath.Abs(path)
			if err != nil {
				return "", err
			}
			content, err := os.ReadFile(cleanPath)
			if err != nil {
				return "", fmt.Errorf("failed to read include %s: %w", pathStr, err)
			}
			subTokens := tokenizer.Tokenize(string(content))
			subOutput, err := compileRecursive(subTokens, projectPath, blocks, mergedProps)
			if err != nil {
				return "", err
			}
			builder.WriteString(subOutput)
			i++
		case tokenizer.LAYOUT:
			pathStr, newProps := parseArgs(token.Content)
			layoutPath := filepath.Join(projectPath, pathStr)
			mergedProps := make(map[string]string)
			for k, v := range props {
				mergedProps[k] = v
			}
			for k, v := range newProps {
				mergedProps[k] = v
			}
			layoutContentTokens, nextIndex := extractTokensUntil(tokens, i+1, tokenizer.LAYOUT, tokenizer.ENDLAYOUT)
			i = nextIndex
			newBlocks := make(map[string]string)
			j := 0
			for j < len(layoutContentTokens) {
				t := layoutContentTokens[j]
				if t.Type == tokenizer.BLOCK {
					blockName, _ := parseArgs(t.Content)
					blockTokens, nextJ := extractTokensUntil(layoutContentTokens, j+1, tokenizer.BLOCK, tokenizer.ENDBLOCK)
					j = nextJ
					compiledBlock, err := compileRecursive(blockTokens, projectPath, nil, mergedProps)
					if err != nil {
						return "", err
					}
					newBlocks[blockName] = compiledBlock
				} else {
					j++
				}
			}
			cleanPath, err := filepath.Abs(layoutPath)
			if err != nil {
				return "", err
			}
			lContent, err := os.ReadFile(cleanPath)
			if err != nil {
				return "", fmt.Errorf("failed to read layout %s: %w", pathStr, err)
			}
			layoutTokens := tokenizer.Tokenize(string(lContent))
			layoutOutput, err := compileRecursive(layoutTokens, projectPath, newBlocks, mergedProps)
			if err != nil {
				return "", err
			}
			builder.WriteString(layoutOutput)
		case tokenizer.SLOT:
			slotName, _ := parseArgs(token.Content)
			if blocks != nil {
				if val, ok := blocks[slotName]; ok {
					builder.WriteString(val)
				}
			}
			i++
		case tokenizer.PROP:
			propKey, _ := parseArgs(token.Content)
			if props != nil {
				if val, ok := props[propKey]; ok {
					builder.WriteString(val)
				}
			}
			i++
		case tokenizer.BLOCK, tokenizer.ENDBLOCK, tokenizer.ENDLAYOUT:
			i++
		default:
			i++
		}
	}
	return builder.String(), nil
}

func extractTokensUntil(tokens []tokenizer.Token, startIndex int, openType, closeType tokenizer.TokenType) ([]tokenizer.Token, int) {
	depth := 1
	var captured []tokenizer.Token
	i := startIndex
	for i < len(tokens) {
		t := tokens[i]
		if t.Type == openType {
			depth++
		} else if t.Type == closeType {
			depth--
			if depth == 0 {
				return captured, i + 1
			}
		}
		captured = append(captured, t)
		i++
	}
	return captured, i
}

func Build(projectPath string) error {
	templatesPath := filepath.Join(projectPath, "templates")
	distPath := filepath.Join(projectPath, "dist")

	// 1. Clean dist
	if err := os.RemoveAll(distPath); err != nil {
		return fmt.Errorf("failed to clean dist directory: %w", err)
	}
	if err := os.MkdirAll(distPath, 0755); err != nil {
		return fmt.Errorf("failed to create dist directory: %w", err)
	}

	// 2. Compile Templates
	compiledFiles := make(map[string]string)
	err := filepath.Walk(templatesPath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".html" {
			relativePath, err := filepath.Rel(templatesPath, path)
			if err != nil {
				return err
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			tokens := tokenizer.Tokenize(string(content))
			compiledContent, err := Compile(tokens, projectPath)
			if err != nil {
				return fmt.Errorf("error compiling %s: %w", path, err)
			}
			destPath := filepath.Join(distPath, relativePath)
			compiledFiles[destPath] = compiledContent
		}
		return nil
	})
	if err != nil {
		return err
	}

	for destPath, content := range compiledFiles {
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory for %s: %w", destPath, err)
		}
		if err := os.WriteFile(destPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %w", destPath, err)
		}
	}

	return nil
}
