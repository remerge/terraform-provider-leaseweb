package networkequipment

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/leaseweb/leaseweb-go-sdk/networkequipment/v2"
)

// portAttrTypes describes a switch or PDU port the equipment is connected to.
var portAttrTypes = map[string]attr.Type{
	"name": types.StringType,
	"port": types.StringType,
}

type portModel struct {
	Name types.String `tfsdk:"name"`
	Port types.String `tfsdk:"port"`
}

// details holds the network equipment attributes that the
// leaseweb_network_equipments data source and the leaseweb_network_equipment
// resource both expose. Values the API leaves out are null.
type details struct {
	Brand              types.String `tfsdk:"brand"`
	ContractID         types.String `tfsdk:"contract_id"`
	ID                 types.String `tfsdk:"id"`
	InternalGateway    types.String `tfsdk:"internal_gateway"`
	InternalIP         types.String `tfsdk:"internal_ip"`
	InternalMAC        types.String `tfsdk:"internal_mac"`
	InternalPorts      types.List   `tfsdk:"internal_ports"`
	LocationRack       types.String `tfsdk:"location_rack"`
	LocationSite       types.String `tfsdk:"location_site"`
	LocationSuite      types.String `tfsdk:"location_suite"`
	LocationUnit       types.String `tfsdk:"location_unit"`
	Model              types.String `tfsdk:"model"`
	Name               types.String `tfsdk:"name"`
	PowerPorts         types.List   `tfsdk:"power_ports"`
	PublicGateway      types.String `tfsdk:"public_gateway"`
	PublicIP           types.String `tfsdk:"public_ip"`
	PublicIPNullRouted types.Bool   `tfsdk:"public_ip_null_routed"`
	PublicMAC          types.String `tfsdk:"public_mac"`
	PublicPorts        types.List   `tfsdk:"public_ports"`
	RackCapacity       types.String `tfsdk:"rack_capacity"`
	RackID             types.String `tfsdk:"rack_id"`
	RackType           types.String `tfsdk:"rack_type"`
	Reference          types.String `tfsdk:"reference"`
	RemoteGateway      types.String `tfsdk:"remote_gateway"`
	RemoteIP           types.String `tfsdk:"remote_ip"`
	RemoteMAC          types.String `tfsdk:"remote_mac"`
	RemotePorts        types.List   `tfsdk:"remote_ports"`
	SerialNumber       types.String `tfsdk:"serial_number"`
	Type               types.String `tfsdk:"type"`
}

// detailsAttrTypes are the attribute types of details, for nesting them in
// the data source's list.
var detailsAttrTypes = map[string]attr.Type{
	"brand":                 types.StringType,
	"contract_id":           types.StringType,
	"id":                    types.StringType,
	"internal_gateway":      types.StringType,
	"internal_ip":           types.StringType,
	"internal_mac":          types.StringType,
	"internal_ports":        types.ListType{ElemType: types.ObjectType{AttrTypes: portAttrTypes}},
	"location_rack":         types.StringType,
	"location_site":         types.StringType,
	"location_suite":        types.StringType,
	"location_unit":         types.StringType,
	"model":                 types.StringType,
	"name":                  types.StringType,
	"power_ports":           types.ListType{ElemType: types.ObjectType{AttrTypes: portAttrTypes}},
	"public_gateway":        types.StringType,
	"public_ip":             types.StringType,
	"public_ip_null_routed": types.BoolType,
	"public_mac":            types.StringType,
	"public_ports":          types.ListType{ElemType: types.ObjectType{AttrTypes: portAttrTypes}},
	"rack_capacity":         types.StringType,
	"rack_id":               types.StringType,
	"rack_type":             types.StringType,
	"reference":             types.StringType,
	"remote_gateway":        types.StringType,
	"remote_ip":             types.StringType,
	"remote_mac":            types.StringType,
	"remote_ports":          types.ListType{ElemType: types.ObjectType{AttrTypes: portAttrTypes}},
	"serial_number":         types.StringType,
	"type":                  types.StringType,
}

// detailsDescriptions documents every details attribute once, for the
// resource and the data source schema.
var detailsDescriptions = map[string]string{
	"brand":                 "The brand of the network equipment.",
	"contract_id":           "The ID of the contract.",
	"id":                    "The unique identifier of the network equipment.",
	"internal_gateway":      "The gateway of the internal network interface.",
	"internal_ip":           "The IP address of the internal network interface, with prefix length.",
	"internal_mac":          "The MAC address of the internal network interface.",
	"internal_ports":        "Switch ports the internal network interface is connected to.",
	"location_rack":         "The rack of the location.",
	"location_site":         "The site of the location.",
	"location_suite":        "The suite of the location.",
	"location_unit":         "The unit of the location.",
	"model":                 "The model of the network equipment.",
	"name":                  "The name Leaseweb gave the network equipment.",
	"power_ports":           "PDU ports the network equipment draws power from.",
	"public_gateway":        "The gateway of the public network interface.",
	"public_ip":             "The IP address of the public network interface, with prefix length.",
	"public_ip_null_routed": "Whether the public IP address is null routed.",
	"public_mac":            "The MAC address of the public network interface.",
	"public_ports":          "Switch ports the public network interface is connected to.",
	"rack_capacity":         "The capacity of the rack.",
	"rack_id":               "The ID of the rack.",
	"rack_type":             "The type of the rack.",
	"reference":             "The reference of the network equipment's contract.",
	"remote_gateway":        "The gateway of the remote management network interface.",
	"remote_ip":             "The IP address of the remote management network interface, with prefix length.",
	"remote_mac":            "The MAC address of the remote management network interface.",
	"remote_ports":          "Switch ports the remote management network interface is connected to.",
	"serial_number":         "The serial number of the network equipment.",
	"type":                  "The type of the network equipment, such as SWITCH or FIREWALL.",
}

