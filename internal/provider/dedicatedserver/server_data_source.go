package dedicatedserver

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/leaseweb/terraform-provider-leaseweb/internal/utils"
)

var (
	_ datasource.DataSource              = &serverDataSource{}
	_ datasource.DataSourceWithConfigure = &serverDataSource{}
)

type serverDataSource struct {
	utils.DataSourceAPI
}

type serverDataSourceModel struct {
	ID                                 types.String `tfsdk:"id"`
	AssetID                            types.String `tfsdk:"asset_id"`
	Brand                              types.String `tfsdk:"brand"`
	Chassis                            types.String `tfsdk:"chassis"`
	ContractID                         types.String `tfsdk:"contract_id"`
	CPUQuantity                        types.Int32  `tfsdk:"cpu_quantity"`
	CPUType                            types.String `tfsdk:"cpu_type"`
	Disks                              types.List   `tfsdk:"disks"`
	HardwareRaidCapable                types.Bool   `tfsdk:"hardware_raid_capable"`
	HardwareRaidNvmeCapable            types.Bool   `tfsdk:"hardware_raid_nvme_capable"`
	InternalGateway                    types.String `tfsdk:"internal_gateway"`
	InternalIP                         types.String `tfsdk:"internal_ip"`
	InternalMAC                        types.String `tfsdk:"internal_mac"`
	InternalPorts                      types.List   `tfsdk:"internal_ports"`
	IsAutomationFeatureAvailable       types.Bool   `tfsdk:"is_automation_feature_available"`
	IsIPMIRebootFeatureAvailable       types.Bool   `tfsdk:"is_ipmi_reboot_feature_available"`
	IsPowerCycleFeatureAvailable       types.Bool   `tfsdk:"is_power_cycle_feature_available"`
	IsPrivateNetworkFeatureAvailable   types.Bool   `tfsdk:"is_private_network_feature_available"`
	IsRemoteManagementFeatureAvailable types.Bool   `tfsdk:"is_remote_management_feature_available"`
	LocationRack                       types.String `tfsdk:"location_rack"`
	LocationSite                       types.String `tfsdk:"location_site"`
	LocationSuite                      types.String `tfsdk:"location_suite"`
	LocationUnit                       types.String `tfsdk:"location_unit"`
	PCICards                           types.List   `tfsdk:"pci_cards"`
	PowerPorts                         types.List   `tfsdk:"power_ports"`
	PublicGateway                      types.String `tfsdk:"public_gateway"`
	PublicIP                           types.String `tfsdk:"public_ip"`
	PublicIPNullRouted                 types.Bool   `tfsdk:"public_ip_null_routed"`
	PublicMAC                          types.String `tfsdk:"public_mac"`
	PublicPorts                        types.List   `tfsdk:"public_ports"`
	RackCapacity                       types.String `tfsdk:"rack_capacity"`
	RackID                             types.String `tfsdk:"rack_id"`
	RackType                           types.String `tfsdk:"rack_type"`
	RAMSize                            types.Int32  `tfsdk:"ram_size"`
	RAMUnit                            types.String `tfsdk:"ram_unit"`
	Reference                          types.String `tfsdk:"reference"`
	RemoteGateway                      types.String `tfsdk:"remote_gateway"`
	RemoteIP                           types.String `tfsdk:"remote_ip"`
	RemoteMAC                          types.String `tfsdk:"remote_mac"`
	RemotePorts                        types.List   `tfsdk:"remote_ports"`
	SerialNumber                       types.String `tfsdk:"serial_number"`
}

