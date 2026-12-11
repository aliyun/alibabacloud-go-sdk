// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpnAttachmentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoConfigRoute(v bool) *CreateVpnAttachmentRequest
	GetAutoConfigRoute() *bool
	SetBgpConfig(v string) *CreateVpnAttachmentRequest
	GetBgpConfig() *string
	SetClientToken(v string) *CreateVpnAttachmentRequest
	GetClientToken() *string
	SetCustomerGatewayId(v string) *CreateVpnAttachmentRequest
	GetCustomerGatewayId() *string
	SetDryRun(v bool) *CreateVpnAttachmentRequest
	GetDryRun() *bool
	SetEffectImmediately(v bool) *CreateVpnAttachmentRequest
	GetEffectImmediately() *bool
	SetEnableDpd(v bool) *CreateVpnAttachmentRequest
	GetEnableDpd() *bool
	SetEnableNatTraversal(v bool) *CreateVpnAttachmentRequest
	GetEnableNatTraversal() *bool
	SetEnableTunnelsBgp(v bool) *CreateVpnAttachmentRequest
	GetEnableTunnelsBgp() *bool
	SetHealthCheckConfig(v string) *CreateVpnAttachmentRequest
	GetHealthCheckConfig() *string
	SetIkeConfig(v string) *CreateVpnAttachmentRequest
	GetIkeConfig() *string
	SetIpsecConfig(v string) *CreateVpnAttachmentRequest
	GetIpsecConfig() *string
	SetLocalIpv6Subnet(v string) *CreateVpnAttachmentRequest
	GetLocalIpv6Subnet() *string
	SetLocalSubnet(v string) *CreateVpnAttachmentRequest
	GetLocalSubnet() *string
	SetName(v string) *CreateVpnAttachmentRequest
	GetName() *string
	SetNetworkType(v string) *CreateVpnAttachmentRequest
	GetNetworkType() *string
	SetOwnerAccount(v string) *CreateVpnAttachmentRequest
	GetOwnerAccount() *string
	SetRegionId(v string) *CreateVpnAttachmentRequest
	GetRegionId() *string
	SetRemoteCaCert(v string) *CreateVpnAttachmentRequest
	GetRemoteCaCert() *string
	SetRemoteIpv6Subnet(v string) *CreateVpnAttachmentRequest
	GetRemoteIpv6Subnet() *string
	SetRemoteSubnet(v string) *CreateVpnAttachmentRequest
	GetRemoteSubnet() *string
	SetResourceGroupId(v string) *CreateVpnAttachmentRequest
	GetResourceGroupId() *string
	SetResourceOwnerAccount(v string) *CreateVpnAttachmentRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateVpnAttachmentRequest
	GetResourceOwnerId() *int64
	SetTags(v []*CreateVpnAttachmentRequestTags) *CreateVpnAttachmentRequest
	GetTags() []*CreateVpnAttachmentRequestTags
	SetTunnelBandwidth(v string) *CreateVpnAttachmentRequest
	GetTunnelBandwidth() *string
	SetTunnelInsideIpVersion(v string) *CreateVpnAttachmentRequest
	GetTunnelInsideIpVersion() *string
	SetTunnelOptionsSpecification(v []*CreateVpnAttachmentRequestTunnelOptionsSpecification) *CreateVpnAttachmentRequest
	GetTunnelOptionsSpecification() []*CreateVpnAttachmentRequestTunnelOptionsSpecification
}

