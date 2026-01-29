package main

import (
	"flag"
	"fmt"
	"os"

	"mgen/config"
	"mgen/generator"
)

func main() {
	var (
		inputFile    = flag.String("input", "service.yaml", "Path to service specification YAML file")
		outputDir    = flag.String("output", "./generated", "Output directory for generated code")
		layout       = flag.String("layout", "flat", "Output layout: 'flat' (single dir) or 'microservices' (observability/ + service-name/)")
		sharedLibs   = flag.Bool("shared-libs", false, "Generate shared libraries (middleware, telemetry, errors, types) in shared-libs/")
		sharedLibsModule = flag.String("shared-libs-module", "", "Go module path for shared libraries (e.g., github.com/yourorg/shared-libs). Required if -shared-libs is true")
		showHelp     = flag.Bool("help", false, "Show help message")
	)

	flag.Parse()

	if *showHelp {
		printHelp()
		os.Exit(0)
	}

	// Parse service specification
	fmt.Printf("Parsing service specification from %s...\n", *inputFile)
	spec, err := config.Parse(*inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing specification: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generating service: %s\n", spec.Service.Name)
	fmt.Printf("Module: %s\n", spec.Service.Module)
	fmt.Printf("Output directory: %s\n", *outputDir)
	fmt.Printf("Layout: %s\n", *layout)
	if *sharedLibs {
		if *sharedLibsModule == "" {
			fmt.Fprintf(os.Stderr, "Error: -shared-libs-module is required when -shared-libs is true\n")
			os.Exit(1)
		}
		fmt.Printf("Shared libraries: enabled (module: %s)\n", *sharedLibsModule)
	}

	// Generate code
	gen := generator.New(spec, *outputDir, *layout, *sharedLibs, *sharedLibsModule)
	if err := gen.Generate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error generating code: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ Service generated successfully!")
	fmt.Println("\nNext steps:")
	if *layout == "microservices" {
		fmt.Printf("1. cd %s/%s\n", *outputDir, spec.Service.Name)
		fmt.Println("2. go mod init <your-module-name>")
		fmt.Println("3. go mod tidy")
		fmt.Println("4. Start observability stack: cd ../observability && docker-compose -f docker-compose.observability.yml up -d")
		fmt.Printf("5. Start service: docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up\n")
	} else {
		fmt.Printf("1. cd %s\n", *outputDir)
		fmt.Println("2. go mod init <your-module-name>")
		fmt.Println("3. go mod tidy")
		fmt.Println("4. Set up environment variables (see generated config)")
		fmt.Println("5. go run cmd/server/main.go")
	}
}

func printHelp() {
	fmt.Println("mgen - Microservice Generator")
	fmt.Println("\nUsage:")
	fmt.Println("  mgen [flags]")
	fmt.Println("\nFlags:")
	flag.PrintDefaults()
	fmt.Println("\nExamples:")
	fmt.Println("  mgen -input service.yaml -output ./my-service")
	fmt.Println("  mgen -input service.yaml -output ./microservices -layout microservices")
	fmt.Println("  mgen -input service.yaml -output ./microservices -layout microservices -shared-libs -shared-libs-module github.com/yourorg/shared-libs")
	fmt.Println("\nDescription:")
	fmt.Println("  Generates a complete Go microservice from a YAML specification.")
	fmt.Println("  The generated service includes:")
	fmt.Println("    - Chi HTTP router")
	fmt.Println("    - MongoDB repository layer")
	fmt.Println("    - JWT and HMAC authentication")
	fmt.Println("    - Rate limiting")
	fmt.Println("    - Structured logging (Zap)")
	fmt.Println("    - Distributed tracing (OpenTelemetry)")
	fmt.Println("    - Prometheus metrics")
	fmt.Println("    - Service-to-service clients")
}
