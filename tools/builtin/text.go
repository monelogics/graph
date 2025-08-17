package builtin

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/monelogics/ml-graph/tools"
)

// TextTransformer provides various text transformation operations
func TextTransformer() *tools.ToolBuilder {
	return tools.NewToolBuilder("text_transform").
		Description("Transforms text using various operations").
		Category("text").
		Tags("text", "transform", "string", "manipulation").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			text, ok := args["text"].(string)
			if !ok {
				return nil, fmt.Errorf("text must be a string")
			}

			operation, ok := args["operation"].(string)
			if !ok {
				return nil, fmt.Errorf("operation must be a string")
			}

			switch operation {
			case "uppercase":
				return strings.ToUpper(text), nil
			case "lowercase":
				return strings.ToLower(text), nil
			case "title":
				return strings.Title(text), nil
			case "reverse":
				runes := []rune(text)
				for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
					runes[i], runes[j] = runes[j], runes[i]
				}
				return string(runes), nil
			case "trim":
				return strings.TrimSpace(text), nil
			case "length":
				return len(text), nil
			case "word_count":
				return len(strings.Fields(text)), nil
			case "char_count":
				return len([]rune(text)), nil
			case "line_count":
				return len(strings.Split(text, "\n")), nil
			case "snake_case":
				return toSnakeCase(text), nil
			case "camel_case":
				return toCamelCase(text), nil
			case "kebab_case":
				return toKebabCase(text), nil
			default:
				return nil, fmt.Errorf("unsupported operation: %s", operation)
			}
		}).
		StringParameter("text", "The text to transform").Required().Add().
		StringParameter("operation", "The transformation operation").
		Enum("uppercase", "lowercase", "title", "reverse", "trim", "length",
			"word_count", "char_count", "line_count", "snake_case", "camel_case", "kebab_case").
		Required().Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("string", "The transformed text or numeric result").
		Example("Uppercase", "Convert text to uppercase", map[string]interface{}{
			"text":      "hello world",
			"operation": "uppercase",
		}, "HELLO WORLD").
		Example("Word Count", "Count words in text", map[string]interface{}{
			"text":      "Hello world, how are you?",
			"operation": "word_count",
		}, 5)
}

// TextSearchReplace provides search and replace functionality
func TextSearchReplace() *tools.ToolBuilder {
	return tools.NewToolBuilder("text_search_replace").
		Description("Searches and replaces text using patterns or literals").
		Category("text").
		Tags("text", "search", "replace", "regex").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			text, ok := args["text"].(string)
			if !ok {
				return nil, fmt.Errorf("text must be a string")
			}

			pattern, ok := args["pattern"].(string)
			if !ok {
				return nil, fmt.Errorf("pattern must be a string")
			}

			replacement, ok := args["replacement"].(string)
			if !ok {
				return nil, fmt.Errorf("replacement must be a string")
			}

			useRegex := false
			if r, ok := args["use_regex"].(bool); ok {
				useRegex = r
			}

			replaceAll := true
			if r, ok := args["replace_all"].(bool); ok {
				replaceAll = r
			}

			var result string

			if useRegex {
				re, err := regexp.Compile(pattern)
				if err != nil {
					return nil, fmt.Errorf("invalid regex pattern: %w", err)
				}

				if replaceAll {
					result = re.ReplaceAllString(text, replacement)
				} else {
					// For non-replace-all with regex, find first match and replace
					loc := re.FindStringIndex(text)
					if loc != nil {
						result = text[:loc[0]] + replacement + text[loc[1]:]
					} else {
						result = text
					}
				}
			} else {
				if replaceAll {
					result = strings.ReplaceAll(text, pattern, replacement)
				} else {
					result = strings.Replace(text, pattern, replacement, 1)
				}
			}

			return map[string]interface{}{
				"result":          result,
				"changed":         result != text,
				"original_length": len(text),
				"new_length":      len(result),
			}, nil
		}).
		StringParameter("text", "The text to search in").Required().Add().
		StringParameter("pattern", "The pattern to search for").Required().Add().
		StringParameter("replacement", "The replacement text").Required().Add().
		BooleanParameter("use_regex", "Use regular expressions").Default(false).Add().
		BooleanParameter("replace_all", "Replace all occurrences").Default(true).Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("object", "Search and replace result").
		Example("Simple Replace", "Replace text literally", map[string]interface{}{
			"text":        "Hello world, hello universe",
			"pattern":     "hello",
			"replacement": "hi",
			"use_regex":   false,
		}, map[string]interface{}{
			"result":  "Hello world, hi universe",
			"changed": true,
		})
}