type CreateVpnAttachmentRequest struct {
	// Specifies whether to automatically configure routes. Valid values:
	//
	// - **true*	- (default): Automatically configures routes.
	//
	// - **false**: Does not automatically configure routes.
	//
	// example:
	//
	// true
	AutoConfigRoute *bool `json:"AutoConfigRoute,omitempty" xml:"AutoConfigRoute,omitempty"`
	// You can configure this parameter when you create an IPsec-VPN connection in the single-tunnel pattern.
	//
	// The BGP configurations:
	//
	// - **BgpConfig.EnableBgp**: Specifies whether to enable the BGP feature. Valid values: **true*	- and **false*	- (default).
	//
	// - **BgpConfig.LocalAsn**: The autonomous system number on the Alibaba Cloud side. Valid values: **1*	- to **4294967295**. Default value: **45104**.
	//
	//     You can enter the autonomous system number in the two-byte format: first 16 bits.second 16 bits. Each part is entered in decimal format.
	//
	//     For example, if you enter 123.456, the autonomous system number is calculated as follows: 123 × 65536 + 456 = 8061384.
	//
	// - **BgpConfig.TunnelCidr**: The CIDR block of the IPsec tunnel. The CIDR block must be a subnet within the 169.254.0.0/16 range with a mask length of 30. It cannot be 169.254.0.0/30, 169.254.1.0/30, 169.254.2.0/30, 169.254.3.0/30, 169.254.4.0/30, 169.254.5.0/30, 169.254.6.0/30, or 169.254.169.252/30.
	//
	// - **LocalBgpIp**: The BGP IP address on the Alibaba Cloud side. This IP address must be within the CIDR block of the IPsec tunnel.
	//
	// > - Before you add BGP configurations, we recommend that you understand the working mechanism and limits of the BGP dynamic route feature. For more information, see [Configure BGP dynamic routing](https://help.aliyun.com/document_detail/445767.html).
	//
	// > - We recommend that you use a private autonomous system number to establish a BGP connection with Alibaba Cloud. For the range of private autonomous system numbers, refer to relevant documentation.
	//
	// example:
	//
	// {"EnableBgp":"true","LocalAsn":"45104","TunnelCidr":"169.254.11.0/30","LocalBgpIp":"169.254.11.1"}
	BgpConfig *string `json:"BgpConfig,omitempty" xml:"BgpConfig,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-4266****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the customer gateway.
	//
	// > This parameter is required only when you create an IPsec-VPN connection in single-tunnel mode.
	//
	// example:
	//
	// cgw-p0w2jemrcj5u61un8****
	CustomerGatewayId *string `json:"CustomerGatewayId,omitempty" xml:"CustomerGatewayId,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: Prechecks the request without creating the IPsec-VPN connection. The system checks whether required parameters are specified, the request format, and service limits. If the request fails the precheck, the corresponding error is returned. If the request passes the precheck, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): Sends the request. If the request passes the precheck, the IPsec-VPN connection is created.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether the configurations of the IPsec-VPN connection take effect immediately. Valid values:
	//
	// - **true**: Yes. The system immediately initiates IPsec negotiations after the configurations are completed.
	//
	// - **false*	- (default): No. The system initiates IPsec negotiations only when traffic is detected.
	//
	// example:
	//
	// false
	EffectImmediately *bool `json:"EffectImmediately,omitempty" xml:"EffectImmediately,omitempty"`
	// You can configure this parameter when you create an IPsec-VPN connection in single-tunnel mode.
	//
	// Specifies whether to enable dead peer detection (DPD). Valid values:
	//
	// - **true*	- (default): Enables DPD. The initiator of the IPsec-VPN connection sends DPD packets to check whether the peer is alive. If no response is received within the specified time, the peer is considered disconnected. The IPsec-VPN connection deletes the ISAKMP SA and the corresponding IPsec SA, and the secure tunnel is also deleted.
	//
	// - **false**: Disables DPD. The initiator of the IPsec-VPN connection does not send DPD packets.
	//
	// example:
	//
	// true
	EnableDpd *bool `json:"EnableDpd,omitempty" xml:"EnableDpd,omitempty"`
	// You can configure this parameter when you create an IPsec-VPN connection in single-tunnel mode.
	//
	// Specifies whether to enable NAT traversal. Valid values:
	//
	// - **true*	- (default): Enables NAT traversal. After NAT traversal is enabled, the verification of UDP port numbers is skipped during IKE negotiations, and NAT gateway devices in the VPN tunnel can be discovered.
	//
	// - **false**: Disables NAT traversal.
	//
	// example:
	//
	// true
	EnableNatTraversal *bool `json:"EnableNatTraversal,omitempty" xml:"EnableNatTraversal,omitempty"`
	// You can configure this parameter when you create an IPsec-VPN connection in the dual-tunnel pattern.
	//
	// Specifies whether to enable the BGP feature for the tunnel. Valid values: **true*	- and **false*	- (default).
	//
	// > Before you add BGP configurations, we recommend that you understand the working mechanism and limits of the BGP dynamic route feature. For more information, see [Configure BGP dynamic routing](https://help.aliyun.com/document_detail/445767.html).
	//
	// example:
	//
	// false
	EnableTunnelsBgp *bool `json:"EnableTunnelsBgp,omitempty" xml:"EnableTunnelsBgp,omitempty"`
	// You can configure this parameter when you create an IPsec-VPN connection in single-tunnel mode.
	//
	// The health check configurations:
	//
	// - **HealthCheckConfig.enable**: Specifies whether to enable health checks. Valid values: **true*	- and **false*	- (default).
	//
	// - **HealthCheckConfig.dip**: The destination IP address for health checks. Enter the IP address of the data center that can be accessed from the VPC over the IPsec-VPN connection.
	//
	// - **HealthCheckConfig.sip**: The source IP address for health checks. Enter the IP address of the VPC that can be accessed from the data center over the IPsec-VPN connection.
	//
	// - **HealthCheckConfig.interval**: The retry interval for health checks. Unit: seconds. Default value: **3**.
	//
	// - **HealthCheckConfig.retry**: The maximum number of health check retries. Default value: **3**.
	//
	// - **HealthCheckConfig.Policy**: Specifies whether to revoke the published routes when a health check fails. Valid values:
	//
	//      - **revoke_route*	- (default): Revokes the published routes.
	//
	//      - **reserve_route**: Does not revoke the published routes.
	//
	// example:
	//
	// {"enable":"true","dip":"192.168.1.1","sip":"10.1.1.1","interval":"3","retry":"3","Policy": "revoke_route"}
	HealthCheckConfig *string `json:"HealthCheckConfig,omitempty" xml:"HealthCheckConfig,omitempty"`
	// You can configure this parameter when you create an IPsec-VPN connection in single-tunnel mode.
	//
	// The configurations for Phase 1 negotiations:
	//
	//
	//
	// - **IkeConfig.Psk**: The pre-shared key used for authentication between the VPN gateway and the data center.
	//
	//     - The key must be 1 to 100 characters in length and can contain digits, uppercase and lowercase letters, and the following special characters: ```~!`@#$%^&*()_-+={}[]|;:\",.<>/?``` It cannot contain spaces.
	//
	//     - If you do not specify a pre-shared key, the system randomly generates a string as the pre-shared key. You can call the [DescribeVpnConnection](https://help.aliyun.com/document_detail/2526951.html) operation to query the automatically generated pre-shared key.
	//
	//     > The pre-shared key of the IPsec-VPN connection must be the same as the authentication key of the data center. Otherwise, the connection between the data center and the VPN gateway cannot be established.
	//
	// - **IkeConfig.IkeVersion**: The version of the IKE protocol. Valid values: **ikev1*	- and **ikev2**. Default value: **ikev1**.
	//
	// - **IkeConfig.IkeMode**: The negotiation mode. Valid values: **main*	- and **aggressive**. Default value: **main**.
	//
	// - **IkeConfig.IkeEncAlg**: The encryption algorithm for Phase 1 negotiations. Valid values: **aes**, **aes192**, **aes256**, **des**, and **3des**. Default value: **aes**.
	//
	// - **IkeConfig.IkeAuthAlg**: The authentication algorithm for Phase 1 negotiations. Valid values: **md5**, **sha1**, **sha256**, **sha384**, and **sha512**. Default value: **md5**.
	//
	// - **IkeConfig.IkePfs**: The Diffie-Hellman key exchange algorithm used in Phase 1 negotiations. Valid values: **group1**, **group2**, **group5**, and **group14**. Default value: **group2**.
	//
	// - **IkeConfig.IkeLifetime**: The lifecycle of the SA negotiated in Phase 1. Unit: seconds. Valid values: **0*	- to **86400**. Default value: **86400**.
	//
	// - **IkeConfig.LocalId**: The identifier of the IPsec-VPN connection on the Alibaba Cloud side. It can be up to 100 characters in length and cannot contain spaces. Default value: empty.
	//
	// - **IkeConfig.RemoteId**: The identifier of the IPsec-VPN connection on the data center side. It can be up to 100 characters in length and cannot contain spaces. Default value: the IP address of the customer gateway.
	//
	// example:
	//
	// {"Psk":"1234****","IkeVersion":"ikev1","IkeMode":"main","IkeEncAlg":"aes","IkeAuthAlg":"sha1","IkePfs":"group2","IkeLifetime":86400,"LocalId":"47.XX.XX.1","RemoteId":"47.XX.XX.2"}
	IkeConfig *string `json:"IkeConfig,omitempty" xml:"IkeConfig,omitempty"`
	// You can configure this parameter when you create an IPsec-VPN connection in single-tunnel mode.
	//
	// The configurations for Phase 2 negotiations:
	//
	// - **IpsecConfig.IpsecEncAlg**: The encryption algorithm for Phase 2 negotiations. Valid values: **aes**, **aes192**, **aes256**, **des**, and **3des**. Default value: **aes**.
	//
	// - **IpsecConfig.IpsecAuthAlg**: The authentication algorithm for Phase 2 negotiations. Valid values: **md5**, **sha1**, **sha256**, **sha384**, and **sha512**. Default value: **md5**.
	//
	// - **IpsecConfig.IpsecPfs**: The Diffie-Hellman key exchange algorithm used in Phase 2 negotiations. Valid values: **disabled**, **group1**, **group2**, **group5**, and **group14**. Default value: **group2**.
	//
	// - **IpsecConfig.IpsecLifetime**: The lifecycle of the SA negotiated in Phase 2. Unit: seconds. Valid values: **0*	- to **86400**. Default value: **86400**.
	//
	// example:
	//
	// {"IpsecEncAlg":"aes","IpsecAuthAlg":"sha1","IpsecPfs":"group2","IpsecLifetime":86400}
	IpsecConfig *string `json:"IpsecConfig,omitempty" xml:"IpsecConfig,omitempty"`
	// The IPv6 CIDR blocks on the local VPC side that need to communicate with the peer in inner IPv6 scenarios. Separate multiple CIDR blocks with commas (,). This parameter is mutually exclusive with LocalSubnet.
	//
	// example:
	//
	// 2001:db8::/64
	LocalIpv6Subnet *string `json:"LocalIpv6Subnet,omitempty" xml:"LocalIpv6Subnet,omitempty"`
	// The CIDR block on the VPC side that needs to communicate with the data center. This parameter is used for Phase 2 negotiations.
	//
	// Separate multiple CIDR blocks with commas (,). Example: 192.168.1.0/24,192.168.2.0/24.
	//
	// Routing modes of IPsec-VPN connections:
	//
	// - If both **LocalSubnet*	- and **RemoteSubnet*	- are set to 0.0.0.0/0, the destination routing mode is used.
	//
	// - If both **LocalSubnet*	- and **RemoteSubnet*	- are set to specific CIDR blocks, the traffic selector routing mode is used.
	//
	// example:
	//
	// 10.1.1.0/24,10.1.2.0/24
	LocalSubnet *string `json:"LocalSubnet,omitempty" xml:"LocalSubnet,omitempty"`
	// The name of the IPsec-VPN connection.
	//
	// The name must be 1 to 100 characters in length, and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// nametest
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The network type of the IPsec-VPN connection. Valid values:
	//
	// - **public*	- (default): Internet. The IPsec-VPN connection establishes an encrypted communication channel over the Internet.
	//
	// - **private**: Private network. The IPsec-VPN connection establishes an encrypted communication channel over a private network.
	//
	// example:
	//
	// public
	NetworkType  *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	// The region ID of the IPsec-VPN connection.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to query the most recent region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The CA certificate of the peer.
	//
	// > This parameter does not take effect at the moment.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE----- MIIB7zCCAZW***	- -----END CERTIFICATE-----
	RemoteCaCert *string `json:"RemoteCaCert,omitempty" xml:"RemoteCaCert,omitempty"`
	// The IPv6 CIDR blocks on the peer data center side that need to communicate with the local end in inner IPv6 scenarios. Separate multiple CIDR blocks with commas (,). This parameter is mutually exclusive with RemoteSubnet.
	//
	// example:
	//
	// 2001:db8:1::/64
	RemoteIpv6Subnet *string `json:"RemoteIpv6Subnet,omitempty" xml:"RemoteIpv6Subnet,omitempty"`
	// The CIDR block on the data center side that needs to communicate with the VPC. This parameter is used for Phase 2 negotiations.
	//
	// Separate multiple CIDR blocks with commas (,). Example: 192.168.3.0/24,192.168.4.0/24.
	//
	// Routing modes of IPsec-VPN connections:
	//
	// - If both **LocalSubnet*	- and **RemoteSubnet*	- are set to 0.0.0.0/0, the destination routing mode is used.
	//
	// - If both **LocalSubnet*	- and **RemoteSubnet*	- are set to specific CIDR blocks, the traffic selector routing mode is used.
	//
	// example:
	//
	// 10.1.3.0/24,10.1.4.0/24
	RemoteSubnet *string `json:"RemoteSubnet,omitempty" xml:"RemoteSubnet,omitempty"`
	// The ID of the resource group to which the IPsec-VPN connection belongs.
	//
	// - You can call the [ListResourceGroups](https://help.aliyun.com/document_detail/158855.html) operation to query resource group IDs.
	//
	// - If you do not specify this parameter, the IPsec-VPN connection belongs to the default resource group after it is created.
	//
	// example:
	//
	// rg-acfmzs372yg****
	ResourceGroupId      *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The list of tags to be added to the IPsec-VPN connection.
	//
	// You can add up to 20 tags to an IPsec-VPN connection at a time.
	Tags []*CreateVpnAttachmentRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The bandwidth specification of a single VPN tunnel. Valid values:
	//
	// - **Standard*	- (default): Standard type. The default bandwidth is 1 Gbit/s.
	//
	// - **Large**: Large type. The default bandwidth is 3 Gbit/s.
	//
	// example:
	//
	// Standard
	TunnelBandwidth *string `json:"TunnelBandwidth,omitempty" xml:"TunnelBandwidth,omitempty"`
	// The version of the inner IP protocol stack of the tunnel. Valid values: **ipv4*	- (default) and **ipv6**. The value cannot be changed after the connection is created.
	//
	// example:
	//
	// ipv6
	TunnelInsideIpVersion *string `json:"TunnelInsideIpVersion,omitempty" xml:"TunnelInsideIpVersion,omitempty"`
	// The tunnel configurations.
	//
	// - You can configure the parameters in the **TunnelOptionsSpecification*	- array when you create an IPsec-VPN connection in dual-tunnel mode.
	//
	// - When you create an IPsec-VPN connection in dual-tunnel mode, you must add two tunnels to the IPsec-VPN connection to ensure link redundancy. You can add only two tunnels to an IPsec-VPN connection.
	//
	// if can be null:
	// true
	TunnelOptionsSpecification []*CreateVpnAttachmentRequestTunnelOptionsSpecification `json:"TunnelOptionsSpecification,omitempty" xml:"TunnelOptionsSpecification,omitempty" type:"Repeated"`
}

