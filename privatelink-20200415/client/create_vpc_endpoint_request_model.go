// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpcEndpointRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressIpVersion(v string) *CreateVpcEndpointRequest
	GetAddressIpVersion() *string
	SetClientToken(v string) *CreateVpcEndpointRequest
	GetClientToken() *string
	SetCrossRegionBandwidth(v int32) *CreateVpcEndpointRequest
	GetCrossRegionBandwidth() *int32
	SetDryRun(v bool) *CreateVpcEndpointRequest
	GetDryRun() *bool
	SetEndpointDescription(v string) *CreateVpcEndpointRequest
	GetEndpointDescription() *string
	SetEndpointName(v string) *CreateVpcEndpointRequest
	GetEndpointName() *string
	SetEndpointType(v string) *CreateVpcEndpointRequest
	GetEndpointType() *string
	SetLinkType(v string) *CreateVpcEndpointRequest
	GetLinkType() *string
	SetPolicyDocument(v string) *CreateVpcEndpointRequest
	GetPolicyDocument() *string
	SetProtectedEnabled(v bool) *CreateVpcEndpointRequest
	GetProtectedEnabled() *bool
	SetRegionId(v string) *CreateVpcEndpointRequest
	GetRegionId() *string
	SetResourceConfigurationId(v string) *CreateVpcEndpointRequest
	GetResourceConfigurationId() *string
	SetResourceGroupId(v string) *CreateVpcEndpointRequest
	GetResourceGroupId() *string
	SetSecurityGroupId(v []*string) *CreateVpcEndpointRequest
	GetSecurityGroupId() []*string
	SetServiceId(v string) *CreateVpcEndpointRequest
	GetServiceId() *string
	SetServiceName(v string) *CreateVpcEndpointRequest
	GetServiceName() *string
	SetServiceRegionId(v string) *CreateVpcEndpointRequest
	GetServiceRegionId() *string
	SetTag(v []*CreateVpcEndpointRequestTag) *CreateVpcEndpointRequest
	GetTag() []*CreateVpcEndpointRequestTag
	SetVpcId(v string) *CreateVpcEndpointRequest
	GetVpcId() *string
	SetZone(v []*CreateVpcEndpointRequestZone) *CreateVpcEndpointRequest
	GetZone() []*CreateVpcEndpointRequestZone
	SetZoneAffinityEnabled(v bool) *CreateVpcEndpointRequest
	GetZoneAffinityEnabled() *bool
	SetZonePrivateIpAddressCount(v int64) *CreateVpcEndpointRequest
	GetZonePrivateIpAddressCount() *int64
}

