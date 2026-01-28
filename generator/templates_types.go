package generator


func (g *Generator) generateTypes() error {
	tmpl := `package types

import (
	"time"
)

{{range $name, $def := .Types}}
// {{$name}} represents the {{$name}} type
type {{$name}} struct {
{{- range $field, $type := $def.Fields}}
	{{$field | toCamel | toTitle}} {{goType $type}} ` + "`json:\"{{$field}}\" {{validationTag $type}}`" + `
{{- end}}
}
{{end}}

// Domain models for MongoDB
{{range $repoName, $repo := .Repositories}}
{{$modelName := trimSuffix $repoName "Repository"}}
type {{$modelName}} struct {
	ID        string    ` + "`bson:\"_id,omitempty\" json:\"id\"`" + `
	CreatedAt time.Time ` + "`bson:\"created_at\" json:\"created_at\"`" + `
	UpdatedAt time.Time ` + "`bson:\"updated_at\" json:\"updated_at\"`" + `
	{{range $method := $repo.Methods}}
	{{- if eq $method.Name "Create"}}
	{{- $inputType := index $.Types (printf "%v" $method.Input)}}
	{{- range $field, $type := $inputType.Fields}}
	{{$field | toTitle}} {{goType $type}} ` + "`bson:\"{{$field}}\" json:\"{{$field}}\"`" + `
	{{- end}}
	{{- end}}
	{{- end}}
}
{{end}}
`

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/types/types.go", content)
}

func (g *Generator) generateErrors() error {
	// If using shared libs, create a thin wrapper that imports from shared-libs
	if g.useSharedLibs {
		return g.generateErrorsWrapper()
	}
	
	tmpl := `package errors

import (
	"fmt"
)

// AppError represents an application error
type AppError struct {
	Code      string
	Message   string
	Status    int
	Retryable bool
	Err       error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// Error constructors
{{range $name, $def := .Errors}}
func New{{$name | toTitle}}(message string, err error) *AppError {
	return &AppError{
		Code:      "{{$name}}",
		Message:   message,
		Status:    {{$def.Status}},
		Retryable: {{$def.Retryable}},
		Err:       err,
	}
}
{{end}}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Retryable
	}
	return false
}
`

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/errors/errors.go", content)
}

func (g *Generator) generateErrorsWrapper() error {
	// Create a wrapper that re-exports from shared-libs
	content := `package errors

// Re-export from shared library
import shared "` + g.sharedLibsModule + `/errors"

// Re-export all types and functions
type AppError = shared.AppError

var (
	IsRetryable = shared.IsRetryable
)

// Re-export error constructors
{{range $name, $def := .Errors}}
var New{{$name | toTitle}} = shared.New{{$name | toTitle}}
{{end}}
`
	contentTmpl, err := g.executeTemplate(content, g.spec)
	if err != nil {
		return err
	}
	return g.writeFile("internal/errors/errors.go", contentTmpl)
}
