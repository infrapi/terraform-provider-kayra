package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/infrapi/terraform-provider-generator/runtime"
)

// kayraResource is a generated resource with what the tests read beside
// it: its definition and its client.
type kayraResource struct {
	resource.ResourceWithImportState
	d      runtime.Resource
	client *runtime.Client
}

func newResource(d runtime.Resource, c *runtime.Client) *kayraResource {
	return &kayraResource{ResourceWithImportState: runtime.NewResource("kayra", d, c).(resource.ResourceWithImportState), d: d, client: c}
}

type (
	field      = runtime.Field
	connection = runtime.Connection
)

const (
	kString    = runtime.String
	kBool      = runtime.Bool
	kInt       = runtime.Int
	kStrings   = runtime.Strings
	kStringMap = runtime.StringMap
	kObject    = runtime.Object
	kObjects   = runtime.Objects
)

// newClient is a client of the Kayra at conn.URL, its groups discovered,
// as the provider's Configure builds it.
func newClient(ctx context.Context, conn connection) (*runtime.Client, error) {
	conn.Product = "Kayra"
	c, err := runtime.NewClient(conn)
	if err != nil {
		return nil, err
	}
	return c, discover(ctx, c)
}

// tfType is f's value's type, as Terraform passes it.
func tfType(f field) tftypes.Type {
	switch f.Kind {
	case kBool:
		return tftypes.Bool
	case kInt:
		return tftypes.Number
	case kStrings:
		return tftypes.List{ElementType: tftypes.String}
	case kStringMap:
		return tftypes.Map{ElementType: tftypes.String}
	case kObject:
		return objectType(f.Fields)
	case kObjects:
		return tftypes.List{ElementType: objectType(f.Fields)}
	}
	return tftypes.String
}

func objectType(fields []field) tftypes.Object {
	t := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	for _, f := range fields {
		t.AttributeTypes[f.Attr] = tfType(f)
	}
	return t
}
