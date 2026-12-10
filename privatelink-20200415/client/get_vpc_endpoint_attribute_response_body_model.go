// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVpcEndpointAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAddressIpVersion(v string) *GetVpcEndpointAttributeResponseBody
	GetAddressIpVersion() *string
	SetBandwidth(v int32) *GetVpcEndpointAttributeResponseBody
	GetBandwidth() *int32
	SetConnectionStatus(v string) *GetVpcEndpointAttributeResponseBody
	GetConnectionStatus() *string
	SetCreateTime(v string) *GetVpcEndpointAttributeResponseBody
	GetCreateTime() *string
	SetCrossRegionBandwidth(v int32) *GetVpcEndpointAttributeResponseBody
	GetCrossRegionBandwidth() *int32
	SetEndpointBusinessStatus(v string) *GetVpcEndpointAttributeResponseBody
	GetEndpointBusinessStatus() *string
	SetEndpointDescription(v string) *GetVpcEndpointAttributeResponseBody
	GetEndpointDescription() *string
	SetEndpointDomain(v string) *GetVpcEndpointAttributeResponseBody
	GetEndpointDomain() *string
	SetEndpointId(v string) *GetVpcEndpointAttributeResponseBody
	GetEndpointId() *string
	SetEndpointName(v string) *GetVpcEndpointAttributeResponseBody
	GetEndpointName() *string
	SetEndpointStatus(v string) *GetVpcEndpointAttributeResponseBody
	GetEndpointStatus() *string
	SetEndpointType(v string) *GetVpcEndpointAttributeResponseBody
	GetEndpointType() *string
	SetLinkType(v string) *GetVpcEndpointAttributeResponseBody
	GetLinkType() *string
	SetPayer(v string) *GetVpcEndpointAttributeResponseBody
	GetPayer() *string
	SetPolicyDocument(v string) *GetVpcEndpointAttributeResponseBody
	GetPolicyDocument() *string
	SetProtectedEnabled(v bool) *GetVpcEndpointAttributeResponseBody
	GetProtectedEnabled() *bool
	SetRegionId(v string) *GetVpcEndpointAttributeResponseBody
	GetRegionId() *string
	SetRequestId(v string) *GetVpcEndpointAttributeResponseBody
	GetRequestId() *string
	SetResourceConfigurationId(v string) *GetVpcEndpointAttributeResponseBody
	GetResourceConfigurationId() *string
	SetResourceGroupId(v string) *GetVpcEndpointAttributeResponseBody
	GetResourceGroupId() *string
	SetResourceOwner(v bool) *GetVpcEndpointAttributeResponseBody
	GetResourceOwner() *bool
	SetServiceId(v string) *GetVpcEndpointAttributeResponseBody
	GetServiceId() *string
	SetServiceName(v string) *GetVpcEndpointAttributeResponseBody
	GetServiceName() *string
	SetServiceRegionId(v string) *GetVpcEndpointAttributeResponseBody
	GetServiceRegionId() *string
	SetVpcId(v string) *GetVpcEndpointAttributeResponseBody
	GetVpcId() *string
	SetZoneAffinityEnabled(v bool) *GetVpcEndpointAttributeResponseBody
	GetZoneAffinityEnabled() *bool
	SetZonePrivateIpAddressCount(v int64) *GetVpcEndpointAttributeResponseBody
	GetZonePrivateIpAddressCount() *int64
}

