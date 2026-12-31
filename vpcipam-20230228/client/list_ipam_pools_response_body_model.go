// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIpamPoolsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCount(v int64) *ListIpamPoolsResponseBody
	GetCount() *int64
	SetIpamPools(v []*ListIpamPoolsResponseBodyIpamPools) *ListIpamPoolsResponseBody
	GetIpamPools() []*ListIpamPoolsResponseBodyIpamPools
	SetMaxResults(v int64) *ListIpamPoolsResponseBody
	GetMaxResults() *int64
	SetNextToken(v string) *ListIpamPoolsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListIpamPoolsResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *ListIpamPoolsResponseBody
	GetTotalCount() *int64
}

type ListIpamPoolsResponseBody struct {
	// The number of entries returned for the paginated query.
	//
	// example:
	//
	// 10
	Count *int64 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The IPAM pools.
	IpamPools []*ListIpamPoolsResponseBodyIpamPools `json:"IpamPools,omitempty" xml:"IpamPools,omitempty" type:"Repeated"`
	// The maximum number of entries to return for a paginated query. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. Valid values:
	//
	// - If **NextToken*	- is empty, no next query is required.
	//
	// - If **NextToken*	- returns a value, the value indicates the token for the next query.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// B54867DE-83DC-56B4-A57E-69A03119D0B1
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of queried entries.
	//
	// example:
	//
	// 1000
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListIpamPoolsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIpamPoolsResponseBody) GoString() string {
	return s.String()
}

func (s *ListIpamPoolsResponseBody) GetCount() *int64 {
	return s.Count
}

func (s *ListIpamPoolsResponseBody) GetIpamPools() []*ListIpamPoolsResponseBodyIpamPools {
	return s.IpamPools
}

func (s *ListIpamPoolsResponseBody) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListIpamPoolsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIpamPoolsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIpamPoolsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListIpamPoolsResponseBody) SetCount(v int64) *ListIpamPoolsResponseBody {
	s.Count = &v
	return s
}

func (s *ListIpamPoolsResponseBody) SetIpamPools(v []*ListIpamPoolsResponseBodyIpamPools) *ListIpamPoolsResponseBody {
	s.IpamPools = v
	return s
}

