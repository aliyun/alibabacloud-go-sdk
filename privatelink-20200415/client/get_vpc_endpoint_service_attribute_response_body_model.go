// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVpcEndpointServiceAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAddressIpVersion(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetAddressIpVersion() *string
	SetAutoAcceptEnabled(v bool) *GetVpcEndpointServiceAttributeResponseBody
	GetAutoAcceptEnabled() *bool
	SetConnectBandwidth(v int32) *GetVpcEndpointServiceAttributeResponseBody
	GetConnectBandwidth() *int32
	SetCreateTime(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetCreateTime() *string
	SetMaxBandwidth(v int32) *GetVpcEndpointServiceAttributeResponseBody
	GetMaxBandwidth() *int32
	SetMinBandwidth(v int32) *GetVpcEndpointServiceAttributeResponseBody
	GetMinBandwidth() *int32
	SetPayer(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetPayer() *string
	SetRegionId(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetRegionId() *string
	SetRequestId(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetRequestId() *string
	SetResourceGroupId(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetResourceGroupId() *string
	SetServiceBusinessStatus(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceBusinessStatus() *string
	SetServiceDescription(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceDescription() *string
	SetServiceDomain(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceDomain() *string
	SetServiceId(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceId() *string
	SetServiceName(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceName() *string
	SetServiceResourceType(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceResourceType() *string
	SetServiceStatus(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceStatus() *string
	SetServiceSupportIPv6(v bool) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceSupportIPv6() *bool
	SetServiceType(v string) *GetVpcEndpointServiceAttributeResponseBody
	GetServiceType() *string
	SetSupportedRegionSet(v []*GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) *GetVpcEndpointServiceAttributeResponseBody
	GetSupportedRegionSet() []*GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet
	SetZoneAffinityEnabled(v bool) *GetVpcEndpointServiceAttributeResponseBody
	GetZoneAffinityEnabled() *bool
	SetZones(v []*string) *GetVpcEndpointServiceAttributeResponseBody
	GetZones() []*string
}

type GetVpcEndpointServiceAttributeResponseBody struct {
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
	// Specifies whether to automatically accept endpoint connections. Valid values:
	//
	// - **true**: Automatically accepts endpoint connections.
	//
	// - **false**: Does not automatically accept endpoint connections.
	//
	// example:
	//
	// true
	AutoAcceptEnabled *bool `json:"AutoAcceptEnabled,omitempty" xml:"AutoAcceptEnabled,omitempty"`
	// The default connection bandwidth. Unit: Mbps. Valid values: **100 to 10240**.
	//
	// example:
	//
	// 3072
	ConnectBandwidth *int32 `json:"ConnectBandwidth,omitempty" xml:"ConnectBandwidth,omitempty"`
	// The time when the endpoint service was created. The time is displayed in UTC and follows the ISO 8601 standard in the YYYY-MM-DDTHH:mm:ssZ format.
	//
	// example:
	//
	// 2020-01-02T19:11:12Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The maximum bandwidth of the endpoint connection. Unit: Mbps.
	//
	// example:
	//
	// 1024
	MaxBandwidth *int32 `json:"MaxBandwidth,omitempty" xml:"MaxBandwidth,omitempty"`
	// The minimum bandwidth of the endpoint connection. Unit: Mbps.
	//
	// example:
	//
	// 100
	MinBandwidth *int32 `json:"MinBandwidth,omitempty" xml:"MinBandwidth,omitempty"`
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
	// The region to which the endpoint service belongs.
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
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmy*****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The business status of the endpoint service. Valid values:
	//
	// - **Normal**: Normal.
	//
	// - **FinancialLocked**: Locked due to overdue payments.
	//
	// example:
	//
	// Normal
	ServiceBusinessStatus *string `json:"ServiceBusinessStatus,omitempty" xml:"ServiceBusinessStatus,omitempty"`
	// The description of the endpoint service.
	//
	// example:
	//
	// This is my EndpointService.
	ServiceDescription *string `json:"ServiceDescription,omitempty" xml:"ServiceDescription,omitempty"`
	// The service domain name of the endpoint service.
	//
	// example:
	//
	// epsrv-hp3vpx8yqxblby3i****.cn-huhehaote.privatelink.aliyuncs.com
	ServiceDomain *string `json:"ServiceDomain,omitempty" xml:"ServiceDomain,omitempty"`
	// The ID of the endpoint service.
	//
	// example:
	//
	// epsrv-hp3vpx8yqxblby3i****
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
	// The name of the endpoint service.
	//
	// example:
	//
	// com.aliyuncs.privatelink.cn-huhehaote.epsrv-hp3vpx8yqxblby3i****
	ServiceName *string `json:"ServiceName,omitempty" xml:"ServiceName,omitempty"`
	// The service resource type. Valid values:
	//
	// - **slb**: The service resource type is Classic Load Balancer (CLB).
	//
	// - **alb**: The service resource type is Application Load Balancer (ALB).
	//
	// - **nlb**: The service resource type is Network Load Balancer (NLB).
	//
	// - **gwlb**: The service resource type is Gateway Load Balancer (GWLB).
	//
	// example:
	//
	// slb
	ServiceResourceType *string `json:"ServiceResourceType,omitempty" xml:"ServiceResourceType,omitempty"`
	// The status of the endpoint service. Valid values:
	//
	// - **Creating**: Creating.
	//
	// - **Pending**: Updating.
	//
	// - **Active**: Active.
	//
	// - **Deleting**: Deleting.
	//
	// example:
	//
	// Active
	ServiceStatus *string `json:"ServiceStatus,omitempty" xml:"ServiceStatus,omitempty"`
	// Deprecated
	//
	// Specifies whether the endpoint service supports IPv6. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false*	- (default): No.
	//
	// example:
	//
	// false
	ServiceSupportIPv6 *bool `json:"ServiceSupportIPv6,omitempty" xml:"ServiceSupportIPv6,omitempty"`
	// The endpoint type. Valid values:
	//
	// - **Interface**: Interface endpoint. You can add service resource types such as Classic Load Balancer (CLB), Application Load Balancer (ALB), and Network Load Balancer (NLB).
	//
	// - **GatewayLoadBalancer**: Gateway Load Balancer endpoint (GWLBe). You can add Gateway Load Balancer (GWLB) as a service resource.
	//
	// example:
	//
	// Interface
	ServiceType *string `json:"ServiceType,omitempty" xml:"ServiceType,omitempty"`
	// The list of regions supported by the endpoint service. Service consumers can initiate endpoint connections from the regions in the list.
	SupportedRegionSet []*GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet `json:"SupportedRegionSet,omitempty" xml:"SupportedRegionSet,omitempty" type:"Repeated"`
	// Specifies whether zone affinity is enabled for the endpoint domain name. Valid values:
	//
	// - **true*	- (default): Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	ZoneAffinityEnabled *bool `json:"ZoneAffinityEnabled,omitempty" xml:"ZoneAffinityEnabled,omitempty"`
	// The list of zones to which the service resources belong.
	Zones []*string `json:"Zones,omitempty" xml:"Zones,omitempty" type:"Repeated"`
}

func (s GetVpcEndpointServiceAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVpcEndpointServiceAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetAddressIpVersion() *string {
	return s.AddressIpVersion
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetAutoAcceptEnabled() *bool {
	return s.AutoAcceptEnabled
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetConnectBandwidth() *int32 {
	return s.ConnectBandwidth
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetMaxBandwidth() *int32 {
	return s.MaxBandwidth
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetMinBandwidth() *int32 {
	return s.MinBandwidth
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetPayer() *string {
	return s.Payer
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceBusinessStatus() *string {
	return s.ServiceBusinessStatus
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceDescription() *string {
	return s.ServiceDescription
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceDomain() *string {
	return s.ServiceDomain
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceId() *string {
	return s.ServiceId
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceName() *string {
	return s.ServiceName
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceResourceType() *string {
	return s.ServiceResourceType
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceStatus() *string {
	return s.ServiceStatus
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceSupportIPv6() *bool {
	return s.ServiceSupportIPv6
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetServiceType() *string {
	return s.ServiceType
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetSupportedRegionSet() []*GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet {
	return s.SupportedRegionSet
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetZoneAffinityEnabled() *bool {
	return s.ZoneAffinityEnabled
}

func (s *GetVpcEndpointServiceAttributeResponseBody) GetZones() []*string {
	return s.Zones
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetAddressIpVersion(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.AddressIpVersion = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetAutoAcceptEnabled(v bool) *GetVpcEndpointServiceAttributeResponseBody {
	s.AutoAcceptEnabled = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetConnectBandwidth(v int32) *GetVpcEndpointServiceAttributeResponseBody {
	s.ConnectBandwidth = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetCreateTime(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetMaxBandwidth(v int32) *GetVpcEndpointServiceAttributeResponseBody {
	s.MaxBandwidth = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetMinBandwidth(v int32) *GetVpcEndpointServiceAttributeResponseBody {
	s.MinBandwidth = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetPayer(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.Payer = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetRegionId(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.RegionId = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetRequestId(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetResourceGroupId(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ResourceGroupId = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceBusinessStatus(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceBusinessStatus = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceDescription(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceDescription = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceDomain(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceDomain = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceId(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceId = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceName(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceName = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceResourceType(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceResourceType = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceStatus(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceStatus = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceSupportIPv6(v bool) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceSupportIPv6 = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetServiceType(v string) *GetVpcEndpointServiceAttributeResponseBody {
	s.ServiceType = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetSupportedRegionSet(v []*GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) *GetVpcEndpointServiceAttributeResponseBody {
	s.SupportedRegionSet = v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetZoneAffinityEnabled(v bool) *GetVpcEndpointServiceAttributeResponseBody {
	s.ZoneAffinityEnabled = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) SetZones(v []*string) *GetVpcEndpointServiceAttributeResponseBody {
	s.Zones = v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBody) Validate() error {
	if s.SupportedRegionSet != nil {
		for _, item := range s.SupportedRegionSet {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet struct {
	// The business status of the region supported by the endpoint service. Valid values:
	//
	// - **Normal**: Normal.
	//
	// - **FinancialLocked**: Locked due to overdue payments.
	//
	// example:
	//
	// Normal
	RegionBusinessStatus *string `json:"RegionBusinessStatus,omitempty" xml:"RegionBusinessStatus,omitempty"`
	// The status of the region supported by the endpoint service. Valid values:
	//
	// - **Pending**: Updating.
	//
	// - **Available**: Available.
	//
	// - **Deleting**: Deleting.
	//
	// - **Failed**: Failed.
	//
	// - **Closed**: Closed.
	//
	// example:
	//
	// Available
	RegionServiceStatus *string `json:"RegionServiceStatus,omitempty" xml:"RegionServiceStatus,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated. To obtain the ID of the region supported by the endpoint service, refer to SupportedRegionId.
	//
	// example:
	//
	// cn-wulanchabu
	ServiceRegionId *string `json:"ServiceRegionId,omitempty" xml:"ServiceRegionId,omitempty"`
	// The ID of the region supported by the endpoint service.
	//
	// example:
	//
	// cn-hangzhou
	SupportedRegionId *string `json:"SupportedRegionId,omitempty" xml:"SupportedRegionId,omitempty"`
}

func (s GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) String() string {
	return dara.Prettify(s)
}

func (s GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) GoString() string {
	return s.String()
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) GetRegionBusinessStatus() *string {
	return s.RegionBusinessStatus
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) GetRegionServiceStatus() *string {
	return s.RegionServiceStatus
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) GetServiceRegionId() *string {
	return s.ServiceRegionId
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) GetSupportedRegionId() *string {
	return s.SupportedRegionId
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) SetRegionBusinessStatus(v string) *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet {
	s.RegionBusinessStatus = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) SetRegionServiceStatus(v string) *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet {
	s.RegionServiceStatus = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) SetServiceRegionId(v string) *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet {
	s.ServiceRegionId = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) SetSupportedRegionId(v string) *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet {
	s.SupportedRegionId = &v
	return s
}

func (s *GetVpcEndpointServiceAttributeResponseBodySupportedRegionSet) Validate() error {
	return dara.Validate(s)
}
