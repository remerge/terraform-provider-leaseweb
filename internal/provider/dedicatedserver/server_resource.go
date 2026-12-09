package dedicatedserver

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/leaseweb/leaseweb-go-sdk/dedicatedserver/v2"
	"github.com/leaseweb/terraform-provider-leaseweb/internal/utils"
)

var (
	_ resource.Resource                 = &serverResource{}
	_ resource.ResourceWithConfigure    = &serverResource{}
	_ resource.ResourceWithImportState  = &serverResource{}
	_ resource.ResourceWithUpgradeState = &serverResource{}
)

type serverResource struct {
	utils.ResourceAPI
}

type serverResourceModel struct {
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
	ReverseLookup                      types.String `tfsdk:"reverse_lookup"`
	DHCPLease                          types.String `tfsdk:"dhcp_lease"`
	PoweredOn                          types.Bool   `tfsdk:"powered_on"`
	PublicNetworkInterfaceOpened       types.Bool   `tfsdk:"public_network_interface_opened"`
	RemoteManagementIP                 types.String `tfsdk:"remote_management_ip"`
	Location                           types.Object `tfsdk:"location"`
}

// locationResourceModel is the deprecated location object, superseded by
// the location_* attributes.
type locationResourceModel struct {
	Rack  types.String `tfsdk:"rack"`
	Site  types.String `tfsdk:"site"`
	Suite types.String `tfsdk:"suite"`
	Unit  types.String `tfsdk:"unit"`
}

var locationAttrTypes = map[string]attr.Type{
	"rack":  types.StringType,
	"site":  types.StringType,
	"suite": types.StringType,
	"unit":  types.StringType,
}

func NewServerResource() resource.Resource {
	return &serverResource{
		ResourceAPI: utils.ResourceAPI{
			Name: "dedicated_server",
		},
	}
}

