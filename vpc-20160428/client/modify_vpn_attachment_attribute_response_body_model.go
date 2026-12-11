// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyVpnAttachmentAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAttachInstanceId(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetAttachInstanceId() *string
	SetAttachType(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetAttachType() *string
	SetCreateTime(v int64) *ModifyVpnAttachmentAttributeResponseBody
	GetCreateTime() *int64
	SetCustomerGatewayId(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetCustomerGatewayId() *string
	SetDescription(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetDescription() *string
	SetEffectImmediately(v bool) *ModifyVpnAttachmentAttributeResponseBody
	GetEffectImmediately() *bool
	SetEnableDpd(v bool) *ModifyVpnAttachmentAttributeResponseBody
	GetEnableDpd() *bool
	SetEnableNatTraversal(v bool) *ModifyVpnAttachmentAttributeResponseBody
	GetEnableNatTraversal() *bool
	SetEnableTunnelsBgp(v bool) *ModifyVpnAttachmentAttributeResponseBody
	GetEnableTunnelsBgp() *bool
	SetIkeConfig(v *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) *ModifyVpnAttachmentAttributeResponseBody
	GetIkeConfig() *ModifyVpnAttachmentAttributeResponseBodyIkeConfig
	SetIpsecConfig(v *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) *ModifyVpnAttachmentAttributeResponseBody
	GetIpsecConfig() *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig
	SetLocalIpv6Subnet(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetLocalIpv6Subnet() *string
	SetLocalSubnet(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetLocalSubnet() *string
	SetName(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetName() *string
	SetNetworkType(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetNetworkType() *string
	SetRemoteIpv6Subnet(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetRemoteIpv6Subnet() *string
	SetRemoteSubnet(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetRemoteSubnet() *string
	SetRequestId(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetRequestId() *string
	SetResourceGroupId(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetResourceGroupId() *string
	SetSpec(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetSpec() *string
	SetStatus(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetStatus() *string
	SetTunnelInsideIpVersion(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetTunnelInsideIpVersion() *string
	SetTunnelOptionsSpecification(v []*ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) *ModifyVpnAttachmentAttributeResponseBody
	GetTunnelOptionsSpecification() []*ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification
	SetVcoHealthCheck(v *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) *ModifyVpnAttachmentAttributeResponseBody
	GetVcoHealthCheck() *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck
	SetVpnBgpConfig(v *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) *ModifyVpnAttachmentAttributeResponseBody
	GetVpnBgpConfig() *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig
	SetVpnConnectionId(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetVpnConnectionId() *string
	SetVpnGatewayId(v string) *ModifyVpnAttachmentAttributeResponseBody
	GetVpnGatewayId() *string
}

type ModifyVpnAttachmentAttributeResponseBody struct {
	// The instance ID of the Cloud Enterprise Network (CEN) to which the forward routing vRouter instance attached to the IPsec-VPN connection belongs.
	//
	// example:
	//
	// cen-c2r3m3zxkumoqz****
	AttachInstanceId *string `json:"AttachInstanceId,omitempty" xml:"AttachInstanceId,omitempty"`
	// The type of the resource associated with the IPsec-VPN connection. Valid values:
	//
	// - **CEN**: The IPsec-VPN connection is associated with a transit router instance.
	//
	// - **VPNGW**: The IPsec-VPN connection is associated with a VPN gateway instance.
	//
	// - **NO_ASSOCIATED**: The IPsec-VPN connection is not associated with any resource.
	//
	// example:
	//
	// CEN
	AttachType *string `json:"AttachType,omitempty" xml:"AttachType,omitempty"`
	// The timestamp when the IPsec-VPN connection was created. Unit: milliseconds.
	//
	// The timestamp follows the UNIX timestamp format, which specifies the number of milliseconds that have elapsed since January 1, 1970, 00:00:00 UTC.
	//
	// example:
	//
	// 1658201810000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The ID of the customer gateway associated with the IPsec-VPN connection.
	//
	// This parameter is returned only for IPsec-VPN connections in single-tunnel mode.
	//
	// example:
	//
	// cgw-p0w2jemrcj5u61un8****
	CustomerGatewayId *string `json:"CustomerGatewayId,omitempty" xml:"CustomerGatewayId,omitempty"`
	// The description of the IPsec-VPN connection.
	//
	// example:
	//
	// desctest
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether the configuration of the IPsec-VPN connection takes effect immediately. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// false
	EffectImmediately *bool `json:"EffectImmediately,omitempty" xml:"EffectImmediately,omitempty"`
	// Specifies whether dead peer detection (DPD) is enabled for the IPsec-VPN connection. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// This parameter is returned only for IPsec-VPN connections in single-tunnel mode.
	//
	// example:
	//
	// true
	EnableDpd *bool `json:"EnableDpd,omitempty" xml:"EnableDpd,omitempty"`
	// Specifies whether NAT traversal is enabled for the IPsec-VPN connection. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// This parameter is returned only for IPsec-VPN connections in single-tunnel mode.
	//
	// example:
	//
	// true
	EnableNatTraversal *bool `json:"EnableNatTraversal,omitempty" xml:"EnableNatTraversal,omitempty"`
	// The enabling status of BGP for the tunnel. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// This parameter is returned only for IPsec-VPN connections in dual-tunnel mode.
	//
	// example:
	//
	// false
	EnableTunnelsBgp *bool `json:"EnableTunnelsBgp,omitempty" xml:"EnableTunnelsBgp,omitempty"`
	// The configuration of Phase 1 negotiations.
	//
	// The parameters in the **IkeConfig*	- array are returned only for IPsec-VPN connections in single-tunnel mode.
	IkeConfig *ModifyVpnAttachmentAttributeResponseBodyIkeConfig `json:"IkeConfig,omitempty" xml:"IkeConfig,omitempty" type:"Struct"`
	// The configuration of Phase 2 negotiations.
	//
	// The parameters in the **IpsecConfig*	- array are returned only for IPsec-VPN connections in single-tunnel mode.
	IpsecConfig *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig `json:"IpsecConfig,omitempty" xml:"IpsecConfig,omitempty" type:"Struct"`
	// The IPv6 CIDR block on the local VPC side that needs to communicate with the peer in inner IPv6 scenarios. Separate multiple CIDR blocks with commas (,). This parameter is mutually exclusive with LocalSubnet.
	//
	// example:
	//
	// 2001:db8::/64
	LocalIpv6Subnet *string `json:"LocalIpv6Subnet,omitempty" xml:"LocalIpv6Subnet,omitempty"`
	// The CIDR block on the Alibaba Cloud side, such as the CIDR block of a VPC, that needs to communicate with the data center.
	//
	// example:
	//
	// 10.1.1.0/24,10.1.2.0/24
	LocalSubnet *string `json:"LocalSubnet,omitempty" xml:"LocalSubnet,omitempty"`
	// The name of the IPsec-VPN connection.
	//
	// example:
	//
	// nametest
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The network type of the IPsec-VPN connection. Valid values:
	//
	// - **public**: Internet.
	//
	// - **private**: Private network.
	//
	// example:
	//
	// public
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// The IPv6 CIDR block on the peer IDC side that needs to communicate with the local end in inner IPv6 scenarios. Separate multiple CIDR blocks with commas (,). This parameter is mutually exclusive with RemoteSubnet.
	//
	// example:
	//
	// 2001:db8:1::/64
	RemoteIpv6Subnet *string `json:"RemoteIpv6Subnet,omitempty" xml:"RemoteIpv6Subnet,omitempty"`
	// The CIDR block on the data center side that needs to communicate with Alibaba Cloud.
	//
	// example:
	//
	// 10.1.3.0/24,10.1.4.0/24
	RemoteSubnet *string `json:"RemoteSubnet,omitempty" xml:"RemoteSubnet,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 35822A84-867F-3936-A2E6-A4C4E3ED11C0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the resource group to which the IPsec-VPN connection belongs.
	//
	// You can call the [ListResourceGroups](https://help.aliyun.com/document_detail/158855.html) operation to query resource group information.
	//
	// example:
	//
	// rg-acfmzs372yg****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The bandwidth specification of the IPsec-VPN connection.
	//
	// In the return value, **M*	- indicates the unit **Mbps**.
	//
	// example:
	//
	// 1000M
	Spec *string `json:"Spec,omitempty" xml:"Spec,omitempty"`
	// The status of the IPsec-VPN connection. Valid values:
	//
	// - **ike_sa_not_established**: Phase 1 negotiations failed.
	//
	// - **ike_sa_established**: Phase 1 negotiations succeeded.
	//
	// - **ipsec_sa_not_established**: Phase 2 negotiations failed.
	//
	// - **ipsec_sa_established**: Phase 2 negotiations succeeded.
	//
	// example:
	//
	// ike_sa_not_established
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The inner IP protocol stack version of the tunnel. Valid values: ipv4 (default) and ipv6. This parameter cannot be modified after the connection is created.
	//
	// example:
	//
	// ipv6
	TunnelInsideIpVersion *string `json:"TunnelInsideIpVersion,omitempty" xml:"TunnelInsideIpVersion,omitempty"`
	// The tunnel configuration of the IPsec-VPN connection.
	//
	// The parameters in the **TunnelOptionsSpecification*	- array are returned only for IPsec-VPN connections in dual-tunnel mode.
	TunnelOptionsSpecification []*ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification `json:"TunnelOptionsSpecification,omitempty" xml:"TunnelOptionsSpecification,omitempty" type:"Repeated"`
	// The health check configuration of the IPsec-VPN connection.
	//
	// The parameters in the **VcoHealthCheck*	- array are returned only for IPsec-VPN connections in single-tunnel mode.
	VcoHealthCheck *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck `json:"VcoHealthCheck,omitempty" xml:"VcoHealthCheck,omitempty" type:"Struct"`
	// The BGP configuration of the IPsec-VPN connection.
	//
	// Parameters in the **VpnBgpConfig*	- array are returned only for IPsec-VPN connections in single-tunnel mode.
	VpnBgpConfig *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig `json:"VpnBgpConfig,omitempty" xml:"VpnBgpConfig,omitempty" type:"Struct"`
	// The ID of the IPsec-VPN connection.
	//
	// example:
	//
	// vco-p0w5112fgnl2ihlmf****
	VpnConnectionId *string `json:"VpnConnectionId,omitempty" xml:"VpnConnectionId,omitempty"`
	// The ID of the VPN gateway instance associated with the IPsec-VPN connection.
	//
	// **vpn-not-exist**: The IPsec-VPN connection is not associated with a VPN gateway instance.
	//
	// example:
	//
	// vpn-not-exist
	VpnGatewayId *string `json:"VpnGatewayId,omitempty" xml:"VpnGatewayId,omitempty"`
}

func (s ModifyVpnAttachmentAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetAttachInstanceId() *string {
	return s.AttachInstanceId
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetAttachType() *string {
	return s.AttachType
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetCustomerGatewayId() *string {
	return s.CustomerGatewayId
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetDescription() *string {
	return s.Description
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetEffectImmediately() *bool {
	return s.EffectImmediately
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetEnableDpd() *bool {
	return s.EnableDpd
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetEnableNatTraversal() *bool {
	return s.EnableNatTraversal
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetEnableTunnelsBgp() *bool {
	return s.EnableTunnelsBgp
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetIkeConfig() *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	return s.IkeConfig
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetIpsecConfig() *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig {
	return s.IpsecConfig
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetLocalIpv6Subnet() *string {
	return s.LocalIpv6Subnet
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetLocalSubnet() *string {
	return s.LocalSubnet
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetName() *string {
	return s.Name
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetNetworkType() *string {
	return s.NetworkType
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetRemoteIpv6Subnet() *string {
	return s.RemoteIpv6Subnet
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetRemoteSubnet() *string {
	return s.RemoteSubnet
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetSpec() *string {
	return s.Spec
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetStatus() *string {
	return s.Status
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetTunnelInsideIpVersion() *string {
	return s.TunnelInsideIpVersion
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetTunnelOptionsSpecification() []*ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	return s.TunnelOptionsSpecification
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetVcoHealthCheck() *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck {
	return s.VcoHealthCheck
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetVpnBgpConfig() *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig {
	return s.VpnBgpConfig
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetVpnConnectionId() *string {
	return s.VpnConnectionId
}

func (s *ModifyVpnAttachmentAttributeResponseBody) GetVpnGatewayId() *string {
	return s.VpnGatewayId
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetAttachInstanceId(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.AttachInstanceId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetAttachType(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.AttachType = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetCreateTime(v int64) *ModifyVpnAttachmentAttributeResponseBody {
	s.CreateTime = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetCustomerGatewayId(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.CustomerGatewayId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetDescription(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.Description = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetEffectImmediately(v bool) *ModifyVpnAttachmentAttributeResponseBody {
	s.EffectImmediately = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetEnableDpd(v bool) *ModifyVpnAttachmentAttributeResponseBody {
	s.EnableDpd = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetEnableNatTraversal(v bool) *ModifyVpnAttachmentAttributeResponseBody {
	s.EnableNatTraversal = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetEnableTunnelsBgp(v bool) *ModifyVpnAttachmentAttributeResponseBody {
	s.EnableTunnelsBgp = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetIkeConfig(v *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) *ModifyVpnAttachmentAttributeResponseBody {
	s.IkeConfig = v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetIpsecConfig(v *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) *ModifyVpnAttachmentAttributeResponseBody {
	s.IpsecConfig = v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetLocalIpv6Subnet(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.LocalIpv6Subnet = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetLocalSubnet(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.LocalSubnet = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetName(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.Name = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetNetworkType(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.NetworkType = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetRemoteIpv6Subnet(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.RemoteIpv6Subnet = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetRemoteSubnet(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.RemoteSubnet = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetRequestId(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetResourceGroupId(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetSpec(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.Spec = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetStatus(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.Status = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetTunnelInsideIpVersion(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.TunnelInsideIpVersion = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetTunnelOptionsSpecification(v []*ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) *ModifyVpnAttachmentAttributeResponseBody {
	s.TunnelOptionsSpecification = v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetVcoHealthCheck(v *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) *ModifyVpnAttachmentAttributeResponseBody {
	s.VcoHealthCheck = v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetVpnBgpConfig(v *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) *ModifyVpnAttachmentAttributeResponseBody {
	s.VpnBgpConfig = v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetVpnConnectionId(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.VpnConnectionId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) SetVpnGatewayId(v string) *ModifyVpnAttachmentAttributeResponseBody {
	s.VpnGatewayId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBody) Validate() error {
	if s.IkeConfig != nil {
		if err := s.IkeConfig.Validate(); err != nil {
			return err
		}
	}
	if s.IpsecConfig != nil {
		if err := s.IpsecConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TunnelOptionsSpecification != nil {
		for _, item := range s.TunnelOptionsSpecification {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.VcoHealthCheck != nil {
		if err := s.VcoHealthCheck.Validate(); err != nil {
			return err
		}
	}
	if s.VpnBgpConfig != nil {
		if err := s.VpnBgpConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModifyVpnAttachmentAttributeResponseBodyIkeConfig struct {
	// The authentication algorithm used in Phase 1 negotiations.
	//
	// example:
	//
	// sha1
	IkeAuthAlg *string `json:"IkeAuthAlg,omitempty" xml:"IkeAuthAlg,omitempty"`
	// The encryption algorithm used in Phase 1 negotiations.
	//
	// example:
	//
	// aes
	IkeEncAlg *string `json:"IkeEncAlg,omitempty" xml:"IkeEncAlg,omitempty"`
	// The lifetime of the security association (SA) established in Phase 1 negotiations. Unit: seconds.
	//
	// example:
	//
	// 86400
	IkeLifetime *int64 `json:"IkeLifetime,omitempty" xml:"IkeLifetime,omitempty"`
	// The Internet Key Exchange (IKE) negotiation mode. Valid values:
	//
	// - **main**: Main mode. This mode provides high security during negotiations.
	//
	// - **aggressive**: Aggressive mode. This mode accelerates negotiations and provides a higher success rate.
	//
	// example:
	//
	// main
	IkeMode *string `json:"IkeMode,omitempty" xml:"IkeMode,omitempty"`
	// The Diffie-Hellman key exchange algorithm used in Phase 1 negotiations.
	//
	// example:
	//
	// group2
	IkePfs *string `json:"IkePfs,omitempty" xml:"IkePfs,omitempty"`
	// The IKE protocol version. Valid values:
	//
	// - **ikev1**
	//
	// - **ikev2**
	//
	// Compared with IKEv1, IKEv2 simplifies the SA negotiation process and provides better support for multi-CIDR block scenarios.
	//
	// example:
	//
	// ikev1
	IkeVersion *string `json:"IkeVersion,omitempty" xml:"IkeVersion,omitempty"`
	// The identifier of the Alibaba Cloud side of the IPsec-VPN connection.
	//
	// example:
	//
	// 47.XX.XX.1
	LocalId *string `json:"LocalId,omitempty" xml:"LocalId,omitempty"`
	// The pre-shared key used for authentication between the Alibaba Cloud side of the IPsec-VPN connection and the data center.
	//
	// > The pre-shared key on the IPsec-VPN connection side must be the same as the authentication key on the data center side. Otherwise, the connection between the data center and the VPN gateway cannot be established.
	//
	// example:
	//
	// 1234***
	Psk *string `json:"Psk,omitempty" xml:"Psk,omitempty"`
	// The identifier of the data center side of the IPsec-VPN connection.
	//
	// example:
	//
	// 47.XX.XX.2
	RemoteId *string `json:"RemoteId,omitempty" xml:"RemoteId,omitempty"`
}

func (s ModifyVpnAttachmentAttributeResponseBodyIkeConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetIkeAuthAlg() *string {
	return s.IkeAuthAlg
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetIkeEncAlg() *string {
	return s.IkeEncAlg
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetIkeLifetime() *int64 {
	return s.IkeLifetime
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetIkeMode() *string {
	return s.IkeMode
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetIkePfs() *string {
	return s.IkePfs
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetIkeVersion() *string {
	return s.IkeVersion
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetLocalId() *string {
	return s.LocalId
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetPsk() *string {
	return s.Psk
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) GetRemoteId() *string {
	return s.RemoteId
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetIkeAuthAlg(v string) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.IkeAuthAlg = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetIkeEncAlg(v string) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.IkeEncAlg = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetIkeLifetime(v int64) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.IkeLifetime = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetIkeMode(v string) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.IkeMode = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetIkePfs(v string) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.IkePfs = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetIkeVersion(v string) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.IkeVersion = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetLocalId(v string) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.LocalId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetPsk(v string) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.Psk = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) SetRemoteId(v string) *ModifyVpnAttachmentAttributeResponseBodyIkeConfig {
	s.RemoteId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIkeConfig) Validate() error {
	return dara.Validate(s)
}

type ModifyVpnAttachmentAttributeResponseBodyIpsecConfig struct {
	// The authentication algorithm used in Phase 2 negotiations.
	//
	// example:
	//
	// md5
	IpsecAuthAlg *string `json:"IpsecAuthAlg,omitempty" xml:"IpsecAuthAlg,omitempty"`
	// The encryption algorithm used in Phase 2 negotiations.
	//
	// example:
	//
	// aes
	IpsecEncAlg *string `json:"IpsecEncAlg,omitempty" xml:"IpsecEncAlg,omitempty"`
	// The lifetime of the SA established in Phase 2 negotiations. Unit: seconds.
	//
	// example:
	//
	// 86400
	IpsecLifetime *int64 `json:"IpsecLifetime,omitempty" xml:"IpsecLifetime,omitempty"`
	// The Diffie-Hellman key exchange algorithm used in Phase 2 negotiations.
	//
	// example:
	//
	// group2
	IpsecPfs *string `json:"IpsecPfs,omitempty" xml:"IpsecPfs,omitempty"`
}

func (s ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) GetIpsecAuthAlg() *string {
	return s.IpsecAuthAlg
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) GetIpsecEncAlg() *string {
	return s.IpsecEncAlg
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) GetIpsecLifetime() *int64 {
	return s.IpsecLifetime
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) GetIpsecPfs() *string {
	return s.IpsecPfs
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) SetIpsecAuthAlg(v string) *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig {
	s.IpsecAuthAlg = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) SetIpsecEncAlg(v string) *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig {
	s.IpsecEncAlg = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) SetIpsecLifetime(v int64) *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig {
	s.IpsecLifetime = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) SetIpsecPfs(v string) *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig {
	s.IpsecPfs = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyIpsecConfig) Validate() error {
	return dara.Validate(s)
}

type ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification struct {
	// The ID of the customer gateway associated with the tunnel.
	//
	// example:
	//
	// cgw-p0w2jemrcj5u61un8****
	CustomerGatewayId *string `json:"CustomerGatewayId,omitempty" xml:"CustomerGatewayId,omitempty"`
	// Specifies whether DPD is enabled for the tunnel. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// true
	EnableDpd *bool `json:"EnableDpd,omitempty" xml:"EnableDpd,omitempty"`
	// Specifies whether NAT traversal is enabled for the tunnel. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// true
	EnableNatTraversal *bool `json:"EnableNatTraversal,omitempty" xml:"EnableNatTraversal,omitempty"`
	// The IP address of the gateway on the Alibaba Cloud side of the tunnel.
	//
	// example:
	//
	// 47.XX.XX.66
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The role of the tunnel. Valid values:
	//
	// - **master**: The tunnel is the primary tunnel.
	//
	// - **slave**: The tunnel is the secondary tunnel.
	//
	// example:
	//
	// master
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// The state of the tunnel. Valid values:
	//
	// - **active**: Normal.
	//
	// - **updating**: Updating.
	//
	// - **deleting**: Deleting.
	//
	// example:
	//
	// active
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The BGP configuration of the tunnel.
	TunnelBgpConfig *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig `json:"TunnelBgpConfig,omitempty" xml:"TunnelBgpConfig,omitempty" type:"Struct"`
	// The ID of the tunnel.
	//
	// example:
	//
	// tun-0jod7plwf2a0o9lvu****
	TunnelId *string `json:"TunnelId,omitempty" xml:"TunnelId,omitempty"`
	// The configuration of Phase 1 negotiations.
	TunnelIkeConfig *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig `json:"TunnelIkeConfig,omitempty" xml:"TunnelIkeConfig,omitempty" type:"Struct"`
	// The creation sequence of the tunnel.
	//
	// - **1**: the first tunnel.
	//
	// - **2**: the second tunnel.
	//
	// example:
	//
	// 1
	TunnelIndex *int32 `json:"TunnelIndex,omitempty" xml:"TunnelIndex,omitempty"`
	// The configuration of Phase 2 negotiations.
	TunnelIpsecConfig *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig `json:"TunnelIpsecConfig,omitempty" xml:"TunnelIpsecConfig,omitempty" type:"Struct"`
}

func (s ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetCustomerGatewayId() *string {
	return s.CustomerGatewayId
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetEnableDpd() *bool {
	return s.EnableDpd
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetEnableNatTraversal() *bool {
	return s.EnableNatTraversal
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetInternetIp() *string {
	return s.InternetIp
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetRole() *string {
	return s.Role
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetState() *string {
	return s.State
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetTunnelBgpConfig() *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	return s.TunnelBgpConfig
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetTunnelId() *string {
	return s.TunnelId
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetTunnelIkeConfig() *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	return s.TunnelIkeConfig
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetTunnelIndex() *int32 {
	return s.TunnelIndex
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) GetTunnelIpsecConfig() *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig {
	return s.TunnelIpsecConfig
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetCustomerGatewayId(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.CustomerGatewayId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetEnableDpd(v bool) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.EnableDpd = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetEnableNatTraversal(v bool) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.EnableNatTraversal = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetInternetIp(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.InternetIp = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetRole(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.Role = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetState(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.State = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetTunnelBgpConfig(v *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.TunnelBgpConfig = v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetTunnelId(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.TunnelId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetTunnelIkeConfig(v *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.TunnelIkeConfig = v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetTunnelIndex(v int32) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.TunnelIndex = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) SetTunnelIpsecConfig(v *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification {
	s.TunnelIpsecConfig = v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecification) Validate() error {
	if s.TunnelBgpConfig != nil {
		if err := s.TunnelBgpConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TunnelIkeConfig != nil {
		if err := s.TunnelIkeConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TunnelIpsecConfig != nil {
		if err := s.TunnelIpsecConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig struct {
	// The autonomous system number (ASN) on the Alibaba Cloud side of the tunnel.
	//
	// example:
	//
	// 65530
	LocalAsn *int64 `json:"LocalAsn,omitempty" xml:"LocalAsn,omitempty"`
	// The BGP IP address on the Alibaba Cloud side of the tunnel.
	//
	// example:
	//
	// 169.254.10.1
	LocalBgpIp *string `json:"LocalBgpIp,omitempty" xml:"LocalBgpIp,omitempty"`
	// The local BGP IPv6 address. It must be within the TunnelIpv6Cidr block.
	//
	// example:
	//
	// fd04::1/126
	LocalBgpIpv6 *string `json:"LocalBgpIpv6,omitempty" xml:"LocalBgpIpv6,omitempty"`
	// The autonomous system number on the peer side of the tunnel.
	//
	// example:
	//
	// 65531
	PeerAsn *int64 `json:"PeerAsn,omitempty" xml:"PeerAsn,omitempty"`
	// The BGP IP address on the peer side of the tunnel.
	//
	// example:
	//
	// 169.254.10.2
	PeerBgpIp *string `json:"PeerBgpIp,omitempty" xml:"PeerBgpIp,omitempty"`
	// The peer BGP IPv6 address. It must be within the TunnelIpv6Cidr block.
	//
	// example:
	//
	// fd04::2/126
	PeerBgpIpv6 *string `json:"PeerBgpIpv6,omitempty" xml:"PeerBgpIpv6,omitempty"`
	// The BGP CIDR block of the tunnel.
	//
	// example:
	//
	// 169.254.10.0/30
	TunnelCidr *string `json:"TunnelCidr,omitempty" xml:"TunnelCidr,omitempty"`
	// The inner IPv6 CIDR block of the BGP tunnel. It must be a /126 subnet within the fd00::/8 range.
	//
	// example:
	//
	// fd04::/126
	TunnelIpv6Cidr *string `json:"TunnelIpv6Cidr,omitempty" xml:"TunnelIpv6Cidr,omitempty"`
}

func (s ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GetLocalAsn() *int64 {
	return s.LocalAsn
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GetLocalBgpIp() *string {
	return s.LocalBgpIp
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GetLocalBgpIpv6() *string {
	return s.LocalBgpIpv6
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GetPeerAsn() *int64 {
	return s.PeerAsn
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GetPeerBgpIp() *string {
	return s.PeerBgpIp
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GetPeerBgpIpv6() *string {
	return s.PeerBgpIpv6
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GetTunnelCidr() *string {
	return s.TunnelCidr
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) GetTunnelIpv6Cidr() *string {
	return s.TunnelIpv6Cidr
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) SetLocalAsn(v int64) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	s.LocalAsn = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) SetLocalBgpIp(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	s.LocalBgpIp = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) SetLocalBgpIpv6(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	s.LocalBgpIpv6 = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) SetPeerAsn(v int64) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	s.PeerAsn = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) SetPeerBgpIp(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	s.PeerBgpIp = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) SetPeerBgpIpv6(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	s.PeerBgpIpv6 = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) SetTunnelCidr(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	s.TunnelCidr = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) SetTunnelIpv6Cidr(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig {
	s.TunnelIpv6Cidr = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelBgpConfig) Validate() error {
	return dara.Validate(s)
}

type ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig struct {
	// The IKE authentication algorithm.
	//
	// example:
	//
	// sha1
	IkeAuthAlg *string `json:"IkeAuthAlg,omitempty" xml:"IkeAuthAlg,omitempty"`
	// The IKE encryption algorithm.
	//
	// example:
	//
	// aes
	IkeEncAlg *string `json:"IkeEncAlg,omitempty" xml:"IkeEncAlg,omitempty"`
	// The IKE lifetime. Unit: seconds.
	//
	// example:
	//
	// 86400
	IkeLifetime *int64 `json:"IkeLifetime,omitempty" xml:"IkeLifetime,omitempty"`
	// The IKE negotiation mode. Valid values:
	//
	// - **main**: Main mode. This mode provides high security during negotiations.
	//
	// - **aggressive**: Aggressive mode. This mode accelerates negotiations and provides a higher success rate.
	//
	// example:
	//
	// main
	IkeMode *string `json:"IkeMode,omitempty" xml:"IkeMode,omitempty"`
	// The IKE Diffie-Hellman (DH) group.
	//
	// example:
	//
	// group2
	IkePfs *string `json:"IkePfs,omitempty" xml:"IkePfs,omitempty"`
	// The IKE protocol version.
	//
	// example:
	//
	// ikev2
	IkeVersion *string `json:"IkeVersion,omitempty" xml:"IkeVersion,omitempty"`
	// The identifier on the Alibaba Cloud side of the tunnel.
	//
	// example:
	//
	// 47.XX.XX.1
	LocalId *string `json:"LocalId,omitempty" xml:"LocalId,omitempty"`
	// The pre-shared key.
	//
	// example:
	//
	// 123456****
	Psk *string `json:"Psk,omitempty" xml:"Psk,omitempty"`
	// The identifier on the peer side of the tunnel.
	//
	// example:
	//
	// 47.XX.XX.2
	RemoteId *string `json:"RemoteId,omitempty" xml:"RemoteId,omitempty"`
}

func (s ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetIkeAuthAlg() *string {
	return s.IkeAuthAlg
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetIkeEncAlg() *string {
	return s.IkeEncAlg
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetIkeLifetime() *int64 {
	return s.IkeLifetime
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetIkeMode() *string {
	return s.IkeMode
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetIkePfs() *string {
	return s.IkePfs
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetIkeVersion() *string {
	return s.IkeVersion
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetLocalId() *string {
	return s.LocalId
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetPsk() *string {
	return s.Psk
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) GetRemoteId() *string {
	return s.RemoteId
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetIkeAuthAlg(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeAuthAlg = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetIkeEncAlg(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeEncAlg = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetIkeLifetime(v int64) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeLifetime = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetIkeMode(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeMode = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetIkePfs(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkePfs = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetIkeVersion(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeVersion = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetLocalId(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.LocalId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetPsk(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.Psk = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) SetRemoteId(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig {
	s.RemoteId = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIkeConfig) Validate() error {
	return dara.Validate(s)
}

type ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig struct {
	// The IPsec authentication algorithm.
	//
	// example:
	//
	// sha1
	IpsecAuthAlg *string `json:"IpsecAuthAlg,omitempty" xml:"IpsecAuthAlg,omitempty"`
	// The IPsec encryption algorithm.
	//
	// example:
	//
	// aes
	IpsecEncAlg *string `json:"IpsecEncAlg,omitempty" xml:"IpsecEncAlg,omitempty"`
	// The IPsec lifetime. Unit: seconds.
	//
	// example:
	//
	// 86400
	IpsecLifetime *int64 `json:"IpsecLifetime,omitempty" xml:"IpsecLifetime,omitempty"`
	// The IPsec DH group.
	//
	// example:
	//
	// group2
	IpsecPfs *string `json:"IpsecPfs,omitempty" xml:"IpsecPfs,omitempty"`
}

func (s ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) GetIpsecAuthAlg() *string {
	return s.IpsecAuthAlg
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) GetIpsecEncAlg() *string {
	return s.IpsecEncAlg
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) GetIpsecLifetime() *int64 {
	return s.IpsecLifetime
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) GetIpsecPfs() *string {
	return s.IpsecPfs
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) SetIpsecAuthAlg(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig {
	s.IpsecAuthAlg = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) SetIpsecEncAlg(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig {
	s.IpsecEncAlg = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) SetIpsecLifetime(v int64) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig {
	s.IpsecLifetime = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) SetIpsecPfs(v string) *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig {
	s.IpsecPfs = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyTunnelOptionsSpecificationTunnelIpsecConfig) Validate() error {
	return dara.Validate(s)
}

type ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck struct {
	// The destination IP address for health checks.
	//
	// example:
	//
	// 192.168.1.1
	Dip *string `json:"Dip,omitempty" xml:"Dip,omitempty"`
	// Specifies whether the health check feature is enabled for the IPsec-VPN connection. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// true
	Enable *string `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The retry interval for health checks. Unit: seconds.
	//
	// example:
	//
	// 3
	Interval *int32 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// Specifies whether to revoke published routes when a health check fails.
	//
	// - **revoke_route**: Revokes the published routes.
	//
	// - **reserve_route**: Retains the published routes.
	//
	// example:
	//
	// revoke_route
	Policy *string `json:"Policy,omitempty" xml:"Policy,omitempty"`
	// The number of health check retries.
	//
	// example:
	//
	// 3
	Retry *int32 `json:"Retry,omitempty" xml:"Retry,omitempty"`
	// The source IP address for health checks.
	//
	// example:
	//
	// 10.1.1.1
	Sip *string `json:"Sip,omitempty" xml:"Sip,omitempty"`
}

func (s ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) GetDip() *string {
	return s.Dip
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) GetEnable() *string {
	return s.Enable
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) GetInterval() *int32 {
	return s.Interval
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) GetPolicy() *string {
	return s.Policy
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) GetRetry() *int32 {
	return s.Retry
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) GetSip() *string {
	return s.Sip
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) SetDip(v string) *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck {
	s.Dip = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) SetEnable(v string) *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck {
	s.Enable = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) SetInterval(v int32) *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck {
	s.Interval = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) SetPolicy(v string) *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck {
	s.Policy = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) SetRetry(v int32) *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck {
	s.Retry = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) SetSip(v string) *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck {
	s.Sip = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVcoHealthCheck) Validate() error {
	return dara.Validate(s)
}

type ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig struct {
	// Specifies whether BGP is enabled for the IPsec-VPN connection.
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// true
	EnableBgp *string `json:"EnableBgp,omitempty" xml:"EnableBgp,omitempty"`
	// The autonomous system number (ASN) on the Alibaba Cloud side.
	//
	// example:
	//
	// 45104
	LocalAsn *int64 `json:"LocalAsn,omitempty" xml:"LocalAsn,omitempty"`
	// The BGP IP address on the Alibaba Cloud side.
	//
	// example:
	//
	// 169.254.11.1
	LocalBgpIp *string `json:"LocalBgpIp,omitempty" xml:"LocalBgpIp,omitempty"`
	// The autonomous system number (ASN) on the data center side.
	//
	// example:
	//
	// 65535
	PeerAsn *int64 `json:"PeerAsn,omitempty" xml:"PeerAsn,omitempty"`
	// The BGP IP address on the data center side.
	//
	// example:
	//
	// 169.254.11.2
	PeerBgpIp *string `json:"PeerBgpIp,omitempty" xml:"PeerBgpIp,omitempty"`
	// The BGP negotiation status.
	//
	// - **success**: Normal.
	//
	// - **false**: Abnormal.
	//
	// example:
	//
	// false
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The CIDR block of the IPsec tunnel.
	//
	// example:
	//
	// 169.254.11.0/30
	TunnelCidr *string `json:"TunnelCidr,omitempty" xml:"TunnelCidr,omitempty"`
}

func (s ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) GoString() string {
	return s.String()
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) GetEnableBgp() *string {
	return s.EnableBgp
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) GetLocalAsn() *int64 {
	return s.LocalAsn
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) GetLocalBgpIp() *string {
	return s.LocalBgpIp
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) GetPeerAsn() *int64 {
	return s.PeerAsn
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) GetPeerBgpIp() *string {
	return s.PeerBgpIp
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) GetStatus() *string {
	return s.Status
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) GetTunnelCidr() *string {
	return s.TunnelCidr
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) SetEnableBgp(v string) *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig {
	s.EnableBgp = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) SetLocalAsn(v int64) *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig {
	s.LocalAsn = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) SetLocalBgpIp(v string) *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig {
	s.LocalBgpIp = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) SetPeerAsn(v int64) *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig {
	s.PeerAsn = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) SetPeerBgpIp(v string) *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig {
	s.PeerBgpIp = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) SetStatus(v string) *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig {
	s.Status = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) SetTunnelCidr(v string) *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig {
	s.TunnelCidr = &v
	return s
}

func (s *ModifyVpnAttachmentAttributeResponseBodyVpnBgpConfig) Validate() error {
	return dara.Validate(s)
}
