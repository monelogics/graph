package llm

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"text/template"
	"time"
)

// PromptTemplate represents a template for generating prompts
type PromptTemplate struct {
	name      string
	template  *template.Template
	variables map[string]interface{}
	metadata  map[string]interface{}
}

// PromptBuilder provides a fluent interface for building prompts
type PromptBuilder struct {
	systemPrompt string
	userPrompt   string
	variables    map[string]interface{}
	messages     []Message
	functions    template.FuncMap
}

// NewPromptTemplate creates a new prompt template
func NewPromptTemplate(name, templateStr string) (*PromptTemplate, error) {
	// Create template with custom functions
	tmpl, err := template.New(name).Funcs(getTemplateFunctions()).Parse(templateStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	return &PromptTemplate{
		name:      name,
		template:  tmpl,
		variables: make(map[string]interface{}),
		metadata:  make(map[string]interface{}),
	}, nil
}

// NewPromptBuilder creates a new prompt builder
func NewPromptBuilder() *PromptBuilder {
	return &PromptBuilder{
		variables: make(map[string]interface{}),
		messages:  []Message{},
		functions: getTemplateFunctions(),
	}
}

// SetVariable sets a template variable
func (pt *PromptTemplate) SetVariable(key string, value interface{}) *PromptTemplate {
	pt.variables[key] = value
	return pt
}

// SetVariables sets multiple template variables
func (pt *PromptTemplate) SetVariables(vars map[string]interface{}) *PromptTemplate {
	for k, v := range vars {
		pt.variables[k] = v
	}
	return pt
}

// SetMetadata sets template metadata
func (pt *PromptTemplate) SetMetadata(key string, value interface{}) *PromptTemplate {
	pt.metadata[key] = value
	return pt
}

// Render renders the template with the given variables
func (pt *PromptTemplate) Render(additionalVars ...map[string]interface{}) (string, error) {
	// Merge variables
	allVars := make(map[string]interface{})
	for k, v := range pt.variables {
		allVars[k] = v
	}

	// Add additional variables
	for _, vars := range additionalVars {
		for k, v := range vars {
			allVars[k] = v
		}
	}

	// Add built-in variables
	allVars["now"] = time.Now()
	allVars["timestamp"] = time.Now().Unix()
	allVars["date"] = time.Now().Format("2006-01-02")
	allVars["datetime"] = time.Now().Format("2006-01-02 15:04:05")

	var buf bytes.Buffer
	if err := pt.template.Execute(&buf, allVars); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// Clone creates a copy of the template
func (pt *PromptTemplate) Clone() *PromptTemplate {
	cloned := &PromptTemplate{
		name:      pt.name,
		template:  pt.template,
		variables: make(map[string]interface{}),
		metadata:  make(map[string]interface{}),
	}

	// Copy variables
	for k, v := range pt.variables {
		cloned.variables[k] = v
	}

	// Copy metadata
	for k, v := range pt.metadata {
		cloned.metadata[k] = v
	}

	return cloned
}

// GetName returns the template name
func (pt *PromptTemplate) GetName() string {
	return pt.name
}

// GetVariables returns the template variables
func (pt *PromptTemplate) GetVariables() map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range pt.variables {
		result[k] = v
	}
	return result
}

// GetMetadata returns the template metadata
func (pt *PromptTemplate) GetMetadata() map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range pt.metadata {
		result[k] = v
	}
	return result
}

// PromptBuilder methods

// SystemPrompt sets the system prompt template
func (pb *PromptBuilder) SystemPrompt(template string) *PromptBuilder {
	pb.systemPrompt = template
	return pb
}

// UserPrompt sets the user prompt template
func (pb *PromptBuilder) UserPrompt(template string) *PromptBuilder {
	pb.userPrompt = template
	return pb
}

// AddMessage adds a message to the conversation
func (pb *PromptBuilder) AddMessage(role MessageRole, content string) *PromptBuilder {
	pb.messages = append(pb.messages, Message{
		Role:    role,
		Content: content,
	})
	return pb
}

// AddSystemMessage adds a system message
func (pb *PromptBuilder) AddSystemMessage(content string) *PromptBuilder {
	return pb.AddMessage(RoleSystem, content)
}

// AddUserMessage adds a user message
func (pb *PromptBuilder) AddUserMessage(content string) *PromptBuilder {
	return pb.AddMessage(RoleUser, content)
}

// AddAssistantMessage adds an assistant message
func (pb *PromptBuilder) AddAssistantMessage(content string) *PromptBuilder {
	return pb.AddMessage(RoleAssistant, content)
}

// SetVariable sets a template variable
func (pb *PromptBuilder) SetVariable(key string, value interface{}) *PromptBuilder {
	pb.variables[key] = value
	return pb
}

// SetVariables sets multiple template variables
func (pb *PromptBuilder) SetVariables(vars map[string]interface{}) *PromptBuilder {
	for k, v := range vars {
		pb.variables[k] = v
	}
	return pb
}