func (s *serverResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		// Version 1 renamed remote_management_ip to remote_ip and flattened
		// location into location_*; see UpgradeState.
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The unique identifier of the server.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"asset_id": schema.StringAttribute{
				Computed:    true,
				Description: "The Asset ID of the server.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"brand": schema.StringAttribute{
				Computed:      true,
				Description:   "The brand of the server.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"chassis": schema.StringAttribute{
				Computed:      true,
				Description:   "The chassis (model) of the server.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"contract_id": schema.StringAttribute{
				Computed:    true,
				Description: "The unique identifier of the contract.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"cpu_quantity": schema.Int32Attribute{
				Computed:    true,
				Description: "The quantity of the cpu.",
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
			},
			"cpu_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the cpu.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"disks": schema.ListNestedAttribute{
				Computed:      true,
				Description:   "The disk groups of the server.",
				NestedObject:  schema.NestedAttributeObject{Attributes: resourceDiskAttributes()},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"hardware_raid_capable": schema.BoolAttribute{
				Computed:      true,
				Description:   "Whether the server supports hardware RAID.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"hardware_raid_nvme_capable": schema.BoolAttribute{
				Computed:      true,
				Description:   "Whether the server supports hardware RAID over NVMe disks.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"internal_gateway": schema.StringAttribute{
				Computed:    true,
				Description: "Internal gateway.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"internal_ip": schema.StringAttribute{
				Computed:    true,
				Description: "Internal ip address as the API returns it, including the prefix length.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"internal_mac": schema.StringAttribute{
				Computed:    true,
				Description: "Internal mac address.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"internal_ports": schema.ListNestedAttribute{
				Computed:      true,
				Description:   "Switch ports the internal network interface is connected to.",
				NestedObject:  schema.NestedAttributeObject{Attributes: resourcePortAttributes()},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"is_automation_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if automation feature is available for the server.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"is_ipmi_reboot_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if ipmi_reboot feature is available for the server.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"is_power_cycle_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if power_cycle feature is available for the server.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"is_private_network_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if private network feature is available for the server.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"is_remote_management_feature_available": schema.BoolAttribute{
				Computed:    true,
				Description: "To check if remote management feature is available for the server.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"location_rack": schema.StringAttribute{
				Computed:    true,
				Description: "The rack of the location.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"location_site": schema.StringAttribute{
				Computed:    true,
				Description: "The site of the location.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"location_suite": schema.StringAttribute{
				Computed:    true,
				Description: "The suite of the location.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"location_unit": schema.StringAttribute{
				Computed:    true,
				Description: "The unit of the location.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"pci_cards": schema.ListAttribute{
				Computed:      true,
				ElementType:   types.StringType,
				Description:   "Descriptions of the PCI cards in the server.",
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"power_ports": schema.ListNestedAttribute{
				Computed:      true,
				Description:   "PDU ports the server is connected to.",
				NestedObject:  schema.NestedAttributeObject{Attributes: resourcePortAttributes()},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"public_gateway": schema.StringAttribute{
				Computed:    true,
				Description: "Public gateway.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"public_ip": schema.StringAttribute{
				Computed:    true,
				Description: "Public ip address as the API returns it, including the prefix length.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"public_ip_null_routed": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the public IP of the dedicated server is null routed or not.",
			},
			"public_mac": schema.StringAttribute{
				Computed:    true,
				Description: "Public mac address.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"public_ports": schema.ListNestedAttribute{
				Computed:      true,
				Description:   "Switch ports the public network interface is connected to.",
				NestedObject:  schema.NestedAttributeObject{Attributes: resourcePortAttributes()},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"rack_capacity": schema.StringAttribute{
				Computed:    true,
				Description: "The capacity of the rack.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"rack_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the rack.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"rack_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the rack.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ram_size": schema.Int32Attribute{
				Computed:    true,
				Description: "The size of the ram.",
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
			},
			"ram_unit": schema.StringAttribute{
				Computed:    true,
				Description: "The unit of the ram.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"reference": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Reference of server.",
				Validators: []validator.String{
					stringvalidator.LengthAtMost(100),
				},
			},
			"remote_gateway": schema.StringAttribute{
				Computed:    true,
				Description: "Remote gateway.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"remote_ip": schema.StringAttribute{
				Computed:    true,
				Description: "Remote ip address as the API returns it, including the prefix length.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"remote_mac": schema.StringAttribute{
				Computed:    true,
				Description: "Remote mac address.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"remote_ports": schema.ListNestedAttribute{
				Computed:      true,
				Description:   "Switch ports the remote management interface is connected to.",
				NestedObject:  schema.NestedAttributeObject{Attributes: resourcePortAttributes()},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"serial_number": schema.StringAttribute{
				Computed:    true,
				Description: "Serial number of server.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"reverse_lookup": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The reverse lookup associated with the dedicated server public IP.",
			},
			"dhcp_lease": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The URL of PXE boot the dedicated server is booting from.",
			},
			"powered_on": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the dedicated server is powered on or not.",
			},
			"public_network_interface_opened": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the public network interface of the dedicated server is opened or not.",
			},
			"remote_management_ip": schema.StringAttribute{
				Computed:           true,
				Description:        "The remote management IP of the dedicated server, without prefix length.",
				DeprecationMessage: "Use remote_ip instead. remote_management_ip will be removed in a future release.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"location": schema.SingleNestedAttribute{
				Computed:           true,
				DeprecationMessage: "Use location_rack, location_site, location_suite and location_unit instead. location will be removed in a future release.",
				Attributes: map[string]schema.Attribute{
					"rack": schema.StringAttribute{
						Computed:    true,
						Description: "the location rack",
					},
					"site": schema.StringAttribute{
						Computed:    true,
						Description: "the location site",
					},
					"suite": schema.StringAttribute{
						Computed:    true,
						Description: "the location suite",
					},
					"unit": schema.StringAttribute{
						Computed:    true,
						Description: "the location unit",
					},
				},
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}

	utils.AddUnsupportedActionsNotation(
		resp,
		[]utils.Action{utils.CreateAction, utils.DeleteAction},
	)
}

func (s *serverResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var state serverResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Getting server info
	server, httpResponse, err := s.DedicatedserverAPI.GetServer(
		ctx,
		state.ID.ValueString(),
	).Execute()
	if err != nil {
		utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
		return
	}

	details, diags := newServerDetails(ctx, server)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	publicIP := utils.IPAddress(details.PublicIP.ValueString())

	// Getting server power info
	getServerPowerStatusResult, httpResponse, err := s.DedicatedserverAPI.GetPowerStatus(
		ctx,
		state.ID.ValueString(),
	).Execute()
	if err != nil {
		utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
		return
	}

	pdu := getServerPowerStatusResult.GetPdu()
	ipmi := getServerPowerStatusResult.GetIpmi()
	poweredOn := pdu.GetStatus() != "off" && ipmi.GetStatus() != "off"

	// Getting server public network interface info
	operationNetworkInterface, httpResponse, err := s.DedicatedserverAPI.GetNetworkInterface(
		ctx,
		state.ID.ValueString(),
		dedicatedserver.NETWORKTYPEURL_PUBLIC,
	).Execute()
	publicNetworkOpened, diags := publicNetworkInterfaceOpened(
		ctx,
		state.PublicNetworkInterfaceOpened,
		operationNetworkInterface,
		httpResponse,
		err,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Getting server DHCP info
	getServerDhcpReservationListResult, httpResponse, err := s.DedicatedserverAPI.GetDhcpReservationList(
		ctx,
		state.ID.ValueString(),
	).Execute()
	if err != nil {
		utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
		return
	}
	var dhcpLease string
	if len(getServerDhcpReservationListResult.GetLeases()) != 0 {
		leases := getServerDhcpReservationListResult.GetLeases()
		dhcpLease = leases[0].GetBootfile()
	}

	// Getting server public IP info
	var reverseLookup string
	if publicIP != "" {
		ip, httpResponse, err := s.DedicatedserverAPI.GetIp(
			ctx,
			state.ID.ValueString(),
			publicIP,
		).Execute()
		if err != nil {
			utils.SdkError(ctx, &resp.Diagnostics, err, httpResponse)
			return
		}
		reverseLookup = ip.GetReverseLookup()
	}

	location, diags := types.ObjectValueFrom(ctx, locationAttrTypes, locationResourceModel{
		Rack:  details.LocationRack,
		Site:  details.LocationSite,
		Suite: details.LocationSuite,
		Unit:  details.LocationUnit,
	})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(
		resp.State.Set(
			ctx,
			serverResourceModel{
				ID:                                 types.StringValue(server.GetId()),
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
				ReverseLookup:                      types.StringValue(reverseLookup),
				DHCPLease:                          types.StringValue(dhcpLease),
				PoweredOn:                          types.BoolValue(poweredOn),
				PublicNetworkInterfaceOpened:       publicNetworkOpened,
				RemoteManagementIP:                 types.StringValue(utils.IPAddress(details.RemoteIP.ValueString())),
				Location:                           location,
			},
		)...,
	)
}

// publicNetworkInterfaceOpened returns whether the public network interface
// is open. A server without a public interface (404) reports false. The API
// answers 5xx for some servers whose switch assignment is missing in
// Leaseweb's inventory; that is a Leaseweb problem the server itself does
// not have, so it only warns and keeps the value the state already had.
func publicNetworkInterfaceOpened(
	ctx context.Context,
	prior types.Bool,
	networkInterface *dedicatedserver.OperationNetworkInterface,
	httpResponse *http.Response,
	err error,
) (types.Bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	switch {
	case err == nil:
		return types.BoolValue(networkInterface != nil && networkInterface.GetStatus() == "open"), diags
	case httpResponse == nil, httpResponse.StatusCode == http.StatusNotFound:
		return types.BoolValue(false), diags
	case httpResponse.StatusCode >= http.StatusInternalServerError:
		diags.AddWarning(
			"Public network interface status unavailable",
			fmt.Sprintf(
				"The Leaseweb API answered %s for the public network interface, so public_network_interface_opened keeps its previous value. "+
					"Leaseweb support can fix the server's switch assignment in their inventory.",
				httpResponse.Status,
			),
		)
		return prior, diags
	default:
		var sdkDiags diag.Diagnostics
		utils.SdkError(ctx, &sdkDiags, err, httpResponse)
		return prior, sdkDiags
	}
}

func resourcePortAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{Computed: true, Description: "The name of the switch or PDU."},
		"port": schema.StringAttribute{Computed: true, Description: "The port on the switch or PDU."},
	}
}

func resourceDiskAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":               schema.StringAttribute{Computed: true, Description: "The disk product identifier."},
		"amount":           schema.Int32Attribute{Computed: true, Description: "The number of disks of this kind."},
		"size":             schema.Float64Attribute{Computed: true, Description: "The size of each disk, in unit."},
		"unit":             schema.StringAttribute{Computed: true, Description: "The unit of size."},
		"type":             schema.StringAttribute{Computed: true, Description: "The disk type, such as SSD or NVME."},
		"performance_type": schema.StringAttribute{Computed: true, Description: "The performance type, such as WRITE_INTENSIVE."},
	}
}

