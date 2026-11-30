// Command docs writes the registry's documentation, docs/, from the
// provider's schemas and examples/, in tfplugindocs' layout: docs/index.md,
// docs/resources/<name>.md and docs/data-sources/<name>.md
// (terraform-provider-generator's runtime/docs).
//
//	go run ./internal/cmd/docs
package main

import (
	"fmt"
	"os"

	"github.com/infrapi/terraform-provider-generator/runtime/docs"

	"github.com/infrapi/terraform-provider-kayra/internal/provider"
)

// intro is the index's text after the provider's description.
const intro = "Kayra is InfraPI's identity, namespaces, RBAC and API catalog: " +
	"<https://infrapi.github.io/products/kayra/>. Every attribute of a resource is a property of Kayra's object, " +
	"as its contract (OpenAPI) describes it, so a plan shows a change per property.\n\n" +
	"The provider calls Kayra with a token of Kayra's: a personal access token " +
	"(`infrapi-cli create tokens`), or a service account's, a CI job's say. Its rights are its user's, " +
	"decided by Kayra's RBAC."

func main() {
	if err := run("docs", "examples"); err != nil {
		fmt.Fprintln(os.Stderr, "docs:", err)
		os.Exit(1)
	}
}

func run(out, examples string) error {
	return docs.Write(provider.New("docs"), docs.Options{Out: out, Examples: examples, Product: "Kayra", Intro: intro})
}