func (s *serverDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var config serverDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	request := s.DedicatedserverAPI.GetServer(ctx, config.ID.ValueString())
	result, response, err := request.Execute()
	if err != nil {
		utils.SdkError(ctx, &resp.Diagnostics, err, response)
		return
	}

	details, diags := newServerDetails(ctx, result)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(
		resp.State.Set(
			ctx,
			serverDataSourceModel{
				ID:                                 types.StringValue(result.GetId()),
				AssetID:                            details.AssetID,
				Brand:                              details.Brand,
				Chassis:                            details.Chassis,
				ContractID:                         details.ContractID,
				CPUQuantity:                        details.CPUQuantity,
				CPUType:                            details.CPUType,
				Disks:                              details.Disks,
				HardwareRaidCapable:                details.HardwareRaidCapable,
				HardwareRaidNvmeCapable:            details.HardwareRaidNvmeCapable,
				InternalGateway:                    details.InternalGateway,
				InternalIP:                         details.InternalIP,
				InternalMAC:                        details.InternalMAC,
				InternalPorts:                      details.InternalPorts,
				IsAutomationFeatureAvailable:       details.IsAutomationFeatureAvailable,
				IsIPMIRebootFeatureAvailable:       details.IsIPMIRebootFeatureAvailable,
				IsPowerCycleFeatureAvailable:       details.IsPowerCycleFeatureAvailable,
				IsPrivateNetworkFeatureAvailable:   details.IsPrivateNetworkFeatureAvailable,
				IsRemoteManagementFeatureAvailable: details.IsRemoteManagementFeatureAvailable,
				LocationRack:                       details.LocationRack,
				LocationSite:                       details.LocationSite,
				LocationSuite:                      details.LocationSuite,
				LocationUnit:                       details.LocationUnit,
				PCICards:                           details.PCICards,
				PowerPorts:                         details.PowerPorts,
				PublicGateway:                      details.PublicGateway,
				PublicIP:                           details.PublicIP,
				PublicIPNullRouted:                 details.PublicIPNullRouted,
				PublicMAC:                          details.PublicMAC,
				PublicPorts:                        details.PublicPorts,
				RackCapacity:                       details.RackCapacity,
				RackID:                             details.RackID,
				RackType:                           details.RackType,
				RAMSize:                            details.RAMSize,
				RAMUnit:                            details.RAMUnit,
				Reference:                          details.Reference,
				RemoteGateway:                      details.RemoteGateway,
				RemoteIP:                           details.RemoteIP,
				RemoteMAC:                          details.RemoteMAC,
				RemotePorts:                        details.RemotePorts,
				SerialNumber:                       details.SerialNumber,
			},
		)...,
	)
}

