// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcEndpointServicesByEndUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListVpcEndpointServicesByEndUserResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListVpcEndpointServicesByEndUserResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListVpcEndpointServicesByEndUserResponseBody
	GetRequestId() *string
	SetServices(v []*ListVpcEndpointServicesByEndUserResponseBodyServices) *ListVpcEndpointServicesByEndUserResponseBody
	GetServices() []*ListVpcEndpointServicesByEndUserResponseBodyServices
	SetTotalCount(v string) *ListVpcEndpointServicesByEndUserResponseBody
	GetTotalCount() *string
}

type ListVpcEndpointServicesByEndUserResponseBody struct {
	// The number of entries returned per page.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. Valid values:
	//
	// - If **NextToken*	- is empty, no next query is available.
	//
	// - If **NextToken*	- returns a value, the value indicates the token used to start the next query.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0ED8D006-F706-4D23-88ED-E11ED28DCAC0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The endpoint services.
	Services []*ListVpcEndpointServicesByEndUserResponseBodyServices `json:"Services,omitempty" xml:"Services,omitempty" type:"Repeated"`
	// The total number of entries.
	//
	// example:
	//
	// 29
	TotalCount *string `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListVpcEndpointServicesByEndUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListVpcEndpointServicesByEndUserResponseBody) GoString() string {
	return s.String()
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) GetServices() []*ListVpcEndpointServicesByEndUserResponseBodyServices {
	return s.Services
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) GetTotalCount() *string {
	return s.TotalCount
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) SetMaxResults(v int32) *ListVpcEndpointServicesByEndUserResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) SetNextToken(v string) *ListVpcEndpointServicesByEndUserResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) SetRequestId(v string) *ListVpcEndpointServicesByEndUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) SetServices(v []*ListVpcEndpointServicesByEndUserResponseBodyServices) *ListVpcEndpointServicesByEndUserResponseBody {
	s.Services = v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) SetTotalCount(v string) *ListVpcEndpointServicesByEndUserResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBody) Validate() error {
	if s.Services != nil {
		for _, item := range s.Services {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListVpcEndpointServicesByEndUserResponseBodyServices struct {
	// The IP version. Valid values:
	//
	// - **IPv4**: IPv4.
	//
	// - **DualStack**: dual-stack.
	//
	// example:
	//
	// IPv4
	AddressIpVersion *string `json:"AddressIpVersion,omitempty" xml:"AddressIpVersion,omitempty"`
	// Specifies whether to automatically accept endpoint connections. Valid values:
	//
	// - **true**: automatically accepts endpoint connections.
	//
	// - **false**: does not automatically accept endpoint connections.
	//
	// example:
	//
	// true
	AutoAcceptEnabled *bool `json:"AutoAcceptEnabled,omitempty" xml:"AutoAcceptEnabled,omitempty"`
	// The payer. Valid values:
	//
	// - **Endpoint**: the service consumer.
	//
	// - **EndpointService**: the service provider.
	//
	// example:
	//
	// Endpoint
	Payer *string `json:"Payer,omitempty" xml:"Payer,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmy*****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The domain name of the endpoint service that can be associated when you create an endpoint.
	//
	// example:
	//
	// epsrv-hp3vpx8yqxblby3i****.cn-huhehaote.privatelink.aliyuncs.com
	ServiceDomain *string `json:"ServiceDomain,omitempty" xml:"ServiceDomain,omitempty"`
	// The ID of the endpoint service that can be associated when you create an endpoint.
	//
	// example:
	//
	// epsrv-hp3vpx8yqxblby3i****
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
	// The name of the endpoint service that can be associated when you create an endpoint.
	//
	// example:
	//
	// com.aliyuncs.privatelink.cn-huhehaote.epsrv-hp3vpx8yqxblby3i****
	ServiceName *string `json:"ServiceName,omitempty" xml:"ServiceName,omitempty"`
	// The service resource type. Valid values:
	//
	// - **slb**: Classic Load Balancer (CLB).
	//
	// - **alb**: Application Load Balancer (ALB).
	//
	// - **nlb**: Network Load Balancer (NLB).
	//
	// - **gwlb**: Gateway Load Balancer (GWLB).
	//
	// example:
	//
	// slb
	ServiceResourceType *string `json:"ServiceResourceType,omitempty" xml:"ServiceResourceType,omitempty"`
	// Specifies whether the endpoint service supports IPv6. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// false
	ServiceSupportIPv6 *bool `json:"ServiceSupportIPv6,omitempty" xml:"ServiceSupportIPv6,omitempty"`
	// The endpoint type. Valid values:
	//
	// - **Interface**: interface endpoint. You can add Classic Load Balancer (CLB), Application Load Balancer (ALB), and Network Load Balancer (NLB) service resource types.
	//
	// - **GatewayLoadBalancer**: Gateway Load Balancer endpoint. You can add Gateway Load Balancer (GWLB) as a service resource.
	//
	// example:
	//
	// Interface
	ServiceType *string `json:"ServiceType,omitempty" xml:"ServiceType,omitempty"`
	// The list of tags.
	Tags []*ListVpcEndpointServicesByEndUserResponseBodyServicesTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// Specifies whether the endpoint service supports the endpoint policy. A value of true indicates that the policy is supported. A value of false indicates that the policy is not supported.
	VpcEndpointPolicySupported *bool `json:"VpcEndpointPolicySupported,omitempty" xml:"VpcEndpointPolicySupported,omitempty"`
	// Specifies whether nearest access is enabled for the endpoint domain name connected to the service. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// false
	ZoneAffinityEnabled *bool `json:"ZoneAffinityEnabled,omitempty" xml:"ZoneAffinityEnabled,omitempty"`
	// The zones of the endpoint service that can be associated when you create an endpoint.
	Zones []*string `json:"Zones,omitempty" xml:"Zones,omitempty" type:"Repeated"`
}

