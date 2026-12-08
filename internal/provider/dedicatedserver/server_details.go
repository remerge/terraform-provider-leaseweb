package dedicatedserver

import (
	"context"
	"net"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/leaseweb/leaseweb-go-sdk/dedicatedserver/v2"
)

// portAttrTypes describes a switch or PDU port a server is connected to.
var portAttrTypes = map[string]attr.Type{
	"name": types.StringType,
	"port": types.StringType,
}

type portModel struct {
	Name types.String `tfsdk:"name"`
	Port types.String `tfsdk:"port"`
}

// diskAttrTypes describes one disk group of the server's ordered specs.
var diskAttrTypes = map[string]attr.Type{
	"id":               types.StringType,
	"amount":           types.Int32Type,
	"size":             types.Float64Type,
	"unit":             types.StringType,
	"type":             types.StringType,
	"performance_type": types.StringType,
}

type diskModel struct {
	ID              types.String  `tfsdk:"id"`
	Amount          types.Int32   `tfsdk:"amount"`
	Size            types.Float64 `tfsdk:"size"`
	Unit            types.String  `tfsdk:"unit"`
	Type            types.String  `tfsdk:"type"`
	PerformanceType types.String  `tfsdk:"performance_type"`
}

// serverDetails holds the server attributes that the leaseweb_dedicated_server
// data source and resource both expose. Values the API leaves out are null.
type serverDetails struct {
	AssetID                            types.String
	Brand                              types.String
	Chassis                            types.String
	ContractID                         types.String
	CPUQuantity                        types.Int32
	CPUType                            types.String
	Disks                              types.List
	HardwareRaidCapable                types.Bool
	HardwareRaidNvmeCapable            types.Bool
	InternalGateway                    types.String
	InternalIP                         types.String
	InternalMAC                        types.String
	InternalPorts                      types.List
	IsAutomationFeatureAvailable       types.Bool
	IsIPMIRebootFeatureAvailable       types.Bool
	IsPowerCycleFeatureAvailable       types.Bool
	IsPrivateNetworkFeatureAvailable   types.Bool
	IsRemoteManagementFeatureAvailable types.Bool
	LocationRack                       types.String
	LocationSite                       types.String
	LocationSuite                      types.String
	LocationUnit                       types.String
	PCICards                           types.List
	PowerPorts                         types.List
	PublicGateway                      types.String
	PublicIP                           types.String
	PublicIPNullRouted                 types.Bool
	PublicMAC                          types.String
	PublicPorts                        types.List
	RackCapacity                       types.String
	RackID                             types.String
	RackType                           types.String
	RAMSize                            types.Int32
	RAMUnit                            types.String
	Reference                          types.String
	RemoteGateway                      types.String
	RemoteIP                           types.String
	RemoteMAC                          types.String
	RemotePorts                        types.List
	SerialNumber                       types.String
}

