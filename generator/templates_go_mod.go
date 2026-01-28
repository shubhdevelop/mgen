package generator

func (g *Generator) generateGoMod() error {
	content := `module ` + g.spec.Service.Module + `

go ` + g.spec.Runtime.GoVersion + `

require (
	github.com/go-chi/chi/v5 v5.0.11
	go.mongodb.org/mongo-driver v1.13.1
	github.com/joho/godotenv v1.5.1
	go.uber.org/zap v1.26.0
`
	
	if g.useSharedLibs && g.sharedLibsModule != "" {
		// Use local replace for development, or actual module path
		content += `	` + g.sharedLibsModule + ` v0.0.0
`
	}
	
	content += `)
`
	
	// Add replace directive for local development (outside require block)
	if g.useSharedLibs && g.sharedLibsModule != "" && g.layout == "microservices" {
		content += `
replace ` + g.sharedLibsModule + ` => ../shared-libs
`
	}
	return g.writeFile("go.mod", content)
}