// TextExtractor extracts information from text
func TextExtractor() *tools.ToolBuilder {
	return tools.NewToolBuilder("text_extractor").
		Description("Extracts specific information from text").
		Category("text").
		Tags("text", "extract", "parsing", "regex").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			text, ok := args["text"].(string)
			if !ok {
				return nil, fmt.Errorf("text must be a string")
			}

			extractType, ok := args["type"].(string)
			if !ok {
				return nil, fmt.Errorf("type must be a string")
			}

			switch extractType {
			case "emails":
				re := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
				return re.FindAllString(text, -1), nil

			case "urls":
				re := regexp.MustCompile(`https?://[^\s<>"{}|\\^` + "`" + `\[\]]+`)
				return re.FindAllString(text, -1), nil

			case "phone_numbers":
				re := regexp.MustCompile(`(\+?1[-.\s]?)?\(?([0-9]{3})\)?[-.\s]?([0-9]{3})[-.\s]?([0-9]{4})`)
				return re.FindAllString(text, -1), nil

			case "numbers":
				re := regexp.MustCompile(`-?\d+\.?\d*`)
				matches := re.FindAllString(text, -1)
				numbers := make([]float64, 0, len(matches))
				for _, match := range matches {
					if num, err := strconv.ParseFloat(match, 64); err == nil {
						numbers = append(numbers, num)
					}
				}
				return numbers, nil

			case "words":
				words := strings.Fields(text)
				return words, nil

			case "lines":
				lines := strings.Split(text, "\n")
				// Remove empty lines
				var nonEmpty []string
				for _, line := range lines {
					if strings.TrimSpace(line) != "" {
						nonEmpty = append(nonEmpty, line)
					}
				}
				return nonEmpty, nil

			case "sentences":
				re := regexp.MustCompile(`[.!?]+`)
				sentences := re.Split(text, -1)
				var nonEmpty []string
				for _, sentence := range sentences {
					if trimmed := strings.TrimSpace(sentence); trimmed != "" {
						nonEmpty = append(nonEmpty, trimmed)
					}
				}
				return nonEmpty, nil

			default:
				return nil, fmt.Errorf("unsupported extraction type: %s", extractType)
			}
		}).
		StringParameter("text", "The text to extract from").Required().Add().
		StringParameter("type", "The type of data to extract").
		Enum("emails", "urls", "phone_numbers", "numbers", "words", "lines", "sentences").
		Required().Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("array", "Array of extracted items").
		Example("Extract Emails", "Extract email addresses from text", map[string]interface{}{
			"text": "Contact us at info@example.com or support@test.org",
			"type": "emails",
		}, []string{"info@example.com", "support@test.org"})
}

// TextValidator validates text against various criteria
func TextValidator() *tools.ToolBuilder {
	return tools.NewToolBuilder("text_validator").
		Description("Validates text against various criteria").
		Category("text").
		Tags("text", "validation", "regex", "format").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			text, ok := args["text"].(string)
			if !ok {
				return nil, fmt.Errorf("text must be a string")
			}

			validationType, ok := args["type"].(string)
			if !ok {
				return nil, fmt.Errorf("type must be a string")
			}

			var isValid bool
			var details map[string]interface{}

			switch validationType {
			case "email":
				re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
				isValid = re.MatchString(text)
				details = map[string]interface{}{
					"format": "email",
					"length": len(text),
				}

			case "url":
				re := regexp.MustCompile(`^https?://[^\s<>"{}|\\^` + "`" + `\[\]]+$`)
				isValid = re.MatchString(text)
				details = map[string]interface{}{
					"format": "url",
					"length": len(text),
				}

			case "phone":
				re := regexp.MustCompile(`^(\+?1[-.\s]?)?\(?([0-9]{3})\)?[-.\s]?([0-9]{3})[-.\s]?([0-9]{4})$`)
				isValid = re.MatchString(text)
				details = map[string]interface{}{
					"format": "phone",
					"length": len(text),
				}

			case "numeric":
				_, err := strconv.ParseFloat(text, 64)
				isValid = err == nil
				details = map[string]interface{}{
					"format": "numeric",
					"length": len(text),
				}

			case "alphanumeric":
				isValid = regexp.MustCompile(`^[a-zA-Z0-9]+$`).MatchString(text)
				details = map[string]interface{}{
					"format": "alphanumeric",
					"length": len(text),
				}

			case "json":
				var js interface{}
				err := json.Unmarshal([]byte(text), &js)
				isValid = err == nil
				details = map[string]interface{}{
					"format": "json",
					"length": len(text),
				}
				if err != nil {
					details["error"] = err.Error()
				}

			default:
				return nil, fmt.Errorf("unsupported validation type: %s", validationType)
			}

			return map[string]interface{}{
				"valid":   isValid,
				"text":    text,
				"type":    validationType,
				"details": details,
			}, nil
		}).
		StringParameter("text", "The text to validate").Required().Add().
		StringParameter("type", "The validation type").
		Enum("email", "url", "phone", "numeric", "alphanumeric", "json").
		Required().Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("object", "Validation result").
		Example("Validate Email", "Check if text is a valid email", map[string]interface{}{
			"text": "user@example.com",
			"type": "email",
		}, map[string]interface{}{
			"valid": true,
			"type":  "email",
		})
}