// Build builds the final prompt request
func (pb *PromptBuilder) Build() (*GenerateRequest, error) {
	req := &GenerateRequest{
		Messages: []Message{},
	}

	// Prepare template data
	templateData := make(map[string]interface{})
	for k, v := range pb.variables {
		templateData[k] = v
	}

	// Add built-in variables
	templateData["now"] = time.Now()
	templateData["timestamp"] = time.Now().Unix()
	templateData["date"] = time.Now().Format("2006-01-02")
	templateData["datetime"] = time.Now().Format("2006-01-02 15:04:05")

	// Render system prompt if provided
	if pb.systemPrompt != "" {
		rendered, err := pb.renderTemplate(pb.systemPrompt, templateData)
		if err != nil {
			return nil, fmt.Errorf("failed to render system prompt: %w", err)
		}
		req.SystemPrompt = rendered
	}

	// Render and add messages
	for _, msg := range pb.messages {
		rendered, err := pb.renderTemplate(msg.Content, templateData)
		if err != nil {
			return nil, fmt.Errorf("failed to render message: %w", err)
		}

		req.Messages = append(req.Messages, Message{
			Role:    msg.Role,
			Content: rendered,
		})
	}

	// Add user prompt as final message if provided
	if pb.userPrompt != "" {
		rendered, err := pb.renderTemplate(pb.userPrompt, templateData)
		if err != nil {
			return nil, fmt.Errorf("failed to render user prompt: %w", err)
		}

		req.Messages = append(req.Messages, Message{
			Role:    RoleUser,
			Content: rendered,
		})
	}

	return req, nil
}

// renderTemplate renders a template string with the given data
func (pb *PromptBuilder) renderTemplate(templateStr string, data map[string]interface{}) (string, error) {
	tmpl, err := template.New("prompt").Funcs(pb.functions).Parse(templateStr)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// Template function definitions

func getTemplateFunctions() template.FuncMap {
	return template.FuncMap{
		// String functions
		"upper":    strings.ToUpper,
		"lower":    strings.ToLower,
		"title":    strings.Title,
		"trim":     strings.TrimSpace,
		"replace":  strings.ReplaceAll,
		"contains": strings.Contains,
		"hasPrefix": strings.HasPrefix,
		"hasSuffix": strings.HasSuffix,
		"join":     strings.Join,
		"split":    strings.Split,
		
		// Conditional functions
		"if":   templateIf,
		"not":  templateNot,
		"and":  templateAnd,
		"or":   templateOr,
		"eq":   templateEq,
		"ne":   templateNe,
		"lt":   templateLt,
		"le":   templateLe,
		"gt":   templateGt,
		"ge":   templateGe,
		
		// List functions
		"len":   templateLen,
		"first": templateFirst,
		"last":  templateLast,
		"slice": templateSlice,
		
		// Formatting functions
		"printf":   fmt.Sprintf,
		"print":    fmt.Sprint,
		"println":  fmt.Sprintln,
		"quote":    templateQuote,
		"escape":   templateEscape,
		"indent":   templateIndent,
		
		// Time functions
		"formatTime": templateFormatTime,
		"timeAgo":    templateTimeAgo,
		
		// Type functions
		"typeOf":   templateTypeOf,
		"toString": templateToString,
		"toInt":    templateToInt,
		"toBool":   templateToBool,
		
		// Utility functions
		"default": templateDefault,
		"empty":   templateEmpty,
		"coalesce": templateCoalesce,
	}
}

// Template function implementations

func templateIf(condition interface{}, trueVal, falseVal interface{}) interface{} {
	if isTruthy(condition) {
		return trueVal
	}
	return falseVal
}

func templateNot(val interface{}) bool {
	return !isTruthy(val)
}

func templateAnd(vals ...interface{}) bool {
	for _, val := range vals {
		if !isTruthy(val) {
			return false
		}
	}
	return true
}

func templateOr(vals ...interface{}) bool {
	for _, val := range vals {
		if isTruthy(val) {
			return true
		}
	}
	return false
}

func templateEq(a, b interface{}) bool {
	return reflect.DeepEqual(a, b)
}

func templateNe(a, b interface{}) bool {
	return !reflect.DeepEqual(a, b)
}

func templateLt(a, b interface{}) bool {
	return compareValues(a, b) < 0
}

func templateLe(a, b interface{}) bool {
	return compareValues(a, b) <= 0
}

func templateGt(a, b interface{}) bool {
	return compareValues(a, b) > 0
}

func templateGe(a, b interface{}) bool {
	return compareValues(a, b) >= 0
}

func templateLen(val interface{}) int {
	if val == nil {
		return 0
	}
	
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Array, reflect.Slice, reflect.String, reflect.Map, reflect.Chan:
		return v.Len()
	default:
		return 0
	}
}