func (s *ListIpamPoolsResponseBody) SetMaxResults(v int64) *ListIpamPoolsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListIpamPoolsResponseBody) SetNextToken(v string) *ListIpamPoolsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListIpamPoolsResponseBody) SetRequestId(v string) *ListIpamPoolsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIpamPoolsResponseBody) SetTotalCount(v int64) *ListIpamPoolsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListIpamPoolsResponseBody) Validate() error {
	if s.IpamPools != nil {
		for _, item := range s.IpamPools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListIpamPoolsResponseBodyIpamPools struct {
	// The default network mask allocated from the IPAM pool.
	//
	// example:
	//
	// 28
	AllocationDefaultCidrMask *int32 `json:"AllocationDefaultCidrMask,omitempty" xml:"AllocationDefaultCidrMask,omitempty"`
	// The maximum network mask allocated from the IPAM pool.
	//
	// example:
	//
	// 32
	AllocationMaxCidrMask *int32 `json:"AllocationMaxCidrMask,omitempty" xml:"AllocationMaxCidrMask,omitempty"`
	// The minimum network mask allocated from the IPAM pool.
	//
	// example:
	//
	// 8
	AllocationMinCidrMask *int32 `json:"AllocationMinCidrMask,omitempty" xml:"AllocationMinCidrMask,omitempty"`
	// Indicates whether the automatic import feature is enabled for the pool.
	//
	// example:
	//
	// true
	AutoImport *bool `json:"AutoImport,omitempty" xml:"AutoImport,omitempty"`
	// The preset CIDR blocks of the pool.
	Cidrs []*string `json:"Cidrs,omitempty" xml:"Cidrs,omitempty" type:"Repeated"`
	// The time when the IPAM pool was created. The time follows the ISO 8601 standard in the UTC time zone.
	//
	// example:
	//
	// 2023-04-19T16:49:01Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// Indicates whether the IPAM pool has subpools. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// true
	HasSubPool *bool `json:"HasSubPool,omitempty" xml:"HasSubPool,omitempty"`
	// The IP version.
	//
	// example:
	//
	// IPv4
	IpVersion *string `json:"IpVersion,omitempty" xml:"IpVersion,omitempty"`
	// The instance ID of the IPAM.
	//
	// example:
	//
	// ipam-b5mtlx3q7xcnyr****
	IpamId *string `json:"IpamId,omitempty" xml:"IpamId,omitempty"`
	// The description of the IPAM pool.
	//
	// example:
	//
	// test description
	IpamPoolDescription *string `json:"IpamPoolDescription,omitempty" xml:"IpamPoolDescription,omitempty"`
	// The instance ID of the IPAM pool.
	//
	// example:
	//
	// ipam-pool-6rcq3tobayc20t****
	IpamPoolId *string `json:"IpamPoolId,omitempty" xml:"IpamPoolId,omitempty"`
	// The name of the IPAM pool.
	//
	// example:
	//
	// test
	IpamPoolName *string `json:"IpamPoolName,omitempty" xml:"IpamPoolName,omitempty"`
	// The hosted region of the IPAM instance to which the queried IPAM pool belongs.
	//
	// example:
	//
	// cn-hangzhou
	IpamRegionId *string `json:"IpamRegionId,omitempty" xml:"IpamRegionId,omitempty"`
	// The instance ID of the IPAM scope.
	//
	// example:
	//
	// ipam-scope-glfmcyldpm8lsy****
	IpamScopeId *string `json:"IpamScopeId,omitempty" xml:"IpamScopeId,omitempty"`
	// The scope type of the IPAM scope. Valid values:
	//
	// - **public**: public network.
	//
	// - **private**: private network.
	//
	// example:
	//
	// private
	IpamScopeType *string `json:"IpamScopeType,omitempty" xml:"IpamScopeType,omitempty"`
	// The ISP type of the IPv6 CIDR block.
	//
	// example:
	//
	// BGP
	Ipv6Isp *string `json:"Ipv6Isp,omitempty" xml:"Ipv6Isp,omitempty"`
	// The network border group of the IPv6 CIDR block. This parameter takes effect only for public IPv6 pools.
	//
	// example:
	//
	// cn-hangzhou
	Ipv6NetworkBorderGroup *string `json:"Ipv6NetworkBorderGroup,omitempty" xml:"Ipv6NetworkBorderGroup,omitempty"`
	// Specifies whether the IPAM pool is shared.
	//
	// example:
	//
	// true
	IsShared *bool `json:"IsShared,omitempty" xml:"IsShared,omitempty"`
	// The Alibaba Cloud account ID of the owner of the IPAM pool.
	//
	// example:
	//
	// 1210123456******
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The depth of the IPAM pool. Valid values: **0*	- to **10**.
	//
	// example:
	//
	// 2
	PoolDepth *int32 `json:"PoolDepth,omitempty" xml:"PoolDepth,omitempty"`
	// The ID of the region where the queried IPAM pool takes effect.
	//
	// example:
	//
	// cn-hangzhou
	PoolRegionId *string `json:"PoolRegionId,omitempty" xml:"PoolRegionId,omitempty"`
	// The region ID of the request.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the IPAM pool belongs.
	//
	// example:
	//
	// rg-acfmxazb4ph6aiy****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The instance ID of the source IPAM pool.
	//
	// example:
	//
	// ipam-pool-lfnwi4jok1ss0g****
	SourceIpamPoolId *string `json:"SourceIpamPoolId,omitempty" xml:"SourceIpamPoolId,omitempty"`
	// The status of the IPAM pool. Valid values:
	//
	// - **Creating**: The pool is being created.
	//
	// - **Created**: The pool is created.
	//
	// - **Modifying**: The pool is being modified.
	//
	// - **Deleting**: The pool is being deleted.
	//
	// - **Deleted**: The pool is deleted.
	//
	// example:
	//
	// Created
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tag list.
	Tags []*ListIpamPoolsResponseBodyIpamPoolsTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s ListIpamPoolsResponseBodyIpamPools) String() string {
	return dara.Prettify(s)
}

func (s ListIpamPoolsResponseBodyIpamPools) GoString() string {
	return s.String()
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetAllocationDefaultCidrMask() *int32 {
	return s.AllocationDefaultCidrMask
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetAllocationMaxCidrMask() *int32 {
	return s.AllocationMaxCidrMask
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetAllocationMinCidrMask() *int32 {
	return s.AllocationMinCidrMask
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetAutoImport() *bool {
	return s.AutoImport
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetCidrs() []*string {
	return s.Cidrs
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetHasSubPool() *bool {
	return s.HasSubPool
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpVersion() *string {
	return s.IpVersion
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpamId() *string {
	return s.IpamId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpamPoolDescription() *string {
	return s.IpamPoolDescription
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpamPoolId() *string {
	return s.IpamPoolId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpamPoolName() *string {
	return s.IpamPoolName
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpamRegionId() *string {
	return s.IpamRegionId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpamScopeId() *string {
	return s.IpamScopeId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpamScopeType() *string {
	return s.IpamScopeType
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpv6Isp() *string {
	return s.Ipv6Isp
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIpv6NetworkBorderGroup() *string {
	return s.Ipv6NetworkBorderGroup
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetIsShared() *bool {
	return s.IsShared
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetPoolDepth() *int32 {
	return s.PoolDepth
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetPoolRegionId() *string {
	return s.PoolRegionId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetRegionId() *string {
	return s.RegionId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetSourceIpamPoolId() *string {
	return s.SourceIpamPoolId
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetStatus() *string {
	return s.Status
}

func (s *ListIpamPoolsResponseBodyIpamPools) GetTags() []*ListIpamPoolsResponseBodyIpamPoolsTags {
	return s.Tags
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetAllocationDefaultCidrMask(v int32) *ListIpamPoolsResponseBodyIpamPools {
	s.AllocationDefaultCidrMask = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetAllocationMaxCidrMask(v int32) *ListIpamPoolsResponseBodyIpamPools {
	s.AllocationMaxCidrMask = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetAllocationMinCidrMask(v int32) *ListIpamPoolsResponseBodyIpamPools {
	s.AllocationMinCidrMask = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetAutoImport(v bool) *ListIpamPoolsResponseBodyIpamPools {
	s.AutoImport = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetCidrs(v []*string) *ListIpamPoolsResponseBodyIpamPools {
	s.Cidrs = v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetCreateTime(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.CreateTime = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetHasSubPool(v bool) *ListIpamPoolsResponseBodyIpamPools {
	s.HasSubPool = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpVersion(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.IpVersion = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpamId(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.IpamId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpamPoolDescription(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.IpamPoolDescription = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpamPoolId(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.IpamPoolId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpamPoolName(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.IpamPoolName = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpamRegionId(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.IpamRegionId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpamScopeId(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.IpamScopeId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpamScopeType(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.IpamScopeType = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpv6Isp(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.Ipv6Isp = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIpv6NetworkBorderGroup(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.Ipv6NetworkBorderGroup = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetIsShared(v bool) *ListIpamPoolsResponseBodyIpamPools {
	s.IsShared = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetOwnerId(v int64) *ListIpamPoolsResponseBodyIpamPools {
	s.OwnerId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetPoolDepth(v int32) *ListIpamPoolsResponseBodyIpamPools {
	s.PoolDepth = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetPoolRegionId(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.PoolRegionId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetRegionId(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.RegionId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetResourceGroupId(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.ResourceGroupId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetSourceIpamPoolId(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.SourceIpamPoolId = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetStatus(v string) *ListIpamPoolsResponseBodyIpamPools {
	s.Status = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) SetTags(v []*ListIpamPoolsResponseBodyIpamPoolsTags) *ListIpamPoolsResponseBodyIpamPools {
	s.Tags = v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPools) Validate() error {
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

type ListIpamPoolsResponseBodyIpamPoolsTags struct {
	// The tag key.
	//
	// example:
	//
	// FinanceDept
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// FinanceJoshua
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListIpamPoolsResponseBodyIpamPoolsTags) String() string {
	return dara.Prettify(s)
}

func (s ListIpamPoolsResponseBodyIpamPoolsTags) GoString() string {
	return s.String()
}

func (s *ListIpamPoolsResponseBodyIpamPoolsTags) GetKey() *string {
	return s.Key
}

func (s *ListIpamPoolsResponseBodyIpamPoolsTags) GetValue() *string {
	return s.Value
}

func (s *ListIpamPoolsResponseBodyIpamPoolsTags) SetKey(v string) *ListIpamPoolsResponseBodyIpamPoolsTags {
	s.Key = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPoolsTags) SetValue(v string) *ListIpamPoolsResponseBodyIpamPoolsTags {
	s.Value = &v
	return s
}

func (s *ListIpamPoolsResponseBodyIpamPoolsTags) Validate() error {
	return dara.Validate(s)
}
