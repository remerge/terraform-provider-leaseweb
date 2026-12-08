package dedicatedserver

import (
	"net"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/leaseweb/leaseweb-go-sdk/dedicatedserver/v2"
)

// serverDetails holds the server attributes that the leaseweb_dedicated_server
// data source and resource both expose. Values the API leaves out are null.
type serverDetails struct {
	AssetID                            types.String
	ContractID                         types.String
	CPUQuantity                        types.Int32
	CPUType                            types.String
	InternalGateway                    types.String
	InternalIP                         types.String
	InternalMAC                        types.String
	IsAutomationFeatureAvailable       types.Bool
	IsIPMIRebootFeatureAvailable       types.Bool
	IsPowerCycleFeatureAvailable       types.Bool
	IsPrivateNetworkFeatureAvailable   types.Bool
	IsRemoteManagementFeatureAvailable types.Bool
	LocationRack                       types.String
	LocationSite                       types.String
	LocationSuite                      types.String
	LocationUnit                       types.String
	PublicGateway                      types.String
	PublicIP                           types.String
	PublicIPNullRouted                 types.Bool
	PublicMAC                          types.String
	RackCapacity                       types.String
	RackID                             types.String
	RackType                           types.String
	RAMSize                            types.Int32
	RAMUnit                            types.String
	Reference                          types.String
	RemoteGateway                      types.String
	RemoteIP                           types.String
	RemoteMAC                          types.String
	SerialNumber                       types.String
}

func newServerDetails(server *dedicatedserver.Server) serverDetails {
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

	var publicMAC, publicIP, publicGateway *string
	var publicIPNullRouted *bool
	var internalMAC, internalIP, internalGateway *string
	var remoteMAC, remoteIP, remoteGateway *string
	if networkInterfaces, ok := server.GetNetworkInterfacesOk(); ok {
		if public, ok := networkInterfaces.GetPublicOk(); ok {
			publicMAC, _ = public.GetMacOk()
			publicIP, _ = public.GetIpOk()
			publicGateway, _ = public.GetGatewayOk()
			publicIPNullRouted, _ = public.GetNullRoutedOk()
		}
		if internal, ok := networkInterfaces.GetInternalOk(); ok {
			internalMAC, _ = internal.GetMacOk()
			internalIP, _ = internal.GetIpOk()
			internalGateway, _ = internal.GetGatewayOk()
		}
		if remote, ok := networkInterfaces.GetRemoteManagementOk(); ok {
			remoteMAC, _ = remote.GetMacOk()
			remoteIP, _ = remote.GetIpOk()
			remoteGateway, _ = remote.GetGatewayOk()
		}
	}

	var ramSize, cpuQuantity *int32
	var ramUnit, cpuType *string
	if specs, ok := server.GetSpecsOk(); ok {
		if ram, ok := specs.GetRamOk(); ok {
			ramSize, _ = ram.GetSizeOk()
			ramUnit, _ = ram.GetUnitOk()
		}
		if cpu, ok := specs.GetCpuOk(); ok {
			cpuQuantity, _ = cpu.GetQuantityOk()
			cpuType, _ = cpu.GetTypeOk()
		}
	}

	return serverDetails{
		AssetID:                            types.StringValue(server.GetAssetId()),
		ContractID:                         types.StringPointerValue(contractID),
		CPUQuantity:                        types.Int32PointerValue(cpuQuantity),
		CPUType:                            types.StringPointerValue(cpuType),
		InternalGateway:                    types.StringPointerValue(internalGateway),
		InternalIP:                         types.StringPointerValue(internalIP),
		InternalMAC:                        types.StringPointerValue(internalMAC),
		IsAutomationFeatureAvailable:       types.BoolPointerValue(automation),
		IsIPMIRebootFeatureAvailable:       types.BoolPointerValue(ipmiReboot),
		IsPowerCycleFeatureAvailable:       types.BoolPointerValue(powerCycle),
		IsPrivateNetworkFeatureAvailable:   types.BoolPointerValue(privateNetwork),
		IsRemoteManagementFeatureAvailable: types.BoolPointerValue(remoteManagement),
		LocationRack:                       types.StringPointerValue(locationRack),
		LocationSite:                       types.StringPointerValue(locationSite),
		LocationSuite:                      types.StringPointerValue(locationSuite),
		LocationUnit:                       types.StringPointerValue(locationUnit),
		PublicGateway:                      types.StringPointerValue(publicGateway),
		PublicIP:                           types.StringPointerValue(publicIP),
		PublicIPNullRouted:                 types.BoolPointerValue(publicIPNullRouted),
		PublicMAC:                          types.StringPointerValue(publicMAC),
		RackCapacity:                       types.StringPointerValue(rackCapacity),
		RackID:                             types.StringPointerValue(rackID),
		RackType:                           types.StringPointerValue(rackType),
		RAMSize:                            types.Int32PointerValue(ramSize),
		RAMUnit:                            types.StringPointerValue(ramUnit),
		Reference:                          types.StringPointerValue(reference),
		RemoteGateway:                      types.StringPointerValue(remoteGateway),
		RemoteIP:                           types.StringPointerValue(remoteIP),
		RemoteMAC:                          types.StringPointerValue(remoteMAC),
		SerialNumber:                       types.StringValue(server.GetSerialNumber()),
	}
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
