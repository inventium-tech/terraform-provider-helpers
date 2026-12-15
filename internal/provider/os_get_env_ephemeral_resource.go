package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ ephemeral.EphemeralResource = &OsGetEnvEphemeralResource{}

type OsGetEnvEphemeralResource struct{}

type osGetEnvEphemeralModel struct {
	Name     types.String `tfsdk:"name"`
	Fallback types.String `tfsdk:"fallback"`
	Value    types.String `tfsdk:"value"`
}

func NewOsGetEnvEphemeralResource() ephemeral.EphemeralResource {
	return &OsGetEnvEphemeralResource{}
}

func (o *OsGetEnvEphemeralResource) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_os_get_env"
}

func (o *OsGetEnvEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an environment variable from the provider process.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the environment variable.",
			},
			"fallback": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Value used when the variable is absent. Defaults to an empty string.",
			},
			"value": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "Environment value, or the fallback if absent.",
			},
		},
	}
}

func (o *OsGetEnvEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var data osGetEnvEphemeralModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	value, present := os.LookupEnv(data.Name.ValueString())
	if !present {
		value = data.Fallback.ValueString()
	}
	data.Value = types.StringValue(value)
	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