func (s CreateVpnAttachmentRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVpnAttachmentRequest) GoString() string {
	return s.String()
}

func (s *CreateVpnAttachmentRequest) GetAutoConfigRoute() *bool {
	return s.AutoConfigRoute
}

func (s *CreateVpnAttachmentRequest) GetBgpConfig() *string {
	return s.BgpConfig
}

func (s *CreateVpnAttachmentRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateVpnAttachmentRequest) GetCustomerGatewayId() *string {
	return s.CustomerGatewayId
}

func (s *CreateVpnAttachmentRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateVpnAttachmentRequest) GetEffectImmediately() *bool {
	return s.EffectImmediately
}

func (s *CreateVpnAttachmentRequest) GetEnableDpd() *bool {
	return s.EnableDpd
}

func (s *CreateVpnAttachmentRequest) GetEnableNatTraversal() *bool {
	return s.EnableNatTraversal
}

func (s *CreateVpnAttachmentRequest) GetEnableTunnelsBgp() *bool {
	return s.EnableTunnelsBgp
}

func (s *CreateVpnAttachmentRequest) GetHealthCheckConfig() *string {
	return s.HealthCheckConfig
}

func (s *CreateVpnAttachmentRequest) GetIkeConfig() *string {
	return s.IkeConfig
}