func templateFirst(val interface{}) interface{} {
	if val == nil {
		return nil
	}
	
	v := reflect.ValueOf(val)
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		if v.Len() > 0 {
			return v.Index(0).Interface()
		}
	}
	return nil
}

func templateLast(val interface{}) interface{} {
	if val == nil {
		return nil
	}
	
	v := reflect.ValueOf(val)
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		if v.Len() > 0 {
			return v.Index(v.Len() - 1).Interface()
		}
	}
	return nil
}

func templateSlice(val interface{}, start, end int) interface{} {
	if val == nil {
		return nil
	}
	
	v := reflect.ValueOf(val)
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		length := v.Len()
		if start < 0 {
			start = 0
		}
		if end > length {
			end = length
		}
		if start >= end {
			return reflect.MakeSlice(v.Type(), 0, 0).Interface()
		}
		return v.Slice(start, end).Interface()
	}
	return nil
}

func templateQuote(val interface{}) string {
	return fmt.Sprintf("%q", val)
}

func templateEscape(val interface{}) string {
	str := fmt.Sprintf("%v", val)
	str = strings.ReplaceAll(str, "\\", "\\\\")
	str = strings.ReplaceAll(str, "\"", "\\\"")
	str = strings.ReplaceAll(str, "\n", "\\n")
	str = strings.ReplaceAll(str, "\r", "\\r")
	str = strings.ReplaceAll(str, "\t", "\\t")
	return str
}

func templateIndent(val interface{}, indent string) string {
	str := fmt.Sprintf("%v", val)
	lines := strings.Split(str, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = indent + line
		}
	}
	return strings.Join(lines, "\n")
}

func templateFormatTime(t interface{}, format string) string {
	if timeVal, ok := t.(time.Time); ok {
		return timeVal.Format(format)
	}
	return ""
}

func templateTimeAgo(t interface{}) string {
	if timeVal, ok := t.(time.Time); ok {
		dur := time.Since(timeVal)
		if dur < time.Minute {
			return "just now"
		} else if dur < time.Hour {
			return fmt.Sprintf("%d minutes ago", int(dur.Minutes()))
		} else if dur < 24*time.Hour {
			return fmt.Sprintf("%d hours ago", int(dur.Hours()))
		} else {
			return fmt.Sprintf("%d days ago", int(dur.Hours()/24))
		}
	}
	return ""
}

func templateTypeOf(val interface{}) string {
	if val == nil {
		return "nil"
	}
	return reflect.TypeOf(val).String()
}

func templateToString(val interface{}) string {
	return fmt.Sprintf("%v", val)
}

func templateToInt(val interface{}) int {
	switch v := val.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float32:
		return int(v)
	case float64:
		return int(v)
	case string:
		if i, err := fmt.Sscanf(v, "%d", new(int)); err == nil && i == 1 {
			var result int
			fmt.Sscanf(v, "%d", &result)
			return result
		}
	}
	return 0
}

func templateToBool(val interface{}) bool {
	return isTruthy(val)
}

func templateDefault(defaultVal, val interface{}) interface{} {
	if val == nil || (reflect.ValueOf(val).Kind() == reflect.String && val.(string) == "") {
		return defaultVal
	}
	return val
}

func templateEmpty(val interface{}) bool {
	if val == nil {
		return true
	}
	
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Array, reflect.Slice, reflect.Map, reflect.Chan:
		return v.Len() == 0
	case reflect.String:
		return v.String() == ""
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	}
	return false
}

func templateCoalesce(vals ...interface{}) interface{} {
	for _, val := range vals {
		if !templateEmpty(val) {
			return val
		}
	}
	return nil
}

// Helper functions

func isTruthy(val interface{}) bool {
	if val == nil {
		return false
	}
	
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Bool:
		return v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() != 0
	case reflect.Float32, reflect.Float64:
		return v.Float() != 0
	case reflect.String:
		return v.String() != ""
	case reflect.Array, reflect.Slice, reflect.Map, reflect.Chan:
		return v.Len() > 0
	case reflect.Ptr, reflect.Interface:
		return !v.IsNil()
	default:
		return true
	}
}

func compareValues(a, b interface{}) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}

	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)

	// Try to compare as numbers
	if va.Kind() >= reflect.Int && va.Kind() <= reflect.Float64 &&
		vb.Kind() >= reflect.Int && vb.Kind() <= reflect.Float64 {
		af := getFloat64(va)
		bf := getFloat64(vb)
		if af < bf {
			return -1
		} else if af > bf {
			return 1
		}
		return 0
	}

	// Compare as strings
	as := fmt.Sprintf("%v", a)
	bs := fmt.Sprintf("%v", b)
	if as < bs {
		return -1
	} else if as > bs {
		return 1
	}
	return 0
}

func getFloat64(v reflect.Value) float64 {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(v.Uint())
	case reflect.Float32, reflect.Float64:
		return v.Float()
	default:
		return 0
	}
}