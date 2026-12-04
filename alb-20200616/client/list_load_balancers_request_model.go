// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoadBalancersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressIpVersion(v string) *ListLoadBalancersRequest
	GetAddressIpVersion() *string
	SetAddressType(v string) *ListLoadBalancersRequest
	GetAddressType() *string
	SetDNSName(v string) *ListLoadBalancersRequest
	GetDNSName() *string
	SetIpv6AddressType(v string) *ListLoadBalancersRequest
	GetIpv6AddressType() *string
	SetLoadBalancerBussinessStatus(v string) *ListLoadBalancersRequest
	GetLoadBalancerBussinessStatus() *string
	SetLoadBalancerIds(v []*string) *ListLoadBalancersRequest
	GetLoadBalancerIds() []*string
	SetLoadBalancerNames(v []*string) *ListLoadBalancersRequest
	GetLoadBalancerNames() []*string
	SetLoadBalancerStatus(v string) *ListLoadBalancersRequest
	GetLoadBalancerStatus() *string
	SetMaxResults(v int32) *ListLoadBalancersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListLoadBalancersRequest
	GetNextToken() *string
	SetPayType(v string) *ListLoadBalancersRequest
	GetPayType() *string
	SetResourceGroupId(v string) *ListLoadBalancersRequest
	GetResourceGroupId() *string
	SetTag(v []*ListLoadBalancersRequestTag) *ListLoadBalancersRequest
	GetTag() []*ListLoadBalancersRequestTag
	SetVpcIds(v []*string) *ListLoadBalancersRequest
	GetVpcIds() []*string
	SetZoneId(v string) *ListLoadBalancersRequest
	GetZoneId() *string
}