func (s *CreateVpnAttachmentRequest) GetIpsecConfig() *string {
	return s.IpsecConfig
}

func (s *CreateVpnAttachmentRequest) GetLocalIpv6Subnet() *string {
	return s.LocalIpv6Subnet
}

func (s *CreateVpnAttachmentRequest) GetLocalSubnet() *string {
	return s.LocalSubnet
}

func (s *CreateVpnAttachmentRequest) GetName() *string {
	return s.Name
}

func (s *CreateVpnAttachmentRequest) GetNetworkType() *string {
	return s.NetworkType
}

func (s *CreateVpnAttachmentRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *CreateVpnAttachmentRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateVpnAttachmentRequest) GetRemoteCaCert() *string {
	return s.RemoteCaCert
}

func (s *CreateVpnAttachmentRequest) GetRemoteIpv6Subnet() *string {
	return s.RemoteIpv6Subnet
}

func (s *CreateVpnAttachmentRequest) GetRemoteSubnet() *string {
	return s.RemoteSubnet
}

func (s *CreateVpnAttachmentRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateVpnAttachmentRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateVpnAttachmentRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateVpnAttachmentRequest) GetTags() []*CreateVpnAttachmentRequestTags {
	return s.Tags
}

func (s *CreateVpnAttachmentRequest) GetTunnelBandwidth() *string {
	return s.TunnelBandwidth
}

