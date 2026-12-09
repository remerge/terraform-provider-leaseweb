package networkequipment

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/leaseweb/leaseweb-go-sdk/networkequipment/v2"
	"github.com/leaseweb/terraform-provider-leaseweb/internal/utils"
)

var (
	_ resource.Resource                = &networkEquipmentResource{}
	_ resource.ResourceWithConfigure   = &networkEquipmentResource{}
	_ resource.ResourceWithImportState = &networkEquipmentResource{}
)

type networkEquipmentResource struct {
	utils.ResourceAPI
}

type networkEquipmentResourceModel struct {
	details
	ReverseLookup types.String `tfsdk:"reverse_lookup"`
}

func NewNetworkEquipmentResource() resource.Resource {
	return &networkEquipmentResource{
		ResourceAPI: utils.ResourceAPI{
			Name: "network_equipment",
		},
	}
}

func (n *networkEquipmentResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	attributes := map[string]schema.Attribute{}
	for name, attrType := range detailsAttrTypes {
		description := detailsDescriptions[name]
		switch attrType.(type) {
		case basetypes.StringType:
			attributes[name] = schema.StringAttribute{
				Computed:      true,
				Description:   description,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			}
		case basetypes.BoolType:
			attributes[name] = schema.BoolAttribute{
				Computed:      true,
				Description:   description,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			}
		default:
			attributes[name] = schema.ListNestedAttribute{
				Computed:      true,
				Description:   description,
				NestedObject:  schema.NestedAttributeObject{Attributes: resourcePortAttributes()},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			}
		}
	}

	attributes["reference"] = schema.StringAttribute{
		Optional:      true,
		Computed:      true,
		Description:   detailsDescriptions["reference"],
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	attributes["reverse_lookup"] = schema.StringAttribute{
		Optional:      true,
		Computed:      true,
		Description:   "The reverse lookup of the public IP address. Can only be set on network equipment with a public IP address.",
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}

	resp.Schema = schema.Schema{
		Description: "Network equipment (switches, firewalls) that Leaseweb provides. " +
			"The resource adopts existing equipment: it can only be imported, never created, and " +
			"removing it from the configuration only removes it from the state. Only reference " +
			"and reverse_lookup can be changed.",
		Attributes: attributes,
	}
}

func resourcePortAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{Computed: true, Description: "The name of the switch or PDU."},
		"port": schema.StringAttribute{Computed: true, Description: "The port on the switch or PDU."},
	}
}

func (n *networkEquipmentResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var state networkEquipmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	equipment, httpResponse, err := n.NetworkequipmentAPI.GetNetworkEquipment(
		ctx,
		state.ID.ValueString(),
	).Execute()
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
		return
	}

	d, diags := newDetails(ctx, equipment)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	reverseLookup := types.StringNull()
	if publicIP := utils.IPAddress(d.PublicIP.ValueString()); publicIP != "" {
		ip, httpResponse, err := n.NetworkequipmentAPI.GetIp(
			ctx,
			d.ID.ValueString(),
			publicIP,
		).Execute()
		switch {
		case err == nil:
			reverseLookup = types.StringPointerValue(ip.ReverseLookup)
		// A private address on the public interface (rm-core switches)
		// is listed as INTERNAL, and the API has no reverse lookup for it.
		case httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound:
		default:
			utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, networkEquipmentResourceModel{
		details:       d,
		ReverseLookup: reverseLookup,
	})...)
}

func (n *networkEquipmentResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var plan, state networkEquipmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if known(plan.Reference) && !plan.Reference.Equal(state.Reference) {
		opts := networkequipment.NewUpdateReferenceOpts(plan.Reference.ValueString())
		httpResponse, err := n.NetworkequipmentAPI.UpdateReference(
			ctx,
			state.ID.ValueString(),
		).UpdateReferenceOpts(*opts).Execute()
		if err != nil {
			utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
			return
		}
		state.Reference = plan.Reference
	}

	if known(plan.ReverseLookup) && !plan.ReverseLookup.Equal(state.ReverseLookup) {
		publicIP := utils.IPAddress(state.PublicIP.ValueString())
		if publicIP == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("reverse_lookup"),
				"Network equipment has no public IP address",
				fmt.Sprintf("Network equipment %s has no public IP address to set a reverse lookup on.", state.ID.ValueString()),
			)
			return
		}
		opts := networkequipment.NewUpdateIpOpts()
		opts.ReverseLookup = plan.ReverseLookup.ValueStringPointer()
		_, httpResponse, err := n.NetworkequipmentAPI.UpdateIp(
			ctx,
			state.ID.ValueString(),
			publicIP,
		).UpdateIpOpts(*opts).Execute()
		if err != nil {
			utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
			return
		}
		state.ReverseLookup = plan.ReverseLookup
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func known(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown()
}

func (n *networkEquipmentResource) Create(
	_ context.Context,
	_ resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	utils.ImportOnlyError(&resp.Diagnostics)
}

// Delete only removes the equipment from the state: its contract is ended
// with Leaseweb, not through the API.
func (n *networkEquipmentResource) Delete(
	_ context.Context,
	_ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
}

func (n *networkEquipmentResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