func newDetails(
	ctx context.Context,
	equipment *networkequipment.NetworkEquipment,
) (details, diag.Diagnostics) {
	var diags diag.Diagnostics

	var contractID, reference *string
	if contract, ok := equipment.GetContractOk(); ok {
		contractID, _ = contract.GetIdOk()
		reference, _ = contract.GetReferenceOk()
	}

	var rackID, rackCapacity, rackType *string
	if rack, ok := equipment.GetRackOk(); ok {
		rackID, _ = rack.GetIdOk()
		rackCapacity, _ = rack.GetCapacityOk()
		if rt, ok := rack.GetTypeOk(); ok && rt != nil {
			rtStr := string(*rt)
			rackType = &rtStr
		}
	}

	var locationRack, locationSite, locationSuite, locationUnit *string
	if location, ok := equipment.GetLocationOk(); ok {
		locationRack, _ = location.GetRackOk()
		locationSite, _ = location.GetSiteOk()
		locationSuite, _ = location.GetSuiteOk()
		locationUnit, _ = location.GetUnitOk()
	}

	var brand, model *string
	if specs, ok := equipment.GetSpecsOk(); ok {
		brand, _ = specs.GetBrandOk()
		model, _ = specs.GetModelOk()
	}

	var publicPorts, internalPorts, remotePorts []networkequipment.Port
	var hasPublic, hasInternal, hasRemote bool
	var publicMAC, publicIP, publicGateway *string
	var publicIPNullRouted *bool
	var internalMAC, internalIP, internalGateway *string
	var remoteMAC, remoteIP, remoteGateway *string
	if networkInterfaces, ok := equipment.GetNetworkInterfacesOk(); ok {
		if public, ok := networkInterfaces.GetPublicOk(); ok {
			publicMAC, _ = public.GetMacOk()
			publicIP, _ = public.GetIpOk()
			publicGateway, _ = public.GetGatewayOk()
			publicIPNullRouted, _ = public.GetNullRoutedOk()
			publicPorts, hasPublic = public.GetPorts(), true
		}
		if internal, ok := networkInterfaces.GetInternalOk(); ok {
			internalMAC, _ = internal.GetMacOk()
			internalIP, _ = internal.GetIpOk()
			internalGateway, _ = internal.GetGatewayOk()
			internalPorts, hasInternal = internal.GetPorts(), true
		}
		if remote, ok := networkInterfaces.GetRemoteManagementOk(); ok {
			remoteMAC, _ = remote.GetMacOk()
			remoteIP, _ = remote.GetIpOk()
			remoteGateway, _ = remote.GetGatewayOk()
			remotePorts, hasRemote = remote.GetPorts(), true
		}
	}

	portList := func(ports []networkequipment.Port, present bool) types.List {
		if !present {
			return types.ListNull(types.ObjectType{AttrTypes: portAttrTypes})
		}
		models := []portModel{}
		for _, p := range ports {
			models = append(models, portModel{
				Name: types.StringPointerValue(p.Name),
				Port: types.StringPointerValue(p.Port),
			})
		}
		list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: portAttrTypes}, models)
		diags.Append(d...)
		return list
	}

	return details{
		Brand:              types.StringPointerValue(brand),
		ContractID:         types.StringPointerValue(contractID),
		ID:                 types.StringValue(equipment.GetId()),
		InternalGateway:    types.StringPointerValue(internalGateway),
		InternalIP:         types.StringPointerValue(internalIP),
		InternalMAC:        types.StringPointerValue(internalMAC),
		InternalPorts:      portList(internalPorts, hasInternal),
		LocationRack:       types.StringPointerValue(locationRack),
		LocationSite:       types.StringPointerValue(locationSite),
		LocationSuite:      types.StringPointerValue(locationSuite),
		LocationUnit:       types.StringPointerValue(locationUnit),
		Model:              types.StringPointerValue(model),
		Name:               types.StringPointerValue(equipment.Name),
		PowerPorts:         portList(equipment.GetPowerPorts(), true),
		PublicGateway:      types.StringPointerValue(publicGateway),
		PublicIP:           types.StringPointerValue(publicIP),
		PublicIPNullRouted: types.BoolPointerValue(publicIPNullRouted),
		PublicMAC:          types.StringPointerValue(publicMAC),
		PublicPorts:        portList(publicPorts, hasPublic),
		RackCapacity:       types.StringPointerValue(rackCapacity),
		RackID:             types.StringPointerValue(rackID),
		RackType:           types.StringPointerValue(rackType),
		Reference:          types.StringPointerValue(reference),
		RemoteGateway:      types.StringPointerValue(remoteGateway),
		RemoteIP:           types.StringPointerValue(remoteIP),
		RemoteMAC:          types.StringPointerValue(remoteMAC),
		RemotePorts:        portList(remotePorts, hasRemote),
		SerialNumber:       types.StringPointerValue(equipment.SerialNumber),
		Type:               types.StringPointerValue(equipment.Type),
	}, diags
}