type CreateVpcEndpointRequest struct {
	// The IP version. Valid values:
	//
	// - **IPv4**: IPv4 (default).
	//
	// - **DualStack**: dual-stack.
	//
	// > To use a dual-stack endpoint, both the connected endpoint service and the VPC where the endpoint resides must support dual-stack.
	//
	// example:
	//
	// IPv4
	AddressIpVersion *string `json:"AddressIpVersion,omitempty" xml:"AddressIpVersion,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate the value from your client. Make sure that the value is unique across different requests. The **ClientToken*	- parameter supports only ASCII characters.
	//
	// example:
	//
	// 0c593ea1-3bea-11e9-b96b-88e9fe637760
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The cross-region bandwidth. This parameter is required only when the endpoint and the endpoint service are in different regions. Unit: Mbit/s. Valid values:
	//
	// - **Default value**: 1000 for cross-region connections within the Chinese mainland, and 100 for other regions.
	//
	// - **Minimum value**: 100.
	//
	// - **Maximum value**: limited by the quota of the current account. For more information, see [Quotas and limits](https://www.alibabacloud.com/help/en/privatelink/quotas-and-limits).
	//
	// > To specify this parameter, make sure that you are creating a cross-region endpoint.
	//
	// example:
	//
	// 1000
	CrossRegionBandwidth *int32 `json:"CrossRegionBandwidth,omitempty" xml:"CrossRegionBandwidth,omitempty"`
	// Specifies whether to only perform a dry run for the request. Valid values:
	//
	// - **true**: performs a dry run for the request without creating the endpoint. The system checks whether required parameters are specified, the request format, and service limits. If the request fails the dry run, the corresponding error is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The description of the endpoint.
	//
	// The description must be 2 to 256 characters in length and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// This is my Endpoint.
	EndpointDescription *string `json:"EndpointDescription,omitempty" xml:"EndpointDescription,omitempty"`
	// The name of the endpoint.
	//
	// The name must be 2 to 128 characters in length and start with a letter or a Chinese character. It can contain digits, hyphens (-), and underscores (_).
	//
	// example:
	//
	// test
	EndpointName *string `json:"EndpointName,omitempty" xml:"EndpointName,omitempty"`
	// The endpoint type. Valid values:
	//
	// - **Interface**: interface endpoint. You can add service resources of the Application Load Balancer (ALB), Classic Load Balancer (CLB), and Network Load Balancer (NLB) types.
	//
	// - **Reverse**: reverse endpoint. You can add a VPC NAT gateway as a service resource.
	//
	// - **GatewayLoadBalancer**: Gateway Load Balancer endpoint (GWLBe). You can add a Gateway Load Balancer (GWLB) as a service resource.
	//
	// > Services that support reverse endpoints are provided only by Alibaba Cloud and ecosystem partners. By default, you cannot create them yourself. To create one, contact your account manager.
	//
	// example:
	//
	// Interface
	EndpointType *string `json:"EndpointType,omitempty" xml:"EndpointType,omitempty"`
	LinkType     *string `json:"LinkType,omitempty" xml:"LinkType,omitempty"`
	// The RAM access policy. For more information about policy definitions, see [Policy elements](https://help.aliyun.com/document_detail/93738.html).
	//
	// example:
	//
	// {
	//
	//   "Version": "1",
	//
	//   "Statement": [
	//
	//     {
	//
	//       "Effect": "Allow",
	//
	//       "Action": [
	//
	//         "oss:List*",
	//
	//         "oss:PutObject",
	//
	//         "oss:GetObject"
	//
	//       ],
	//
	//       "Resource": [
	//
	//         "acs:oss:oss-*:*:pvl-policy-test/policy-test.txt"
	//
	//       ],
	//
	//       "Principal": {
	//
	//         "RAM": [
	//
	//           "acs:ram::14199xxxxxx:*"
	//
	//         ]
	//
	//       }
	//
	//     }
	//
	//   ]
	//
	// }
	PolicyDocument *string `json:"PolicyDocument,omitempty" xml:"PolicyDocument,omitempty"`
	// Specifies whether to enable managed protection. This parameter takes effect only when you use STS to call the operation. Valid values:
	//
	//
	//
	// - **true**: enables managed protection. After managed protection is enabled, only the user who created the endpoint can modify or delete the endpoint by using STS.
	//
	// - **false*	- (default): disables managed protection.
	//
	// example:
	//
	// false
	ProtectedEnabled *bool `json:"ProtectedEnabled,omitempty" xml:"ProtectedEnabled,omitempty"`
	// The region ID of the endpoint.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/120468.html) operation to obtain the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-huhehaote
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// example:
	//
	// rcfg-xxx
	ResourceConfigurationId *string `json:"ResourceConfigurationId,omitempty" xml:"ResourceConfigurationId,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-acfmy*****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The list of security groups that are associated with the endpoint elastic network interface (ENI).
	//
	// example:
	//
	// ["sg-bp1****o5nq"]
	SecurityGroupId []*string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty" type:"Repeated"`
	// The ID of the endpoint service that is associated with the endpoint.
	//
	// example:
	//
	// epsrv-hp3xdsq46ael67lo****
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
	// The name of the endpoint service that is associated with the endpoint.
	//
	// example:
	//
	// com.aliyuncs.privatelink.cn-huhehaote.epsrv-hp3vpx8yqxblby3i****
	ServiceName *string `json:"ServiceName,omitempty" xml:"ServiceName,omitempty"`
	// The region ID of the endpoint service. The default value is the current region, which is the region where you create the endpoint.
	//
	// example:
	//
	// cn-huhehaote
	ServiceRegionId *string `json:"ServiceRegionId,omitempty" xml:"ServiceRegionId,omitempty"`
	// The list of tags.
	Tag []*CreateVpcEndpointRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The ID of the VPC to which the endpoint belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-hp356stwkxg3fn2xe****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The list of endpoint zones. The specified zones must be supported by the endpoint service. Otherwise, the EndpointServiceNotSupportedZone error is returned.
	Zone []*CreateVpcEndpointRequestZone `json:"Zone,omitempty" xml:"Zone,omitempty" type:"Repeated"`
	// Specifies whether to support nearest access resolution for the endpoint domain name of the connected service. Valid values:
	//
	// - **true**: yes.
	//
	// - **false*	- (default): no.
	//
	// example:
	//
	// false
	ZoneAffinityEnabled *bool `json:"ZoneAffinityEnabled,omitempty" xml:"ZoneAffinityEnabled,omitempty"`
	// The number of private IP addresses for the endpoint elastic network interface (ENI) in each zone. Valid value: **1**.
	//
	// example:
	//
	// 1
	ZonePrivateIpAddressCount *int64 `json:"ZonePrivateIpAddressCount,omitempty" xml:"ZonePrivateIpAddressCount,omitempty"`
}

