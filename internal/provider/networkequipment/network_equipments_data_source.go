package networkequipment

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/leaseweb/terraform-provider-leaseweb/internal/utils"
)

var (
	_ datasource.DataSource              = &networkEquipmentsDataSource{}
	_ datasource.DataSourceWithConfigure = &networkEquipmentsDataSource{}
)

// pageSize is the largest page the network equipment list returns.
const pageSize int32 = 50

type networkEquipmentsDataSource struct {
	utils.DataSourceAPI
}

type networkEquipmentsDataSourceModel struct {
	IP                types.String `tfsdk:"ip"`
	MacAddress        types.String `tfsdk:"mac_address"`
	NetworkEquipments types.List   `tfsdk:"network_equipments"`
	PrivateRackID     types.String `tfsdk:"private_rack_id"`
	Reference         types.String `tfsdk:"reference"`
	Site              types.String `tfsdk:"site"`
}

func NewNetworkEquipmentsDataSource() datasource.DataSource {
	return &networkEquipmentsDataSource{
		DataSourceAPI: utils.DataSourceAPI{
			Name: "network_equipments",
		},
	}
}

func (n *networkEquipmentsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var config networkEquipmentsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := n.NetworkequipmentAPI.GetNetworkEquipmentList(ctx).Limit(pageSize)
	if v := config.Reference; !v.IsNull() && !v.IsUnknown() {
		request = request.Reference(v.ValueString())
	}
	if v := config.IP; !v.IsNull() && !v.IsUnknown() {
		request = request.Ip(v.ValueString())
	}
	if v := config.MacAddress; !v.IsNull() && !v.IsUnknown() {
		request = request.MacAddress(v.ValueString())
	}
	if v := config.Site; !v.IsNull() && !v.IsUnknown() {
		request = request.Site(v.ValueString())
	}
	if v := config.PrivateRackID; !v.IsNull() && !v.IsUnknown() {
		request = request.PrivateRackId(v.ValueString())
	}

	equipments := []details{}
	var offset int32
	for {
		result, httpResponse, err := request.Offset(offset).Execute()
		if err != nil {
			utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
			return
		}
		for _, equipment := range result.GetNetworkEquipments() {
			d, diags := newDetails(ctx, &equipment)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			equipments = append(equipments, d)
		}

		metadata := result.GetMetadata()
		next := utils.NewOffset(pageSize, offset, metadata.GetTotalCount())
		if next == nil || len(result.GetNetworkEquipments()) == 0 {
			break
		}
		offset = *next
	}

	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: detailsAttrTypes}, equipments)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.NetworkEquipments = list

	resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
}

func (n *networkEquipmentsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	attributes := map[string]schema.Attribute{}
	for name, attrType := range detailsAttrTypes {
		description := detailsDescriptions[name]
		switch attrType.(type) {
		case basetypes.StringType:
			attributes[name] = schema.StringAttribute{Computed: true, Description: description}
		case basetypes.BoolType:
			attributes[name] = schema.BoolAttribute{Computed: true, Description: description}
		default:
			attributes[name] = schema.ListNestedAttribute{
				Computed:    true,
				Description: description,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{Computed: true, Description: "The name of the switch or PDU."},
					"port": schema.StringAttribute{Computed: true, Description: "The port on the switch or PDU."},
				}},
			}
		}
	}

	resp.Schema = schema.Schema{
		Description: "All network equipment of the account that matches the filters.",
		Attributes: map[string]schema.Attribute{
			"ip": schema.StringAttribute{
				Optional:    true,
				Description: "Filter the list by IP address.",
			},
			"mac_address": schema.StringAttribute{
				Optional:    true,
				Description: "Filter the list by MAC address.",
			},
			"network_equipments": schema.ListNestedAttribute{
				Computed:     true,
				Description:  "The network equipment, with every page of the API's list.",
				NestedObject: schema.NestedAttributeObject{Attributes: attributes},
			},
			"private_rack_id": schema.StringAttribute{
				Optional:    true,
				Description: "Filter the list by dedicated rack ID.",
			},
			"reference": schema.StringAttribute{
				Optional:    true,
				Description: "Filter the list by reference.",
			},
			"site": schema.StringAttribute{
				Optional:    true,
				Description: "Filter the list by site.",
			},
		},
	}
}
