package docs

import "embed"

//go:embed openapi.yaml
var OpenAPISpec []byte

//go:embed swagger
var SwaggerUI embed.FS