func (s *CreateVpnAttachmentRequest) GetTunnelInsideIpVersion() *string {
	return s.TunnelInsideIpVersion
}

func (s *CreateVpnAttachmentRequest) GetTunnelOptionsSpecification() []*CreateVpnAttachmentRequestTunnelOptionsSpecification {
	return s.TunnelOptionsSpecification
}

func (s *CreateVpnAttachmentRequest) SetAutoConfigRoute(v bool) *CreateVpnAttachmentRequest {
	s.AutoConfigRoute = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetBgpConfig(v string) *CreateVpnAttachmentRequest {
	s.BgpConfig = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetClientToken(v string) *CreateVpnAttachmentRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetCustomerGatewayId(v string) *CreateVpnAttachmentRequest {
	s.CustomerGatewayId = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetDryRun(v bool) *CreateVpnAttachmentRequest {
	s.DryRun = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetEffectImmediately(v bool) *CreateVpnAttachmentRequest {
	s.EffectImmediately = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetEnableDpd(v bool) *CreateVpnAttachmentRequest {
	s.EnableDpd = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetEnableNatTraversal(v bool) *CreateVpnAttachmentRequest {
	s.EnableNatTraversal = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetEnableTunnelsBgp(v bool) *CreateVpnAttachmentRequest {
	s.EnableTunnelsBgp = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetHealthCheckConfig(v string) *CreateVpnAttachmentRequest {
	s.HealthCheckConfig = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetIkeConfig(v string) *CreateVpnAttachmentRequest {
	s.IkeConfig = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetIpsecConfig(v string) *CreateVpnAttachmentRequest {
	s.IpsecConfig = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetLocalIpv6Subnet(v string) *CreateVpnAttachmentRequest {
	s.LocalIpv6Subnet = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetLocalSubnet(v string) *CreateVpnAttachmentRequest {
	s.LocalSubnet = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetName(v string) *CreateVpnAttachmentRequest {
	s.Name = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetNetworkType(v string) *CreateVpnAttachmentRequest {
	s.NetworkType = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetOwnerAccount(v string) *CreateVpnAttachmentRequest {
	s.OwnerAccount = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetRegionId(v string) *CreateVpnAttachmentRequest {
	s.RegionId = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetRemoteCaCert(v string) *CreateVpnAttachmentRequest {
	s.RemoteCaCert = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetRemoteIpv6Subnet(v string) *CreateVpnAttachmentRequest {
	s.RemoteIpv6Subnet = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetRemoteSubnet(v string) *CreateVpnAttachmentRequest {
	s.RemoteSubnet = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetResourceGroupId(v string) *CreateVpnAttachmentRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetResourceOwnerAccount(v string) *CreateVpnAttachmentRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetResourceOwnerId(v int64) *CreateVpnAttachmentRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetTags(v []*CreateVpnAttachmentRequestTags) *CreateVpnAttachmentRequest {
	s.Tags = v
	return s
}

func (s *CreateVpnAttachmentRequest) SetTunnelBandwidth(v string) *CreateVpnAttachmentRequest {
	s.TunnelBandwidth = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetTunnelInsideIpVersion(v string) *CreateVpnAttachmentRequest {
	s.TunnelInsideIpVersion = &v
	return s
}

func (s *CreateVpnAttachmentRequest) SetTunnelOptionsSpecification(v []*CreateVpnAttachmentRequestTunnelOptionsSpecification) *CreateVpnAttachmentRequest {
	s.TunnelOptionsSpecification = v
	return s
}

func (s *CreateVpnAttachmentRequest) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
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
	return nil
}

type CreateVpnAttachmentRequestTags struct {
	// The tag key. The tag key cannot be an empty string.
	//
	// The tag key can be up to 64 characters in length and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// You can specify up to 20 tag keys at a time.
	//
	// example:
	//
	// TagKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// The tag value can be up to 128 characters in length and can be an empty string. It cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// Each tag key is paired with a tag value. You can specify up to 20 tag values at a time.
	//
	// example:
	//
	// TagValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateVpnAttachmentRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateVpnAttachmentRequestTags) GoString() string {
	return s.String()
}

func (s *CreateVpnAttachmentRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateVpnAttachmentRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateVpnAttachmentRequestTags) SetKey(v string) *CreateVpnAttachmentRequestTags {
	s.Key = &v
	return s
}

func (s *CreateVpnAttachmentRequestTags) SetValue(v string) *CreateVpnAttachmentRequestTags {
	s.Value = &v
	return s
}

func (s *CreateVpnAttachmentRequestTags) Validate() error {
	return dara.Validate(s)
}

type CreateVpnAttachmentRequestTunnelOptionsSpecification struct {
	// The ID of the customer gateway associated with the tunnel.
	//
	// > This parameter is required when you create an IPsec-VPN connection in dual-tunnel mode.
	//
	// example:
	//
	// cgw-p0w2jemrcj5u61un8****
	CustomerGatewayId *string `json:"CustomerGatewayId,omitempty" xml:"CustomerGatewayId,omitempty"`
	// Specifies whether to enable dead peer detection (DPD) for the tunnel. Valid values:
	//
	// - **true*	- (default): Enables DPD. The initiator of the IPsec-VPN connection sends DPD packets to check whether the peer is alive. If no response is received within the specified time, the peer is considered disconnected. The IPsec-VPN connection deletes the ISAKMP SA and the corresponding IPsec SA, and the secure tunnel is also deleted.
	//
	// - **false**: Disables DPD. The initiator of the IPsec-VPN connection does not send DPD packets.
	//
	// example:
	//
	// true
	EnableDpd *bool `json:"EnableDpd,omitempty" xml:"EnableDpd,omitempty"`
	// Specifies whether to enable NAT traversal for the tunnel. Valid values:
	//
	// - **true*	- (default): Enables NAT traversal. After NAT traversal is enabled, the verification of UDP port numbers is skipped during IKE negotiations, and NAT gateway devices in the tunnel can be discovered.
	//
	// - **false**: Disables NAT traversal.
	//
	// example:
	//
	// true
	EnableNatTraversal *bool `json:"EnableNatTraversal,omitempty" xml:"EnableNatTraversal,omitempty"`
	// The BGP configurations for the tunnel.
	//
	// > You must configure this parameter after you enable BGP for the IPsec-VPN connection (that is, after you set **EnableTunnelsBgp*	- to **true**).
	TunnelBgpConfig *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig `json:"TunnelBgpConfig,omitempty" xml:"TunnelBgpConfig,omitempty" type:"Struct"`
	// The configurations for Phase 1 negotiations.
	TunnelIkeConfig *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig `json:"TunnelIkeConfig,omitempty" xml:"TunnelIkeConfig,omitempty" type:"Struct"`
	// The creation sequence of the tunnel.
	//
	// - **1**: The first tunnel.
	//
	// - **2**: The second tunnel.
	//
	// example:
	//
	// 1
	TunnelIndex *int32 `json:"TunnelIndex,omitempty" xml:"TunnelIndex,omitempty"`
	// The configurations for Phase 2 negotiations.
	TunnelIpsecConfig *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig `json:"TunnelIpsecConfig,omitempty" xml:"TunnelIpsecConfig,omitempty" type:"Struct"`
}

func (s CreateVpnAttachmentRequestTunnelOptionsSpecification) String() string {
	return dara.Prettify(s)
}

func (s CreateVpnAttachmentRequestTunnelOptionsSpecification) GoString() string {
	return s.String()
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) GetCustomerGatewayId() *string {
	return s.CustomerGatewayId
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) GetEnableDpd() *bool {
	return s.EnableDpd
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) GetEnableNatTraversal() *bool {
	return s.EnableNatTraversal
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) GetTunnelBgpConfig() *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig {
	return s.TunnelBgpConfig
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) GetTunnelIkeConfig() *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	return s.TunnelIkeConfig
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) GetTunnelIndex() *int32 {
	return s.TunnelIndex
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) GetTunnelIpsecConfig() *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig {
	return s.TunnelIpsecConfig
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) SetCustomerGatewayId(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecification {
	s.CustomerGatewayId = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) SetEnableDpd(v bool) *CreateVpnAttachmentRequestTunnelOptionsSpecification {
	s.EnableDpd = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) SetEnableNatTraversal(v bool) *CreateVpnAttachmentRequestTunnelOptionsSpecification {
	s.EnableNatTraversal = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) SetTunnelBgpConfig(v *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) *CreateVpnAttachmentRequestTunnelOptionsSpecification {
	s.TunnelBgpConfig = v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) SetTunnelIkeConfig(v *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) *CreateVpnAttachmentRequestTunnelOptionsSpecification {
	s.TunnelIkeConfig = v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) SetTunnelIndex(v int32) *CreateVpnAttachmentRequestTunnelOptionsSpecification {
	s.TunnelIndex = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) SetTunnelIpsecConfig(v *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) *CreateVpnAttachmentRequestTunnelOptionsSpecification {
	s.TunnelIpsecConfig = v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecification) Validate() error {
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

type CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig struct {
	// The autonomous system number (ASN) on the local end (Alibaba Cloud side) of the tunnel. Valid values: **1*	- to **4294967295**. Default value: **45104**.
	//
	// > We recommend that you use a private ASN to establish a BGP connection with Alibaba Cloud. For the range of private ASNs, refer to relevant documentation.
	//
	// example:
	//
	// 65530
	LocalAsn *int64 `json:"LocalAsn,omitempty" xml:"LocalAsn,omitempty"`
	// The BGP IP address on the local end (Alibaba Cloud side) of the tunnel. This IP address must be within the BGP CIDR block.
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
	// The BGP CIDR block of the tunnel. The CIDR block must be a subnet within the 169.254.0.0/16 range with a mask length of 30. It cannot be 169.254.0.0/30, 169.254.1.0/30, 169.254.2.0/30, 169.254.3.0/30, 169.254.4.0/30, 169.254.5.0/30, 169.254.6.0/30, or 169.254.169.252/30.
	//
	// > The tunnel CIDR blocks of the two tunnels under the same IPsec-VPN connection cannot be the same.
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

func (s CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) GoString() string {
	return s.String()
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) GetLocalAsn() *int64 {
	return s.LocalAsn
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) GetLocalBgpIp() *string {
	return s.LocalBgpIp
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) GetLocalBgpIpv6() *string {
	return s.LocalBgpIpv6
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) GetTunnelCidr() *string {
	return s.TunnelCidr
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) GetTunnelIpv6Cidr() *string {
	return s.TunnelIpv6Cidr
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) SetLocalAsn(v int64) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig {
	s.LocalAsn = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) SetLocalBgpIp(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig {
	s.LocalBgpIp = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) SetLocalBgpIpv6(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig {
	s.LocalBgpIpv6 = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) SetTunnelCidr(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig {
	s.TunnelCidr = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) SetTunnelIpv6Cidr(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig {
	s.TunnelIpv6Cidr = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelBgpConfig) Validate() error {
	return dara.Validate(s)
}

type CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig struct {
	// The authentication algorithm for Phase 1 negotiations. Valid values: **md5**, **sha1**, **sha256**, **sha384**, and **sha512**. Default value: **sha1**.
	//
	// example:
	//
	// sha1
	IkeAuthAlg *string `json:"IkeAuthAlg,omitempty" xml:"IkeAuthAlg,omitempty"`
	// The encryption algorithm for Phase 1 negotiations. Valid values: **aes**, **aes192**, **aes256**, **des**, and **3des**. Default value: **aes**.
	//
	// example:
	//
	// aes
	IkeEncAlg *string `json:"IkeEncAlg,omitempty" xml:"IkeEncAlg,omitempty"`
	// The lifecycle of the SA negotiated in Phase 1. Unit: seconds.
	//
	// Valid values: **0*	- to **86400**. Default value: **86400**.
	//
	// example:
	//
	// 86400
	IkeLifetime *int64 `json:"IkeLifetime,omitempty" xml:"IkeLifetime,omitempty"`
	// The negotiation mode of the IKE version. Valid values: **main*	- and **aggressive**. Default value: **main**.
	//
	// - **main**: Main mode. This mode provides high security during negotiations.
	//
	// - **aggressive**: Aggressive mode. This mode provides faster negotiations and a higher success rate.
	//
	// example:
	//
	// main
	IkeMode *string `json:"IkeMode,omitempty" xml:"IkeMode,omitempty"`
	// The Diffie-Hellman key exchange algorithm used in Phase 1 negotiations. Default value: **group2**.
	//
	// Valid values: **group1**, **group2**, **group5**, and **group14**.
	//
	// example:
	//
	// group2
	IkePfs *string `json:"IkePfs,omitempty" xml:"IkePfs,omitempty"`
	// The version of the IKE protocol. Valid values: **ikev1*	- and **ikev2**. Default value: **ikev2**.
	//
	// Compared with IKEv1, IKEv2 simplifies the SA negotiation process and provides better support for scenarios with multiple CIDR blocks.
	//
	// example:
	//
	// ikev2
	IkeVersion *string `json:"IkeVersion,omitempty" xml:"IkeVersion,omitempty"`
	// The identifier on the local end (Alibaba Cloud side) of the tunnel, which is used for Phase 1 negotiations. It can be up to 100 characters in length and cannot contain spaces. Default value: the IP address of the tunnel.
	//
	// **LocalId*	- supports the FQDN format. If you use the FQDN format, we recommend that you set the negotiation mode to **aggressive**.
	//
	// example:
	//
	// 47.XX.XX.1
	LocalId *string `json:"LocalId,omitempty" xml:"LocalId,omitempty"`
	// The pre-shared key used for authentication between the tunnel and the peer.
	//
	// - The key must be 1 to 100 characters in length and can contain digits, uppercase and lowercase letters, and the following special characters: ```~!\`@#$%^&*()_-+={}[]|;:\",.<>/?``` It cannot contain spaces.
	//
	// - If you do not specify a pre-shared key, the system randomly generates a 16-character string as the pre-shared key. You can call the [DescribeVpnAttachments](https://help.aliyun.com/document_detail/2526939.html) operation to query the automatically generated pre-shared key.
	//
	// > The pre-shared key of the tunnel must be the same as that of the peer. Otherwise, the system cannot establish the tunnel.
	//
	// example:
	//
	// 123456****
	Psk *string `json:"Psk,omitempty" xml:"Psk,omitempty"`
	// The identifier of the peer of the tunnel, which is used for Phase 1 negotiations. It can be up to 100 characters in length and cannot contain spaces. Default value: the IP address of the customer gateway associated with the tunnel.
	//
	// **RemoteId*	- supports the FQDN format. If you use the FQDN format, we recommend that you set the negotiation mode to **aggressive**.
	//
	// example:
	//
	// 47.XX.XX.2
	RemoteId *string `json:"RemoteId,omitempty" xml:"RemoteId,omitempty"`
}

func (s CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GoString() string {
	return s.String()
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetIkeAuthAlg() *string {
	return s.IkeAuthAlg
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetIkeEncAlg() *string {
	return s.IkeEncAlg
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetIkeLifetime() *int64 {
	return s.IkeLifetime
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetIkeMode() *string {
	return s.IkeMode
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetIkePfs() *string {
	return s.IkePfs
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetIkeVersion() *string {
	return s.IkeVersion
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetLocalId() *string {
	return s.LocalId
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetPsk() *string {
	return s.Psk
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) GetRemoteId() *string {
	return s.RemoteId
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetIkeAuthAlg(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeAuthAlg = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetIkeEncAlg(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeEncAlg = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetIkeLifetime(v int64) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeLifetime = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetIkeMode(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeMode = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetIkePfs(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkePfs = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetIkeVersion(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.IkeVersion = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetLocalId(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.LocalId = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetPsk(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.Psk = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) SetRemoteId(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig {
	s.RemoteId = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIkeConfig) Validate() error {
	return dara.Validate(s)
}

type CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig struct {
	// The authentication algorithm for Phase 2 negotiations.
	//
	// Valid values: **md5**, **sha1**, **sha256**, **sha384**, and **sha512**. Default value: **sha1**.
	//
	// example:
	//
	// sha1
	IpsecAuthAlg *string `json:"IpsecAuthAlg,omitempty" xml:"IpsecAuthAlg,omitempty"`
	// The encryption algorithm for Phase 2 negotiations. Valid values: **aes**, **aes192**, **aes256**, **des**, and **3des**. Default value: **aes**.
	//
	// example:
	//
	// aes
	IpsecEncAlg *string `json:"IpsecEncAlg,omitempty" xml:"IpsecEncAlg,omitempty"`
	// The lifecycle of the SA negotiated in Phase 2. Unit: seconds.
	//
	// Valid values: **0*	- to **86400**. Default value: **86400**.
	//
	// example:
	//
	// 86400
	IpsecLifetime *int64 `json:"IpsecLifetime,omitempty" xml:"IpsecLifetime,omitempty"`
	// The Diffie-Hellman key exchange algorithm used in Phase 2 negotiations. Default value: **group2**.
	//
	// Valid values: **disabled**, **group1**, **group2**, **group5**, and **group14**.
	//
	// example:
	//
	// group2
	IpsecPfs *string `json:"IpsecPfs,omitempty" xml:"IpsecPfs,omitempty"`
}

func (s CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) GoString() string {
	return s.String()
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) GetIpsecAuthAlg() *string {
	return s.IpsecAuthAlg
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) GetIpsecEncAlg() *string {
	return s.IpsecEncAlg
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) GetIpsecLifetime() *int64 {
	return s.IpsecLifetime
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) GetIpsecPfs() *string {
	return s.IpsecPfs
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) SetIpsecAuthAlg(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig {
	s.IpsecAuthAlg = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) SetIpsecEncAlg(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig {
	s.IpsecEncAlg = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) SetIpsecLifetime(v int64) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig {
	s.IpsecLifetime = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) SetIpsecPfs(v string) *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig {
	s.IpsecPfs = &v
	return s
}

func (s *CreateVpnAttachmentRequestTunnelOptionsSpecificationTunnelIpsecConfig) Validate() error {
	return dara.Validate(s)
}