func (s CreateVpcEndpointRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcEndpointRequest) GoString() string {
	return s.String()
}

func (s *CreateVpcEndpointRequest) GetAddressIpVersion() *string {
	return s.AddressIpVersion
}

func (s *CreateVpcEndpointRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateVpcEndpointRequest) GetCrossRegionBandwidth() *int32 {
	return s.CrossRegionBandwidth
}

func (s *CreateVpcEndpointRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateVpcEndpointRequest) GetEndpointDescription() *string {
	return s.EndpointDescription
}

func (s *CreateVpcEndpointRequest) GetEndpointName() *string {
	return s.EndpointName
}

func (s *CreateVpcEndpointRequest) GetEndpointType() *string {
	return s.EndpointType
}

func (s *CreateVpcEndpointRequest) GetLinkType() *string {
	return s.LinkType
}

func (s *CreateVpcEndpointRequest) GetPolicyDocument() *string {
	return s.PolicyDocument
}

func (s *CreateVpcEndpointRequest) GetProtectedEnabled() *bool {
	return s.ProtectedEnabled
}

func (s *CreateVpcEndpointRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateVpcEndpointRequest) GetResourceConfigurationId() *string {
	return s.ResourceConfigurationId
}

func (s *CreateVpcEndpointRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateVpcEndpointRequest) GetSecurityGroupId() []*string {
	return s.SecurityGroupId
}

func (s *CreateVpcEndpointRequest) GetServiceId() *string {
	return s.ServiceId
}

func (s *CreateVpcEndpointRequest) GetServiceName() *string {
	return s.ServiceName
}

func (s *CreateVpcEndpointRequest) GetServiceRegionId() *string {
	return s.ServiceRegionId
}

func (s *CreateVpcEndpointRequest) GetTag() []*CreateVpcEndpointRequestTag {
	return s.Tag
}

func (s *CreateVpcEndpointRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateVpcEndpointRequest) GetZone() []*CreateVpcEndpointRequestZone {
	return s.Zone
}

func (s *CreateVpcEndpointRequest) GetZoneAffinityEnabled() *bool {
	return s.ZoneAffinityEnabled
}

func (s *CreateVpcEndpointRequest) GetZonePrivateIpAddressCount() *int64 {
	return s.ZonePrivateIpAddressCount
}

