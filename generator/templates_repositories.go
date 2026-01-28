package generator

func (g *Generator) generateRepositories() error {
	tmpl := `package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"

	"{{.Service.Module}}/internal/types"
	"{{.Service.Module}}/internal/errors"
)

{{range $repoName, $repo := .Repositories}}
{{$modelName := trimSuffix $repoName "Repository"}}

// {{$repoName}} handles {{$modelName}} data persistence
type {{$repoName}} interface {
{{- range $method := $repo.Methods}}
	{{- $inputType := printf "%v" $method.Input}}
	{{- if eq $inputType "uuid"}}
	{{$method.Name}}(ctx context.Context, id string) (*types.{{$method.Output}}, error)
	{{- else if eq $method.Name "Update"}}
	{{$method.Name}}(ctx context.Context, id string, input *types.{{$inputType}}) (*types.{{$method.Output}}, error)
	{{- else if $method.Input}}
	{{$method.Name}}(ctx context.Context, input *types.{{$inputType}}) (*types.{{$method.Output}}, error)
	{{- else}}
	{{$method.Name}}(ctx context.Context) (*types.{{$method.Output}}, error)
	{{- end}}
{{- end}}
}

// mongo{{$repoName}} implements {{$repoName}} using MongoDB
type mongo{{$repoName}} struct {
	collection *mongo.Collection
	logger     *zap.Logger
}

// New{{$repoName}} creates a new MongoDB-backed {{$repoName}}
func New{{$repoName}}(db *mongo.Database, logger *zap.Logger) {{$repoName}} {
	return &mongo{{$repoName}}{
		collection: db.Collection("{{$modelName | toSnake}}s"),
		logger:     logger,
	}
}

{{range $method := $repo.Methods}}
{{$inputType := printf "%v" $method.Input}}
{{if eq $method.Name "Create"}}
func (r *mongo{{$repoName}}) Create(ctx context.Context, input *types.{{$inputType}}) (*types.{{$method.Output}}, error) {
	now := time.Now()
	doc := &types.{{$method.Output}}{
		ID:        primitive.NewObjectID().Hex(),
		CreatedAt: now,
		UpdatedAt: now,
		Email:     input.Email,
	}

	_, err := r.collection.InsertOne(ctx, doc)
	if err != nil {
		r.logger.Error("failed to insert document", zap.Error(err))
		return nil, errors.NewINTERNAL("Failed to create {{$modelName | toLower}}", err)
	}

	return doc, nil
}
{{else if eq $method.Name "GetByID"}}
func (r *mongo{{$repoName}}) GetByID(ctx context.Context, id string) (*types.{{$method.Output}}, error) {
	var doc types.{{$method.Output}}
	
	filter := bson.M{"_id": id}
	err := r.collection.FindOne(ctx, filter).Decode(&doc)
	if err == mongo.ErrNoDocuments {
		return nil, errors.NewNOT_FOUND("{{$modelName}} not found", nil)
	}
	if err != nil {
		r.logger.Error("failed to find document", zap.Error(err))
		return nil, errors.NewINTERNAL("Failed to get {{$modelName | toLower}}", err)
	}

	return &doc, nil
}
{{else if eq $method.Name "Update"}}
func (r *mongo{{$repoName}}) Update(ctx context.Context, id string, input *types.{{$inputType}}) (*types.{{$method.Output}}, error) {
	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if input.Email != "" {
		update["$set"].(bson.M)["email"] = input.Email
	}

	filter := bson.M{"_id": id}
	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		r.logger.Error("failed to update document", zap.Error(err))
		return nil, errors.NewINTERNAL("Failed to update {{$modelName | toLower}}", err)
	}

	if result.MatchedCount == 0 {
		return nil, errors.NewNOT_FOUND("{{$modelName}} not found", nil)
	}

	return r.GetByID(ctx, id)
}
{{else}}
func (r *mongo{{$repoName}}) {{$method.Name}}(ctx context.Context{{if eq $inputType "uuid"}}, id string{{else if $method.Input}}, input *types.{{$inputType}}{{end}}) (*types.{{$method.Output}}, error) {
	// TODO: Implement {{$method.Name}}
	return nil, errors.NewINTERNAL("Not implemented", nil)
}
{{end}}
{{end}}

{{end}}
`

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/repository/repository.go", content)
}
