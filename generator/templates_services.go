package generator

func (g *Generator) generateServices() error {
	tmpl := `package service

import (
	"context"

	"go.uber.org/zap"

	"{{.Service.Module}}/internal/types"
	"{{.Service.Module}}/internal/repository"
	"{{.Service.Module}}/internal/client"
)

{{range $serviceName, $serviceDef := .Services}}

// {{$serviceName}} handles business logic for {{$serviceName}}
type {{$serviceName}} interface {
{{- range $method := $serviceDef.Methods}}
	{{- $inputType := printf "%T" $method.Input}}
	{{- if eq $inputType "string"}}
	{{$method.Name}}(ctx context.Context, input *types.{{$method.Input}}) (*types.{{$method.Output}}, error)
	{{- else if $method.Input}}
	{{$method.Name}}(ctx context.Context{{if index $method.Input "id"}}, id {{goType (index $method.Input "id")}}{{end}}{{if index $method.Input "data"}}, data *types.{{index $method.Input "data"}}{{end}}) (*types.{{$method.Output}}, error)
	{{- else}}
	{{$method.Name}}(ctx context.Context) (*types.{{$method.Output}}, error)
	{{- end}}
{{- end}}
}

// {{$serviceName | toLower}} implements {{$serviceName}}
type {{$serviceName | toLower}} struct {
	logger *zap.Logger
{{- range $use := $serviceDef.Uses}}
	{{$use | toCamel | toLower}}{{if contains $use "Repository"}} repository.{{$use}}{{else}} *client.{{$use}}{{end}}
{{- end}}
}

// New{{$serviceName}} creates a new {{$serviceName}}
func New{{$serviceName}}(logger *zap.Logger{{range $use := $serviceDef.Uses}}, {{$use | toCamel | toLower}} {{if contains $use "Repository"}}repository.{{$use}}{{else}}*client.{{$use}}{{end}}{{end}}) {{$serviceName}} {
	return &{{$serviceName | toLower}}{
		logger: logger,
{{- range $use := $serviceDef.Uses}}
		{{$use | toCamel | toLower}}: {{$use | toCamel | toLower}},
{{- end}}
	}
}

{{range $method := $serviceDef.Methods}}
{{- $inputType := printf "%T" $method.Input}}
func (s *{{$serviceName | toLower}}) {{$method.Name}}(ctx context.Context{{if eq $inputType "string"}}, input *types.{{$method.Input}}{{else if $method.Input}}{{if index $method.Input "id"}}, id {{goType (index $method.Input "id")}}{{end}}{{if index $method.Input "data"}}, data *types.{{index $method.Input "data"}}{{end}}{{end}}) (*types.{{$method.Output}}, error) {
	s.logger.Info("{{$method.Name}} called")

	// TODO: Implement business logic
	{{if eq $method.Name "CreateUser"}}
	// Create user in repository
	user, err := s.userrepository.Create(ctx, input)
	if err != nil {
		return nil, err
	}

	// Get billing status
	billingStatus, err := s.billingclient.GetBillingStatus(ctx, user.ID)
	if err != nil {
		s.logger.Warn("failed to get billing status", zap.Error(err))
		billingStatus = "unknown"
	}

	return &types.{{$method.Output}}{
		Id:            user.ID,
		Email:         user.Email,
		BillingStatus: billingStatus,
		CreatedAt:     user.CreatedAt,
	}, nil
	{{else if eq $method.Name "GetUser"}}
	// Get user from repository
	user, err := s.userrepository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Get billing status
	billingStatus, err := s.billingclient.GetBillingStatus(ctx, user.ID)
	if err != nil {
		s.logger.Warn("failed to get billing status", zap.Error(err))
		billingStatus = "unknown"
	}

	return &types.{{$method.Output}}{
		Id:            user.ID,
		Email:         user.Email,
		BillingStatus: billingStatus,
		CreatedAt:     user.CreatedAt,
	}, nil
	{{else if eq $method.Name "UpdateUser"}}
	// Update user in repository
	user, err := s.userrepository.Update(ctx, id, data)
	if err != nil {
		return nil, err
	}

	// Get billing status
	billingStatus, err := s.billingclient.GetBillingStatus(ctx, user.ID)
	if err != nil {
		s.logger.Warn("failed to get billing status", zap.Error(err))
		billingStatus = "unknown"
	}

	return &types.{{$method.Output}}{
		Id:            user.ID,
		Email:         user.Email,
		BillingStatus: billingStatus,
		CreatedAt:     user.CreatedAt,
	}, nil
	{{else}}
	return nil, nil // TODO: Implement {{$method.Name}}
	{{end}}
}
{{end}}

{{end}}
`

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/service/service.go", content)
}