func (s ListVpcEndpointServicesByEndUserResponseBodyServices) String() string {
	return dara.Prettify(s)
}

func (s ListVpcEndpointServicesByEndUserResponseBodyServices) GoString() string {
	return s.String()
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetAddressIpVersion() *string {
	return s.AddressIpVersion
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetAutoAcceptEnabled() *bool {
	return s.AutoAcceptEnabled
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetPayer() *string {
	return s.Payer
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetServiceDomain() *string {
	return s.ServiceDomain
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetServiceId() *string {
	return s.ServiceId
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetServiceName() *string {
	return s.ServiceName
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetServiceResourceType() *string {
	return s.ServiceResourceType
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetServiceSupportIPv6() *bool {
	return s.ServiceSupportIPv6
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetServiceType() *string {
	return s.ServiceType
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetTags() []*ListVpcEndpointServicesByEndUserResponseBodyServicesTags {
	return s.Tags
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetVpcEndpointPolicySupported() *bool {
	return s.VpcEndpointPolicySupported
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetZoneAffinityEnabled() *bool {
	return s.ZoneAffinityEnabled
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) GetZones() []*string {
	return s.Zones
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetAddressIpVersion(v string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.AddressIpVersion = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetAutoAcceptEnabled(v bool) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.AutoAcceptEnabled = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetPayer(v string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.Payer = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetResourceGroupId(v string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.ResourceGroupId = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetServiceDomain(v string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.ServiceDomain = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetServiceId(v string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.ServiceId = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetServiceName(v string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.ServiceName = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetServiceResourceType(v string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.ServiceResourceType = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetServiceSupportIPv6(v bool) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.ServiceSupportIPv6 = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetServiceType(v string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.ServiceType = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetTags(v []*ListVpcEndpointServicesByEndUserResponseBodyServicesTags) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.Tags = v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetVpcEndpointPolicySupported(v bool) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.VpcEndpointPolicySupported = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetZoneAffinityEnabled(v bool) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.ZoneAffinityEnabled = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) SetZones(v []*string) *ListVpcEndpointServicesByEndUserResponseBodyServices {
	s.Zones = v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServices) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListVpcEndpointServicesByEndUserResponseBodyServicesTags struct {
	// The tag key of the instance.
	//
	// example:
	//
	// FinanceDept
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the instance.
	//
	// example:
	//
	// FinanceJoshua
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListVpcEndpointServicesByEndUserResponseBodyServicesTags) String() string {
	return dara.Prettify(s)
}

func (s ListVpcEndpointServicesByEndUserResponseBodyServicesTags) GoString() string {
	return s.String()
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServicesTags) GetKey() *string {
	return s.Key
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServicesTags) GetValue() *string {
	return s.Value
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServicesTags) SetKey(v string) *ListVpcEndpointServicesByEndUserResponseBodyServicesTags {
	s.Key = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServicesTags) SetValue(v string) *ListVpcEndpointServicesByEndUserResponseBodyServicesTags {
	s.Value = &v
	return s
}

func (s *ListVpcEndpointServicesByEndUserResponseBodyServicesTags) Validate() error {
	return dara.Validate(s)
}