type GetVpcEndpointAttributeResponseBody struct {
	// The IP version. Valid values:
	//
	// - **IPv4**: IPv4.
	//
	// - **DualStack**: Dual-stack.
	//
	// example:
	//
	// IPv4
	AddressIpVersion *string `json:"AddressIpVersion,omitempty" xml:"AddressIpVersion,omitempty"`
	// The connection bandwidth of the endpoint. Unit: Mbit/s.
	//
	// example:
	//
	// 1024
	Bandwidth *int32 `json:"Bandwidth,omitempty" xml:"Bandwidth,omitempty"`
	// The endpoint connection status. Valid values:
	//
	// - **Pending**: Updating.
	//
	// - **Connecting**: Connecting.
	//
	// - **Connected**: Connected.
	//
	// - **Disconnecting**: Disconnecting.
	//
	// - **Disconnected**: Disconnected.
	//
	// - **Deleting**: Deleting.
	//
	// - **ServiceDeleted**: The associated endpoint service is deleted.
	//
	// example:
	//
	// Connected
	ConnectionStatus *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	// The time when the endpoint was created. The time is displayed in UTC and follows the ISO 8601 standard in the YYYY-MM-DDTHH:mm:ssZ format.
	//
	// example:
	//
	// 2021-09-24T18:00:07Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The cross-region bandwidth of the endpoint. Unit: Mbit/s.
	//
	// example:
	//
	// 1000
	CrossRegionBandwidth *int32 `json:"CrossRegionBandwidth,omitempty" xml:"CrossRegionBandwidth,omitempty"`
	// The business status of the endpoint. Valid values:
	//
	// - **Normal**: Normal.
	//
	// - **FinancialLocked**: Locked due to an overdue payment.
	//
	// example:
	//
	// Normal
	EndpointBusinessStatus *string `json:"EndpointBusinessStatus,omitempty" xml:"EndpointBusinessStatus,omitempty"`
	// The description of the endpoint.
	//
	// example:
	//
	// This is my Endpoint.
	EndpointDescription *string `json:"EndpointDescription,omitempty" xml:"EndpointDescription,omitempty"`
	// The endpoint domain name.
	//
	// example:
	//
	// ep-hp33b2e43fays7s8****.epsrv-hp3xdsq46ael67lo****.cn-huhehaote.privatelink.aliyuncs.com
	EndpointDomain *string `json:"EndpointDomain,omitempty" xml:"EndpointDomain,omitempty"`
	// The endpoint ID.
	//
	// example:
	//
	// ep-hp33b2e43fays7s8****
	EndpointId *string `json:"EndpointId,omitempty" xml:"EndpointId,omitempty"`
	// The name of the endpoint.
	//
	// example:
	//
	// test
	EndpointName *string `json:"EndpointName,omitempty" xml:"EndpointName,omitempty"`
	// The status of the endpoint. Valid values:
	//
	// - **Creating**: Creating.
	//
	// - **Active**: Active.
	//
	// - **Pending**: Updating.
	//
	// - **Deleting**: Deleting.
	//
	// example:
	//
	// Active
	EndpointStatus *string `json:"EndpointStatus,omitempty" xml:"EndpointStatus,omitempty"`
	// The endpoint type. Valid values:
	//
	// - **Interface**: Interface endpoint.
	//
	// - **Reverse**: Reverse endpoint.
	//
	// - **GatewayLoadBalancer**: Gateway Load Balancer endpoint.
	//
	// example:
	//
	// Interface
	EndpointType *string `json:"EndpointType,omitempty" xml:"EndpointType,omitempty"`
	// The link type of the cross-region bandwidth for the endpoint. This parameter takes effect only for cross-region endpoints. Valid values:
	//
	// - **Platinum**: Platinum.
	//
	// - **Gold**: Gold.
	//
	// example:
	//
	// Gold
	LinkType *string `json:"LinkType,omitempty" xml:"LinkType,omitempty"`
	// The payer. Valid values:
	//
	// - **Endpoint**: The service consumer.
	//
	// - **EndpointService**: The service provider.
	//
	// example:
	//
	// Endpoint
	Payer *string `json:"Payer,omitempty" xml:"Payer,omitempty"`
	// The Resource Access Management (RAM) access policy. For more information about access policy definitions, see [Access policy elements](https://help.aliyun.com/document_detail/93738.html).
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
	// Indicates whether managed protection is enabled. This takes effect only for Security Token Service (STS) calls. Valid values:
	//
	// - **true**: Enabled. After managed protection is enabled, only the user who created the endpoint can modify or delete the endpoint by using STS.
	//
	// - **false**: Disabled.
	//
	// This parameter is required.
	ProtectedEnabled *bool `json:"ProtectedEnabled,omitempty" xml:"ProtectedEnabled,omitempty"`
	// The ID of the region to which the endpoint belongs.
	//
	// example:
	//
	// cn-huhehaote
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 8D8992C1-6712-423C-BAC5-E5E817484C6B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the resource configuration associated with the endpoint.
	//
	// example:
	//
	// rcfg-ec1gw8vn30u2kkpr6i3r****
	ResourceConfigurationId *string `json:"ResourceConfigurationId,omitempty" xml:"ResourceConfigurationId,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-acfmz7nocpei***
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// Indicates whether the endpoint and the endpoint service belong to the same account. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	ResourceOwner *bool `json:"ResourceOwner,omitempty" xml:"ResourceOwner,omitempty"`
	// The ID of the endpoint service associated with the endpoint.
	//
	// example:
	//
	// epsrv-hp3vpx8yqxblby3i****
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
	// The name of the endpoint service associated with the endpoint.
	//
	// example:
	//
	// com.aliyuncs.privatelink.cn-huhehaote.epsrv-hp3xdsq46ael67lo****
	ServiceName *string `json:"ServiceName,omitempty" xml:"ServiceName,omitempty"`
	// The ID of the region to which the endpoint service associated with the endpoint belongs.
	//
	// example:
	//
	// cn-hangzhou
	ServiceRegionId *string `json:"ServiceRegionId,omitempty" xml:"ServiceRegionId,omitempty"`
	// The ID of the virtual private cloud (VPC) to which the endpoint belongs.
	//
	// example:
	//
	// vpc-fdfhkjafhjvcvdjf****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// Indicates whether nearest resolution is supported for the endpoint domain name. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	ZoneAffinityEnabled *bool `json:"ZoneAffinityEnabled,omitempty" xml:"ZoneAffinityEnabled,omitempty"`
	// The number of private IP addresses for the elastic network interface (ENI) in each zone. Valid value: **1**.
	//
	// example:
	//
	// 1
	ZonePrivateIpAddressCount *int64 `json:"ZonePrivateIpAddressCount,omitempty" xml:"ZonePrivateIpAddressCount,omitempty"`
}

func (s GetVpcEndpointAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVpcEndpointAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *GetVpcEndpointAttributeResponseBody) GetAddressIpVersion() *string {
	return s.AddressIpVersion
}

func (s *GetVpcEndpointAttributeResponseBody) GetBandwidth() *int32 {
	return s.Bandwidth
}

func (s *GetVpcEndpointAttributeResponseBody) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *GetVpcEndpointAttributeResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetVpcEndpointAttributeResponseBody) GetCrossRegionBandwidth() *int32 {
	return s.CrossRegionBandwidth
}

func (s *GetVpcEndpointAttributeResponseBody) GetEndpointBusinessStatus() *string {
	return s.EndpointBusinessStatus
}

func (s *GetVpcEndpointAttributeResponseBody) GetEndpointDescription() *string {
	return s.EndpointDescription
}

func (s *GetVpcEndpointAttributeResponseBody) GetEndpointDomain() *string {
	return s.EndpointDomain
}

func (s *GetVpcEndpointAttributeResponseBody) GetEndpointId() *string {
	return s.EndpointId
}

func (s *GetVpcEndpointAttributeResponseBody) GetEndpointName() *string {
	return s.EndpointName
}

func (s *GetVpcEndpointAttributeResponseBody) GetEndpointStatus() *string {
	return s.EndpointStatus
}

func (s *GetVpcEndpointAttributeResponseBody) GetEndpointType() *string {
	return s.EndpointType
}

func (s *GetVpcEndpointAttributeResponseBody) GetLinkType() *string {
	return s.LinkType
}

func (s *GetVpcEndpointAttributeResponseBody) GetPayer() *string {
	return s.Payer
}

func (s *GetVpcEndpointAttributeResponseBody) GetPolicyDocument() *string {
	return s.PolicyDocument
}

func (s *GetVpcEndpointAttributeResponseBody) GetProtectedEnabled() *bool {
	return s.ProtectedEnabled
}

func (s *GetVpcEndpointAttributeResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *GetVpcEndpointAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVpcEndpointAttributeResponseBody) GetResourceConfigurationId() *string {
	return s.ResourceConfigurationId
}

func (s *GetVpcEndpointAttributeResponseBody) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetVpcEndpointAttributeResponseBody) GetResourceOwner() *bool {
	return s.ResourceOwner
}

func (s *GetVpcEndpointAttributeResponseBody) GetServiceId() *string {
	return s.ServiceId
}

func (s *GetVpcEndpointAttributeResponseBody) GetServiceName() *string {
	return s.ServiceName
}

func (s *GetVpcEndpointAttributeResponseBody) GetServiceRegionId() *string {
	return s.ServiceRegionId
}

func (s *GetVpcEndpointAttributeResponseBody) GetVpcId() *string {
	return s.VpcId
}

func (s *GetVpcEndpointAttributeResponseBody) GetZoneAffinityEnabled() *bool {
	return s.ZoneAffinityEnabled
}

func (s *GetVpcEndpointAttributeResponseBody) GetZonePrivateIpAddressCount() *int64 {
	return s.ZonePrivateIpAddressCount
}

func (s *GetVpcEndpointAttributeResponseBody) SetAddressIpVersion(v string) *GetVpcEndpointAttributeResponseBody {
	s.AddressIpVersion = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetBandwidth(v int32) *GetVpcEndpointAttributeResponseBody {
	s.Bandwidth = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetConnectionStatus(v string) *GetVpcEndpointAttributeResponseBody {
	s.ConnectionStatus = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetCreateTime(v string) *GetVpcEndpointAttributeResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetCrossRegionBandwidth(v int32) *GetVpcEndpointAttributeResponseBody {
	s.CrossRegionBandwidth = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetEndpointBusinessStatus(v string) *GetVpcEndpointAttributeResponseBody {
	s.EndpointBusinessStatus = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetEndpointDescription(v string) *GetVpcEndpointAttributeResponseBody {
	s.EndpointDescription = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetEndpointDomain(v string) *GetVpcEndpointAttributeResponseBody {
	s.EndpointDomain = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetEndpointId(v string) *GetVpcEndpointAttributeResponseBody {
	s.EndpointId = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetEndpointName(v string) *GetVpcEndpointAttributeResponseBody {
	s.EndpointName = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetEndpointStatus(v string) *GetVpcEndpointAttributeResponseBody {
	s.EndpointStatus = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetEndpointType(v string) *GetVpcEndpointAttributeResponseBody {
	s.EndpointType = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetLinkType(v string) *GetVpcEndpointAttributeResponseBody {
	s.LinkType = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetPayer(v string) *GetVpcEndpointAttributeResponseBody {
	s.Payer = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetPolicyDocument(v string) *GetVpcEndpointAttributeResponseBody {
	s.PolicyDocument = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetProtectedEnabled(v bool) *GetVpcEndpointAttributeResponseBody {
	s.ProtectedEnabled = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetRegionId(v string) *GetVpcEndpointAttributeResponseBody {
	s.RegionId = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetRequestId(v string) *GetVpcEndpointAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetResourceConfigurationId(v string) *GetVpcEndpointAttributeResponseBody {
	s.ResourceConfigurationId = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetResourceGroupId(v string) *GetVpcEndpointAttributeResponseBody {
	s.ResourceGroupId = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetResourceOwner(v bool) *GetVpcEndpointAttributeResponseBody {
	s.ResourceOwner = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetServiceId(v string) *GetVpcEndpointAttributeResponseBody {
	s.ServiceId = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetServiceName(v string) *GetVpcEndpointAttributeResponseBody {
	s.ServiceName = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetServiceRegionId(v string) *GetVpcEndpointAttributeResponseBody {
	s.ServiceRegionId = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetVpcId(v string) *GetVpcEndpointAttributeResponseBody {
	s.VpcId = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetZoneAffinityEnabled(v bool) *GetVpcEndpointAttributeResponseBody {
	s.ZoneAffinityEnabled = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) SetZonePrivateIpAddressCount(v int64) *GetVpcEndpointAttributeResponseBody {
	s.ZonePrivateIpAddressCount = &v
	return s
}

func (s *GetVpcEndpointAttributeResponseBody) Validate() error {
	return dara.Validate(s)
}
