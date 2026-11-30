package main

// the definitions from Kayra's contracts (terraform-provider-generator,
// go.mod's tool), then the documentation from the schemas
//go:generate go tool terraform-provider-generator -package provider -o internal/provider/zz_generated.go internal/contracts/system-v1.yaml internal/contracts/catalog-v1.yaml internal/contracts/rbac-v1.yaml internal/contracts/events-v1.yaml
//go:generate go run ./internal/cmd/docs