type ListLoadBalancersRequest struct {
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
	// The address type of the instance. Valid values:
	//
	// - **Internet**: The load balancing has a public IP address. The DNS domain name is parsed to the public IP address, so it can be accessed in the public network environment.
	//
	// - **Intranet**: The load balancing has only a private IP address. The DNS domain name is parsed to the private IP address, so it can only be accessed in the internal network environment of the VPC where the load balancing resides.
	//
	// example:
	//
	// Intranet
	AddressType *string `json:"AddressType,omitempty" xml:"AddressType,omitempty"`
	// The DNS domain name.
	//
	// example:
	//
	// alb-95qnr2itwu9orb****.cn-hangzhou.alb.aliyuncs.com
	DNSName *string `json:"DNSName,omitempty" xml:"DNSName,omitempty"`
	// The IPv6 address type of the application load balancing instance. Valid values:
	//
	// - **Internet**: The load balancing has a public IP address. The DNS domain name is parsed to the public IP address, so it can be accessed in the public network environment.
	//
	// - **Intranet**: The load balancing has only a private IP address. The DNS domain name is parsed to the private IP address, so it can only be accessed in the internal network environment of the VPC where the load balancing resides.
	//
	// example:
	//
	// Intranet
	Ipv6AddressType *string `json:"Ipv6AddressType,omitempty" xml:"Ipv6AddressType,omitempty"`
	// The business status of the application load balancing instance. Valid values:
	//
	// - **Abnormal**: Abnormal.
	//
	// - **Normal**: Normal.
	//
	// example:
	//
	// Normal
	LoadBalancerBussinessStatus *string `json:"LoadBalancerBussinessStatus,omitempty" xml:"LoadBalancerBussinessStatus,omitempty"`
	// The IDs of the instances. You can specify up to 20 application load balancing instance IDs.
	LoadBalancerIds []*string `json:"LoadBalancerIds,omitempty" xml:"LoadBalancerIds,omitempty" type:"Repeated"`
	// The names of the instances. You can specify up to 10 instance names.
	LoadBalancerNames []*string `json:"LoadBalancerNames,omitempty" xml:"LoadBalancerNames,omitempty" type:"Repeated"`
	// The instance status of the application load balancing instance. Valid values:
	//
	// - **Inactive**: The instance is stopped and listeners no longer forward traffic.
	//
	// - **Active**: The instance is running.
	//
	// - **Provisioning**: The instance is being created.
	//
	// - **Configuring**: Upgrade/Downgrade in progress.
	//
	// - **CreateFailed**: The instance failed to be created. In this case, no fees are generated and the instance can only be deleted. By default, the system cleans up instances that failed to be created within the last 24 hours.
	//
	// example:
	//
	// Active
	LoadBalancerStatus *string `json:"LoadBalancerStatus,omitempty" xml:"LoadBalancerStatus,omitempty"`
	// The number of entries to return per page. Valid values: **1*	- to **100**. Default value: **20**.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token for the next query. Valid values:
	//
	// - Leave this parameter empty for the first query or when no next query is required.
	//
	// - If a next query is required, set the value to the **NextToken*	- value returned in the previous API call.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The billing method of the instance. Valid values:
	//
	// **PostPay*	- (default value): pay-as-you-go billing method.
	//
	// example:
	//
	// PostPay
	PayType *string `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmxazb4ph****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The instance label.
	Tag []*ListLoadBalancersRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The IDs of the VPCs to which the application load balancing instances belong. You can specify up to 10 VPC IDs.
	VpcIds []*string `json:"VpcIds,omitempty" xml:"VpcIds,omitempty" type:"Repeated"`
	// The ID of the active zone where the application load balancing instance resides.
	//
	// You can invoke the [DescribeZones](https://help.aliyun.com/document_detail/189196.html) operation to query the active zone information corresponding to the active zone ID.
	//
	// example:
	//
	// cn-hangzhou-a
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s ListLoadBalancersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLoadBalancersRequest) GoString() string {
	return s.String()
}

func (s *ListLoadBalancersRequest) GetAddressIpVersion() *string {
	return s.AddressIpVersion
}

func (s *ListLoadBalancersRequest) GetAddressType() *string {
	return s.AddressType
}

func (s *ListLoadBalancersRequest) GetDNSName() *string {
	return s.DNSName
}

func (s *ListLoadBalancersRequest) GetIpv6AddressType() *string {
	return s.Ipv6AddressType
}

func (s *ListLoadBalancersRequest) GetLoadBalancerBussinessStatus() *string {
	return s.LoadBalancerBussinessStatus
}

func (s *ListLoadBalancersRequest) GetLoadBalancerIds() []*string {
	return s.LoadBalancerIds
}

func (s *ListLoadBalancersRequest) GetLoadBalancerNames() []*string {
	return s.LoadBalancerNames
}

func (s *ListLoadBalancersRequest) GetLoadBalancerStatus() *string {
	return s.LoadBalancerStatus
}

func (s *ListLoadBalancersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListLoadBalancersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListLoadBalancersRequest) GetPayType() *string {
	return s.PayType
}

func (s *ListLoadBalancersRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListLoadBalancersRequest) GetTag() []*ListLoadBalancersRequestTag {
	return s.Tag
}

func (s *ListLoadBalancersRequest) GetVpcIds() []*string {
	return s.VpcIds
}

func (s *ListLoadBalancersRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *ListLoadBalancersRequest) SetAddressIpVersion(v string) *ListLoadBalancersRequest {
	s.AddressIpVersion = &v
	return s
}

func (s *ListLoadBalancersRequest) SetAddressType(v string) *ListLoadBalancersRequest {
	s.AddressType = &v
	return s
}

func (s *ListLoadBalancersRequest) SetDNSName(v string) *ListLoadBalancersRequest {
	s.DNSName = &v
	return s
}

func (s *ListLoadBalancersRequest) SetIpv6AddressType(v string) *ListLoadBalancersRequest {
	s.Ipv6AddressType = &v
	return s
}

func (s *ListLoadBalancersRequest) SetLoadBalancerBussinessStatus(v string) *ListLoadBalancersRequest {
	s.LoadBalancerBussinessStatus = &v
	return s
}

func (s *ListLoadBalancersRequest) SetLoadBalancerIds(v []*string) *ListLoadBalancersRequest {
	s.LoadBalancerIds = v
	return s
}

func (s *ListLoadBalancersRequest) SetLoadBalancerNames(v []*string) *ListLoadBalancersRequest {
	s.LoadBalancerNames = v
	return s
}

func (s *ListLoadBalancersRequest) SetLoadBalancerStatus(v string) *ListLoadBalancersRequest {
	s.LoadBalancerStatus = &v
	return s
}

func (s *ListLoadBalancersRequest) SetMaxResults(v int32) *ListLoadBalancersRequest {
	s.MaxResults = &v
	return s
}

func (s *ListLoadBalancersRequest) SetNextToken(v string) *ListLoadBalancersRequest {
	s.NextToken = &v
	return s
}

func (s *ListLoadBalancersRequest) SetPayType(v string) *ListLoadBalancersRequest {
	s.PayType = &v
	return s
}

func (s *ListLoadBalancersRequest) SetResourceGroupId(v string) *ListLoadBalancersRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListLoadBalancersRequest) SetTag(v []*ListLoadBalancersRequestTag) *ListLoadBalancersRequest {
	s.Tag = v
	return s
}

func (s *ListLoadBalancersRequest) SetVpcIds(v []*string) *ListLoadBalancersRequest {
	s.VpcIds = v
	return s
}

func (s *ListLoadBalancersRequest) SetZoneId(v string) *ListLoadBalancersRequest {
	s.ZoneId = &v
	return s
}

func (s *ListLoadBalancersRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLoadBalancersRequestTag struct {
	// The tag key of the instance. You can specify up to 20 tag keys. The tag key cannot be an empty string.
	//
	// The tag key can be up to 64 characters in length and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// example:
	//
	// KeyTest
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the instance. You can specify up to 20 tag values. The tag value can be an empty string.
	//
	// The tag value can be up to 128 characters in length and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// example:
	//
	// alueTest
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListLoadBalancersRequestTag) String() string {
	return dara.Prettify(s)
}

func (s ListLoadBalancersRequestTag) GoString() string {
	return s.String()
}

func (s *ListLoadBalancersRequestTag) GetKey() *string {
	return s.Key
}

func (s *ListLoadBalancersRequestTag) GetValue() *string {
	return s.Value
}

func (s *ListLoadBalancersRequestTag) SetKey(v string) *ListLoadBalancersRequestTag {
	s.Key = &v
	return s
}

func (s *ListLoadBalancersRequestTag) SetValue(v string) *ListLoadBalancersRequestTag {
	s.Value = &v
	return s
}

func (s *ListLoadBalancersRequestTag) Validate() error {
	return dara.Validate(s)
}