func newServerDetails(
	ctx context.Context,
	server *dedicatedserver.Server,
) (serverDetails, diag.Diagnostics) {
	var diags diag.Diagnostics
	var contractID, reference *string
	if contract, ok := server.GetContractOk(); ok {
		contractID, _ = contract.GetIdOk()
		reference, _ = contract.GetReferenceOk()
	}

	var rackID, rackCapacity, rackType *string
	if rack, ok := server.GetRackOk(); ok {
		rackID, _ = rack.GetIdOk()
		rackCapacity, _ = rack.GetCapacityOk()

		if rt, ok := rack.GetTypeOk(); ok && rt != nil {
			rtStr := string(*rt)
			rackType = &rtStr
		}
	}

	var automation, ipmiReboot, powerCycle, privateNetwork, remoteManagement *bool
	if featureAvailability, ok := server.GetFeatureAvailabilityOk(); ok {
		automation, _ = featureAvailability.GetAutomationOk()
		ipmiReboot, _ = featureAvailability.GetIpmiRebootOk()
		powerCycle, _ = featureAvailability.GetPowerCycleOk()
		privateNetwork, _ = featureAvailability.GetPrivateNetworkOk()
		remoteManagement, _ = featureAvailability.GetRemoteManagementOk()
	}

	var locationRack, locationSite, locationSuite, locationUnit *string
	if location, ok := server.GetLocationOk(); ok {
		locationRack, _ = location.GetRackOk()
		locationSite, _ = location.GetSiteOk()
		locationSuite, _ = location.GetSuiteOk()
		locationUnit, _ = location.GetUnitOk()
	}

	var publicPorts, internalPorts, remotePorts []dedicatedserver.Port
	var hasPublic, hasInternal, hasRemote bool
	var publicMAC, publicIP, publicGateway *string
	var publicIPNullRouted *bool
	var internalMAC, internalIP, internalGateway *string
	var remoteMAC, remoteIP, remoteGateway *string
	if networkInterfaces, ok := server.GetNetworkInterfacesOk(); ok {
		if public, ok := networkInterfaces.GetPublicOk(); ok {
			publicMAC, _ = public.GetMacOk()
			publicIP, _ = public.GetIpOk()
			publicGateway, _ = public.GetGatewayOk()
			publicPorts, hasPublic = public.GetPorts(), true
			publicIPNullRouted, _ = public.GetNullRoutedOk()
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

	var ramSize, cpuQuantity *int32
	var ramUnit, cpuType, brand, chassis *string
	var hardwareRaidCapable, hardwareRaidNvmeCapable *bool
	disks := types.ListNull(types.ObjectType{AttrTypes: diskAttrTypes})
	pciCards := types.ListNull(types.StringType)
	if specs, ok := server.GetSpecsOk(); ok {
		brand, _ = specs.GetBrandOk()
		chassis, _ = specs.GetChassisOk()
		hardwareRaidCapable, _ = specs.GetHardwareRaidCapableOk()
		// The SDK model predates hardwareRaidNvmeCapable; the API returns it.
		if v, ok := specs.AdditionalProperties["hardwareRaidNvmeCapable"].(bool); ok {
			hardwareRaidNvmeCapable = &v
		}

		diskModels := []diskModel{}
		for _, hdd := range specs.GetHdd() {
			size := types.Float64Null()
			if v, ok := hdd.GetSizeOk(); ok {
				size = types.Float64Value(float32ToFloat64(*v))
			}
			var performanceType *string
			if v, ok := hdd.GetPerformanceTypeOk(); ok {
				performanceType = v
			}
			diskModels = append(diskModels, diskModel{
				ID:              types.StringPointerValue(hdd.Id),
				Amount:          types.Int32PointerValue(hdd.Amount),
				Size:            size,
				Unit:            types.StringPointerValue(hdd.Unit),
				Type:            types.StringPointerValue(hdd.Type),
				PerformanceType: types.StringPointerValue(performanceType),
			})
		}
		var d diag.Diagnostics
		disks, d = types.ListValueFrom(ctx, types.ObjectType{AttrTypes: diskAttrTypes}, diskModels)
		diags.Append(d...)

		descriptions := []string{}
		for _, card := range specs.GetPciCards() {
			descriptions = append(descriptions, card.GetDescription())
		}
		pciCards, d = types.ListValueFrom(ctx, types.StringType, descriptions)
		diags.Append(d...)

		if ram, ok := specs.GetRamOk(); ok {
			ramSize, _ = ram.GetSizeOk()
			ramUnit, _ = ram.GetUnitOk()
		}
		if cpu, ok := specs.GetCpuOk(); ok {
			cpuQuantity, _ = cpu.GetQuantityOk()
			cpuType, _ = cpu.GetTypeOk()
		}
	}

	portList := func(ports []dedicatedserver.Port, present bool) types.List {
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

	return serverDetails{
		AssetID:                            types.StringValue(server.GetAssetId()),
		Brand:                              types.StringPointerValue(brand),
		Chassis:                            types.StringPointerValue(chassis),
		ContractID:                         types.StringPointerValue(contractID),
		CPUQuantity:                        types.Int32PointerValue(cpuQuantity),
		CPUType:                            types.StringPointerValue(cpuType),
		Disks:                              disks,
		HardwareRaidCapable:                types.BoolPointerValue(hardwareRaidCapable),
		HardwareRaidNvmeCapable:            types.BoolPointerValue(hardwareRaidNvmeCapable),
		InternalGateway:                    types.StringPointerValue(internalGateway),
		InternalIP:                         types.StringPointerValue(internalIP),
		InternalMAC:                        types.StringPointerValue(internalMAC),
		InternalPorts:                      portList(internalPorts, hasInternal),
		IsAutomationFeatureAvailable:       types.BoolPointerValue(automation),
		IsIPMIRebootFeatureAvailable:       types.BoolPointerValue(ipmiReboot),
		IsPowerCycleFeatureAvailable:       types.BoolPointerValue(powerCycle),
		IsPrivateNetworkFeatureAvailable:   types.BoolPointerValue(privateNetwork),
		IsRemoteManagementFeatureAvailable: types.BoolPointerValue(remoteManagement),
		LocationRack:                       types.StringPointerValue(locationRack),
		LocationSite:                       types.StringPointerValue(locationSite),
		LocationSuite:                      types.StringPointerValue(locationSuite),
		LocationUnit:                       types.StringPointerValue(locationUnit),
		PCICards:                           pciCards,
		PowerPorts:                         portList(server.GetPowerPorts(), true),
		PublicGateway:                      types.StringPointerValue(publicGateway),
		PublicIP:                           types.StringPointerValue(publicIP),
		PublicIPNullRouted:                 types.BoolPointerValue(publicIPNullRouted),
		PublicMAC:                          types.StringPointerValue(publicMAC),
		PublicPorts:                        portList(publicPorts, hasPublic),
		RackCapacity:                       types.StringPointerValue(rackCapacity),
		RackID:                             types.StringPointerValue(rackID),
		RackType:                           types.StringPointerValue(rackType),
		RAMSize:                            types.Int32PointerValue(ramSize),
		RAMUnit:                            types.StringPointerValue(ramUnit),
		Reference:                          types.StringPointerValue(reference),
		RemoteGateway:                      types.StringPointerValue(remoteGateway),
		RemoteIP:                           types.StringPointerValue(remoteIP),
		RemoteMAC:                          types.StringPointerValue(remoteMAC),
		RemotePorts:                        portList(remotePorts, hasRemote),
		SerialNumber:                       types.StringValue(server.GetSerialNumber()),
	}, diags
}

// float32ToFloat64 keeps the decimal value the API sent (3.84, not
// 3.8399999141693115): the SDK decodes disk sizes into float32.
func float32ToFloat64(v float32) float64 {
	f, _ := strconv.ParseFloat(strconv.FormatFloat(float64(v), 'f', -1, 32), 64)
	return f
}

// ipAddress returns the address part of an interface IP the API returns
// with a prefix length ("95.211.20.42/26" becomes "95.211.20.42"), for API
// endpoints that take the bare address. A value that is not an IP address
// is returned unchanged.
func ipAddress(value string) string {
	ip := net.ParseIP(strings.SplitN(value, "/", 2)[0])
	if ip == nil {
		return value
	}
	return ip.String()
}