func (s *CreateVpcEndpointRequest) SetAddressIpVersion(v string) *CreateVpcEndpointRequest {
	s.AddressIpVersion = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetClientToken(v string) *CreateVpcEndpointRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetCrossRegionBandwidth(v int32) *CreateVpcEndpointRequest {
	s.CrossRegionBandwidth = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetDryRun(v bool) *CreateVpcEndpointRequest {
	s.DryRun = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetEndpointDescription(v string) *CreateVpcEndpointRequest {
	s.EndpointDescription = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetEndpointName(v string) *CreateVpcEndpointRequest {
	s.EndpointName = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetEndpointType(v string) *CreateVpcEndpointRequest {
	s.EndpointType = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetLinkType(v string) *CreateVpcEndpointRequest {
	s.LinkType = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetPolicyDocument(v string) *CreateVpcEndpointRequest {
	s.PolicyDocument = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetProtectedEnabled(v bool) *CreateVpcEndpointRequest {
	s.ProtectedEnabled = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetRegionId(v string) *CreateVpcEndpointRequest {
	s.RegionId = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetResourceConfigurationId(v string) *CreateVpcEndpointRequest {
	s.ResourceConfigurationId = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetResourceGroupId(v string) *CreateVpcEndpointRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetSecurityGroupId(v []*string) *CreateVpcEndpointRequest {
	s.SecurityGroupId = v
	return s
}

func (s *CreateVpcEndpointRequest) SetServiceId(v string) *CreateVpcEndpointRequest {
	s.ServiceId = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetServiceName(v string) *CreateVpcEndpointRequest {
	s.ServiceName = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetServiceRegionId(v string) *CreateVpcEndpointRequest {
	s.ServiceRegionId = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetTag(v []*CreateVpcEndpointRequestTag) *CreateVpcEndpointRequest {
	s.Tag = v
	return s
}

func (s *CreateVpcEndpointRequest) SetVpcId(v string) *CreateVpcEndpointRequest {
	s.VpcId = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetZone(v []*CreateVpcEndpointRequestZone) *CreateVpcEndpointRequest {
	s.Zone = v
	return s
}

func (s *CreateVpcEndpointRequest) SetZoneAffinityEnabled(v bool) *CreateVpcEndpointRequest {
	s.ZoneAffinityEnabled = &v
	return s
}

func (s *CreateVpcEndpointRequest) SetZonePrivateIpAddressCount(v int64) *CreateVpcEndpointRequest {
	s.ZonePrivateIpAddressCount = &v
	return s
}

func (s *CreateVpcEndpointRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Zone != nil {
		for _, item := range s.Zone {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateVpcEndpointRequestTag struct {
	// The tag key.
	//
	// example:
	//
	// env
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// prod
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateVpcEndpointRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcEndpointRequestTag) GoString() string {
	return s.String()
}

func (s *CreateVpcEndpointRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateVpcEndpointRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateVpcEndpointRequestTag) SetKey(v string) *CreateVpcEndpointRequestTag {
	s.Key = &v
	return s
}

func (s *CreateVpcEndpointRequestTag) SetValue(v string) *CreateVpcEndpointRequestTag {
	s.Value = &v
	return s
}

func (s *CreateVpcEndpointRequestTag) Validate() error {
	return dara.Validate(s)
}

type CreateVpcEndpointRequestZone struct {
	// The IPv6 address of the elastic network interface (ENI) in the specified endpoint zone.
	//
	// > You can specify this parameter only when the AddressIpVersion property is set to DualStack.
	//
	// example:
	//
	// 2408:4005:34d:****:a58b:62a3:6b55:****
	Ipv6Address *string `json:"Ipv6Address,omitempty" xml:"Ipv6Address,omitempty"`
	// The vSwitch in the zone where you want to create an endpoint elastic network interface (ENI). You can specify up to 10 vSwitches.
	//
	// example:
	//
	// vsw-hp3uf6045ljdhd5zr****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone of the endpoint.
	//
	// You can specify up to 10 zones.
	//
	// example:
	//
	// cn-huhehaote-b
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
	// The IPv4 address of the elastic network interface (ENI) in the specified endpoint zone.
	//
	// example:
	//
	// 192.168.XX.XX
	Ip *string `json:"ip,omitempty" xml:"ip,omitempty"`
}

func (s CreateVpcEndpointRequestZone) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcEndpointRequestZone) GoString() string {
	return s.String()
}

func (s *CreateVpcEndpointRequestZone) GetIpv6Address() *string {
	return s.Ipv6Address
}

func (s *CreateVpcEndpointRequestZone) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateVpcEndpointRequestZone) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateVpcEndpointRequestZone) GetIp() *string {
	return s.Ip
}

func (s *CreateVpcEndpointRequestZone) SetIpv6Address(v string) *CreateVpcEndpointRequestZone {
	s.Ipv6Address = &v
	return s
}

func (s *CreateVpcEndpointRequestZone) SetVSwitchId(v string) *CreateVpcEndpointRequestZone {
	s.VSwitchId = &v
	return s
}

func (s *CreateVpcEndpointRequestZone) SetZoneId(v string) *CreateVpcEndpointRequestZone {
	s.ZoneId = &v
	return s
}

func (s *CreateVpcEndpointRequestZone) SetIp(v string) *CreateVpcEndpointRequestZone {
	s.Ip = &v
	return s
}

func (s *CreateVpcEndpointRequestZone) Validate() error {
	return dara.Validate(s)
}
