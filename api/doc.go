package api

import "embed"

//go:embed openapi.yaml
var SpecFS embed.FS

//go:embed asyncapi.yaml
var AsyncAPIFS embed.FS