func (s *serverResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(
		ctx,
		path.Root("id"),
		req,
		resp,
	)
}

func (s *serverResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var plan serverResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state serverResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Updating reference
	if !plan.Reference.IsNull() && !plan.Reference.IsUnknown() {
		opts := dedicatedserver.NewUpdateReferenceOpts(plan.Reference.ValueString())
		response, err := s.DedicatedserverAPI.UpdateReference(
			ctx,
			state.ID.ValueString(),
		).UpdateReferenceOpts(*opts).Execute()
		if err != nil {
			utils.SdkError(ctx, &resp.Diagnostics, err, response)
			return
		}
		state.Reference = plan.Reference
	}

	// Updating Power status
	if !plan.PoweredOn.IsNull() && !plan.PoweredOn.IsUnknown() {
		if plan.PoweredOn.ValueBool() {
			request := s.DedicatedserverAPI.PowerOn(ctx, state.ID.ValueString())
			response, err := request.Execute()
			if err != nil {
				utils.SdkError(ctx, &resp.Diagnostics, err, response)
				return
			}
		} else {
			request := s.DedicatedserverAPI.PowerOff(ctx, state.ID.ValueString())
			response, err := request.Execute()
			if err != nil {
				utils.SdkError(ctx, &resp.Diagnostics, err, response)
				return
			}
		}
		state.PoweredOn = plan.PoweredOn
	}

	// Updating Reverse Lookup
	isPublicIPExists := !state.PublicIP.IsNull() && !state.PublicIP.IsUnknown() && state.PublicIP.ValueString() != ""
	if !plan.ReverseLookup.IsNull() && !plan.ReverseLookup.IsUnknown() && isPublicIPExists {
		opts := dedicatedserver.NewUpdateIpProfileOpts()
		opts.ReverseLookup = plan.ReverseLookup.ValueStringPointer()
		_, response, err := s.DedicatedserverAPI.UpdateIpProfile(
			ctx,
			state.ID.ValueString(),
			utils.IPAddress(state.PublicIP.ValueString()),
		).UpdateIpProfileOpts(*opts).Execute()
		if err != nil {
			utils.SdkError(ctx, &resp.Diagnostics, err, response)
			return
		}
		state.ReverseLookup = plan.ReverseLookup
	}

	// Updating an IP null routing
	if !plan.PublicIPNullRouted.IsNull() && !plan.PublicIPNullRouted.IsUnknown() && plan.PublicIPNullRouted != state.PublicIPNullRouted && isPublicIPExists {
		if plan.PublicIPNullRouted.ValueBool() {
			_, response, err := s.DedicatedserverAPI.NullIpRoute(
				ctx,
				state.ID.ValueString(),
				utils.IPAddress(state.PublicIP.ValueString()),
			).Execute()
			if err != nil {
				utils.SdkError(ctx, &resp.Diagnostics, err, response)
				return
			}
		} else {
			_, response, err := s.DedicatedserverAPI.RemoveNullIpRoute(
				ctx,
				state.ID.ValueString(),
				utils.IPAddress(state.PublicIP.ValueString()),
			).Execute()
			if err != nil {
				utils.SdkError(ctx, &resp.Diagnostics, err, response)
				return
			}
		}
		state.PublicIPNullRouted = plan.PublicIPNullRouted
	}

	// Updating dhcp lease
	if !plan.DHCPLease.IsNull() && !plan.DHCPLease.IsUnknown() {
		if plan.DHCPLease.ValueString() != "" {
			opts := dedicatedserver.NewCreateDhcpReservationOpts(plan.DHCPLease.ValueString())
			response, err := s.DedicatedserverAPI.CreateDhcpReservation(
				ctx,
				state.ID.ValueString(),
			).CreateDhcpReservationOpts(*opts).Execute()
			if err != nil {
				utils.SdkError(ctx, &resp.Diagnostics, err, response)
				return
			}
		} else {
			response, err := s.DedicatedserverAPI.DeleteDhcpReservation(
				ctx,
				state.ID.ValueString(),
			).Execute()
			if err != nil {
				utils.SdkError(ctx, &resp.Diagnostics, err, response)
				return
			}
		}
		state.DHCPLease = plan.DHCPLease
	}

	// Updating network interface status
	if !plan.PublicIPNullRouted.IsNull() && !plan.PublicIPNullRouted.IsUnknown() && plan.PublicNetworkInterfaceOpened != state.PublicNetworkInterfaceOpened {
		if plan.PublicNetworkInterfaceOpened.ValueBool() {
			response, err := s.DedicatedserverAPI.OpenNetworkInterface(
				ctx,
				state.ID.ValueString(),
				dedicatedserver.NETWORKTYPEURL_PUBLIC,
			).Execute()
			if err != nil {
				utils.SdkError(ctx, &resp.Diagnostics, err, response)
				return
			}
		} else {
			response, err := s.DedicatedserverAPI.CloseNetworkInterface(
				ctx,
				state.ID.ValueString(),
				dedicatedserver.NETWORKTYPEURL_PUBLIC,
			).Execute()
			if err != nil {
				utils.SdkError(ctx, &resp.Diagnostics, err, response)
				return
			}
		}
		state.PublicNetworkInterfaceOpened = plan.PublicNetworkInterfaceOpened
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (s *serverResource) Create(
	_ context.Context,
	_ resource.CreateRequest,
	response *resource.CreateResponse,
) {
	utils.ImportOnlyError(&response.Diagnostics)
}

func (s *serverResource) Delete(
	_ context.Context,
	_ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
}
