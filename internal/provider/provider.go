// Package provider is the Kayra provider for OpenTofu and Terraform: a
// resource per object of Kayra's (namespaces, API registrations,
// subscriptions, the RBAC, service accounts, personal access tokens), its
// attributes generated from Kayra's contracts, internal/contracts, one per
// property (zz_generated.go, terraform-provider-generator), run by the
// generator's runtime.
package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"

	"github.com/infrapi/terraform-provider-generator/runtime"
)

// New is the provider at version.
func New(version string) func() provider.Provider {
	return runtime.New(runtime.Provider{
		Name: "kayra", Product: "Kayra", Env: "KAYRA", Version: version,
		Description: "Manage Kayra: namespaces, API registrations and subscriptions, the RBAC, service accounts and personal access tokens.",
		URLExample:  "https://kayra.example.com",
		URLNote:     "Its groups are discovered at `/.well-known/kayra.json`.",
		Discover:    discover,
		Resources:   resourceDefs,
		DataSources: dataSourceDefs,
		Extra:       []func() datasource.DataSource{func() datasource.DataSource { return &specDataSource{} }},
	})
}

// discover sets c's roots from Kayra's /.well-known/kayra.json: its
// domain moves its groups (system.<domain>).
func discover(ctx context.Context, c *runtime.Client) error {
	var doc struct {
		APIs map[string]string `json:"apis"`
	}
	if err := c.Do(ctx, http.MethodGet, "/.well-known/kayra.json", nil, &doc); err != nil {
		return fmt.Errorf("discovering Kayra at %s: %w", c.URL(), err)
	}
	for _, g := range []string{"system", "catalog", "authorization"} {
		if doc.APIs[g] == "" {
			return fmt.Errorf("%s/.well-known/kayra.json names no %s API: is it Kayra?", c.URL(), g)
		}
	}
	c.Roots = doc.APIs
	return nil
}
