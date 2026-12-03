// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAvailableInstanceTypesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChargeType(v string) *DescribeAvailableInstanceTypesRequest
	GetChargeType() *string
	SetDiskType(v string) *DescribeAvailableInstanceTypesRequest
	GetDiskType() *string
	SetFilter(v string) *DescribeAvailableInstanceTypesRequest
	GetFilter() *string
	SetIoOptimized(v bool) *DescribeAvailableInstanceTypesRequest
	GetIoOptimized() *bool
	SetNetwork(v string) *DescribeAvailableInstanceTypesRequest
	GetNetwork() *string
	SetOrder(v string) *DescribeAvailableInstanceTypesRequest
	GetOrder() *string
	SetPageNumber(v int32) *DescribeAvailableInstanceTypesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeAvailableInstanceTypesRequest
	GetPageSize() *int32
	SetRegion(v string) *DescribeAvailableInstanceTypesRequest
	GetRegion() *string
	SetSecurityToken(v string) *DescribeAvailableInstanceTypesRequest
	GetSecurityToken() *string
	SetSortBy(v string) *DescribeAvailableInstanceTypesRequest
	GetSortBy() *string
	SetUserClient(v bool) *DescribeAvailableInstanceTypesRequest
	GetUserClient() *bool
	SetZoneId(v string) *DescribeAvailableInstanceTypesRequest
	GetZoneId() *string
}

type DescribeAvailableInstanceTypesRequest struct {
	// The billing method.
	//
	// example:
	//
	// PostPaid
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The disk type.
	//
	// This parameter is required.
	//
	// example:
	//
	// cloud_efficiency
	DiskType *string `json:"DiskType,omitempty" xml:"DiskType,omitempty"`
	// The query filter expression. Separate multiple expressions with semicolons (;). An expression consists of a key, an operator, and a value.
	//
	// Supported keys:
	//
	// 	- vcpu: the number of vCPUs of the instance type.
	//
	// 	- memory: the memory size of the instance type.
	//
	// Supported operators include <, <=, >, >=, and =. The value must be an integer.
	//
	// example:
	//
	// vcpu>=2;vcpu<16;memory>=4;
	Filter *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// Specifies whether the instance is I/O optimized.
	//
	// example:
	//
	// true
	IoOptimized *bool `json:"IoOptimized,omitempty" xml:"IoOptimized,omitempty"`
	// The network type.
	//
	// example:
	//
	// vpc
	Network *string `json:"Network,omitempty" xml:"Network,omitempty"`
	// The sort order.
	//
	// example:
	//
	// asc
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The page size.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	Region        *string `json:"Region,omitempty" xml:"Region,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The sort criterion.
	//
	// example:
	//
	// vcpu
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// Specifies whether to use the user role to query available instance types. By default, the Hybrid Disaster Recovery service account is used. You must enable this parameter to query specific whitelisted instance types.
	//
	// example:
	//
	// true
	UserClient *bool `json:"UserClient,omitempty" xml:"UserClient,omitempty"`
	// The zone ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing-g
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeAvailableInstanceTypesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAvailableInstanceTypesRequest) GoString() string {
	return s.String()
}

func (s *DescribeAvailableInstanceTypesRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *DescribeAvailableInstanceTypesRequest) GetDiskType() *string {
	return s.DiskType
}

func (s *DescribeAvailableInstanceTypesRequest) GetFilter() *string {
	return s.Filter
}

func (s *DescribeAvailableInstanceTypesRequest) GetIoOptimized() *bool {
	return s.IoOptimized
}

func (s *DescribeAvailableInstanceTypesRequest) GetNetwork() *string {
	return s.Network
}

func (s *DescribeAvailableInstanceTypesRequest) GetOrder() *string {
	return s.Order
}

func (s *DescribeAvailableInstanceTypesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeAvailableInstanceTypesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeAvailableInstanceTypesRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeAvailableInstanceTypesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeAvailableInstanceTypesRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *DescribeAvailableInstanceTypesRequest) GetUserClient() *bool {
	return s.UserClient
}

func (s *DescribeAvailableInstanceTypesRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeAvailableInstanceTypesRequest) SetChargeType(v string) *DescribeAvailableInstanceTypesRequest {
	s.ChargeType = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetDiskType(v string) *DescribeAvailableInstanceTypesRequest {
	s.DiskType = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetFilter(v string) *DescribeAvailableInstanceTypesRequest {
	s.Filter = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetIoOptimized(v bool) *DescribeAvailableInstanceTypesRequest {
	s.IoOptimized = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetNetwork(v string) *DescribeAvailableInstanceTypesRequest {
	s.Network = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetOrder(v string) *DescribeAvailableInstanceTypesRequest {
	s.Order = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetPageNumber(v int32) *DescribeAvailableInstanceTypesRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetPageSize(v int32) *DescribeAvailableInstanceTypesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetRegion(v string) *DescribeAvailableInstanceTypesRequest {
	s.Region = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetSecurityToken(v string) *DescribeAvailableInstanceTypesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetSortBy(v string) *DescribeAvailableInstanceTypesRequest {
	s.SortBy = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetUserClient(v bool) *DescribeAvailableInstanceTypesRequest {
	s.UserClient = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) SetZoneId(v string) *DescribeAvailableInstanceTypesRequest {
	s.ZoneId = &v
	return s
}

func (s *DescribeAvailableInstanceTypesRequest) Validate() error {
	return dara.Validate(s)
}