// TextFormatter formats text with various options
func TextFormatter() *tools.ToolBuilder {
	return tools.NewToolBuilder("text_formatter").
		Description("Formats text with indentation, wrapping, and alignment").
		Category("text").
		Tags("text", "format", "alignment", "wrapping").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			text, ok := args["text"].(string)
			if !ok {
				return nil, fmt.Errorf("text must be a string")
			}

			operation, ok := args["operation"].(string)
			if !ok {
				return nil, fmt.Errorf("operation must be a string")
			}

			switch operation {
			case "indent":
				indentStr := "  "
				if indent, ok := args["indent"].(string); ok {
					indentStr = indent
				}
				lines := strings.Split(text, "\n")
				for i, line := range lines {
					if strings.TrimSpace(line) != "" {
						lines[i] = indentStr + line
					}
				}
				return strings.Join(lines, "\n"), nil

			case "wrap":
				width := 80
				if w, ok := args["width"].(float64); ok {
					width = int(w)
				}
				return wrapText(text, width), nil

			case "center":
				width := 80
				if w, ok := args["width"].(float64); ok {
					width = int(w)
				}
				lines := strings.Split(text, "\n")
				for i, line := range lines {
					if len(line) < width {
						padding := (width - len(line)) / 2
						lines[i] = strings.Repeat(" ", padding) + line
					}
				}
				return strings.Join(lines, "\n"), nil

			case "remove_extra_spaces":
				re := regexp.MustCompile(`\s+`)
				return re.ReplaceAllString(strings.TrimSpace(text), " "), nil

			case "normalize_newlines":
				text = strings.ReplaceAll(text, "\r\n", "\n")
				text = strings.ReplaceAll(text, "\r", "\n")
				return text, nil

			default:
				return nil, fmt.Errorf("unsupported operation: %s", operation)
			}
		}).
		StringParameter("text", "The text to format").Required().Add().
		StringParameter("operation", "The formatting operation").
		Enum("indent", "wrap", "center", "remove_extra_spaces", "normalize_newlines").
		Required().Add().
		StringParameter("indent", "Indentation string (for indent operation)").Default("  ").Add().
		NumberParameter("width", "Width for wrapping or centering").Default(80).Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("string", "The formatted text").
		Example("Indent Text", "Add indentation to text", map[string]interface{}{
			"text":      "line 1\nline 2",
			"operation": "indent",
			"indent":    "    ",
		}, "    line 1\n    line 2")
}

// Helper functions

func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			result = append(result, '_')
		}
		result = append(result, unicode.ToLower(r))
	}
	return string(result)
}

func toCamelCase(s string) string {
	words := strings.Fields(strings.ReplaceAll(s, "_", " "))
	if len(words) == 0 {
		return s
	}

	result := strings.ToLower(words[0])
	for _, word := range words[1:] {
		if len(word) > 0 {
			result += strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
		}
	}
	return result
}

func toKebabCase(s string) string {
	var result []rune
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			result = append(result, '-')
		}
		result = append(result, unicode.ToLower(r))
	}
	return string(result)
}

func wrapText(text string, width int) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return text
	}

	var lines []string
	var currentLine string

	for _, word := range words {
		if len(currentLine)+len(word)+1 <= width {
			if currentLine == "" {
				currentLine = word
			} else {
				currentLine += " " + word
			}
		} else {
			if currentLine != "" {
				lines = append(lines, currentLine)
			}
			currentLine = word
		}
	}

	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return strings.Join(lines, "\n")
}

// RegisterTextTools registers all text processing tools
func RegisterTextTools() error {
	tools := []*tools.ToolBuilder{
		TextTransformer(),
		TextSearchReplace(),
		TextExtractor(),
		TextValidator(),
		TextFormatter(),
	}

	for _, tool := range tools {
		if err := tool.Register(); err != nil {
			return fmt.Errorf("failed to register text tool: %w", err)
		}
	}

	return nil
}