func (s *serverDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "The unique identifier of the server.",
			},
			"asset_id": schema.StringAttribute{
				Computed:    true,
				Description: "The Asset ID of the server.",
			},
			"brand": schema.StringAttribute{
				Computed:    true,
				Description: "The brand of the server.",
			},
			"chassis": schema.StringAttribute{
				Computed:    true,
				Description: "The chassis (model) of the server.",
			},
			"contract_id": schema.StringAttribute{
				Computed:    true,
				Description: "The unique identifier of the contract.",
			},
			"cpu_quantity": schema.Int32Attribute{
				Computed:    true,
				Description: "The quantity of the cpu.",
			},
			"cpu_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the cpu.",
			},
			"disks": schema.ListNestedAttribute{
				Computed:     true,
				Description:  "The disk groups of the server.",
				NestedObject: schema.NestedAttributeObject{Attributes: dataSourceDiskAttributes()},
			},
			"hardware_raid_capable": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the server supports hardware RAID.",
			},
			"hardware_raid_nvme_capable": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the server supports hardware RAID over NVMe disks.",
			},
			"internal_gateway": schema.StringAttribute{
				Computed:    true,
				Description: "Internal gateway.",
			},
			"internal_ip": schema.StringAttribute{
				Computed:    true,
				Description: "Internal ip address as the API returns it, including the prefix length.",
			},
			"internal_mac": schema.StringAttribute{
				Computed:    true,
				Description: "Internal mac address.",
			},
			"internal_ports": schema.ListNestedAttribute{
				Computed:     true,
				Description:  "Switch ports the internal network interface is connected to.",
				NestedObject: schema.NestedAttributeObject{Attributes: dataSourcePortAttributes()},
			},
			"is_automation_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if automation feature is available for the server.",
			},
			"is_ipmi_reboot_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if ipmi_reboot feature is available for the server.",
			},
			"is_power_cycle_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if power_cycle feature is available for the server.",
			},
			"is_private_network_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if private network feature is available for the server.",
			},
			"is_remote_management_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if remote management feature is available for the server.",
			},
			"location_rack": schema.StringAttribute{
				Computed:    true,
				Description: "The rack of the location.",
			},
			"location_site": schema.StringAttribute{
				Computed:    true,
				Description: "The site of the location.",
			},
			"location_suite": schema.StringAttribute{
				Computed:    true,
				Description: "The suite of the location.",
			},
			"location_unit": schema.StringAttribute{
				Computed:    true,
				Description: "The unit of the location.",
			},
			"pci_cards": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Descriptions of the PCI cards in the server.",
			},
			"power_ports": schema.ListNestedAttribute{
				Computed:     true,
				Description:  "PDU ports the server is connected to.",
				NestedObject: schema.NestedAttributeObject{Attributes: dataSourcePortAttributes()},
			},
			"public_gateway": schema.StringAttribute{
				Computed:    true,
				Description: "Public gateway.",
			},
			"public_ip": schema.StringAttribute{
				Computed:    true,
				Description: "Public ip address as the API returns it, including the prefix length.",
			},
			"public_ip_null_routed": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the public IP of the dedicated server is null routed or not.",
			},
			"public_mac": schema.StringAttribute{
				Computed:    true,
				Description: "Public mac address.",
			},
			"public_ports": schema.ListNestedAttribute{
				Computed:     true,
				Description:  "Switch ports the public network interface is connected to.",
				NestedObject: schema.NestedAttributeObject{Attributes: dataSourcePortAttributes()},
			},
			"rack_capacity": schema.StringAttribute{
				Computed:    true,
				Description: "The capacity of the rack.",
			},
			"rack_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the rack.",
			},
			"rack_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the rack.",
			},
			"ram_size": schema.Int32Attribute{
				Computed:    true,
				Description: "The size of the ram.",
			},
			"ram_unit": schema.StringAttribute{
				Computed:    true,
				Description: "The unit of the ram.",
			},
			"reference": schema.StringAttribute{
				Computed:    true,
				Description: "Reference of server.",
			},
			"remote_gateway": schema.StringAttribute{
				Computed:    true,
				Description: "Remote gateway.",
			},
			"remote_ip": schema.StringAttribute{
				Computed:    true,
				Description: "Remote ip address as the API returns it, including the prefix length.",
			},
			"remote_mac": schema.StringAttribute{
				Computed:    true,
				Description: "Remote mac address.",
			},
			"remote_ports": schema.ListNestedAttribute{
				Computed:     true,
				Description:  "Switch ports the remote management interface is connected to.",
				NestedObject: schema.NestedAttributeObject{Attributes: dataSourcePortAttributes()},
			},
			"serial_number": schema.StringAttribute{
				Computed:    true,
				Description: "Serial number of server.",
			},
		},
	}
}

func dataSourcePortAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{Computed: true, Description: "The name of the switch or PDU."},
		"port": schema.StringAttribute{Computed: true, Description: "The port on the switch or PDU."},
	}
}

func dataSourceDiskAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":               schema.StringAttribute{Computed: true, Description: "The disk product identifier."},
		"amount":           schema.Int32Attribute{Computed: true, Description: "The number of disks of this kind."},
		"size":             schema.Float64Attribute{Computed: true, Description: "The size of each disk, in unit."},
		"unit":             schema.StringAttribute{Computed: true, Description: "The unit of size."},
		"type":             schema.StringAttribute{Computed: true, Description: "The disk type, such as SSD or NVME."},
		"performance_type": schema.StringAttribute{Computed: true, Description: "The performance type, such as WRITE_INTENSIVE."},
	}
}

func NewServerDataSource() datasource.DataSource {
	return &serverDataSource{
		DataSourceAPI: utils.DataSourceAPI{
			Name: "dedicated_server",
		},
	}
}
