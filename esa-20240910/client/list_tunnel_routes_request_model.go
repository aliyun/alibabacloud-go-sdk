// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTunnelRoutesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListTunnelRoutesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListTunnelRoutesRequest
	GetPageSize() *int32
	SetRegion(v string) *ListTunnelRoutesRequest
	GetRegion() *string
	SetSortBy(v string) *ListTunnelRoutesRequest
	GetSortBy() *string
	SetSortOrder(v string) *ListTunnelRoutesRequest
	GetSortOrder() *string
	SetStatus(v string) *ListTunnelRoutesRequest
	GetStatus() *string
	SetType(v string) *ListTunnelRoutesRequest
	GetType() *string
	SetVpcTunnelId(v int64) *ListTunnelRoutesRequest
	GetVpcTunnelId() *int64
}

type ListTunnelRoutesRequest struct {
	// The page number, starting from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region where the cloud resource resides.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The field by which to sort the results. Valid values: CreateTime (creation time) and UpdateTime (update time). If you leave this parameter empty, the results are sorted by route ID. If the time values are the same, the results are sorted by route ID in the same direction.
	//
	// example:
	//
	// CreateTime
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The sort order. Valid values: asc (ascending) and desc (descending). Default value: desc. This parameter also applies to queries for a single tunnel and all routes under the account.
	//
	// example:
	//
	// desc
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
	// The status of the tunnel route.
	//
	// example:
	//
	// active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The type of the cloud resource.
	//
	// example:
	//
	// ECS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The ID of the VPC tunnel. If you leave this parameter empty, the routes of all tunnels under the current account are queried.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s ListTunnelRoutesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTunnelRoutesRequest) GoString() string {
	return s.String()
}

func (s *ListTunnelRoutesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListTunnelRoutesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTunnelRoutesRequest) GetRegion() *string {
	return s.Region
}

func (s *ListTunnelRoutesRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListTunnelRoutesRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *ListTunnelRoutesRequest) GetStatus() *string {
	return s.Status
}

func (s *ListTunnelRoutesRequest) GetType() *string {
	return s.Type
}

func (s *ListTunnelRoutesRequest) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *ListTunnelRoutesRequest) SetPageNumber(v int32) *ListTunnelRoutesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListTunnelRoutesRequest) SetPageSize(v int32) *ListTunnelRoutesRequest {
	s.PageSize = &v
	return s
}

func (s *ListTunnelRoutesRequest) SetRegion(v string) *ListTunnelRoutesRequest {
	s.Region = &v
	return s
}

func (s *ListTunnelRoutesRequest) SetSortBy(v string) *ListTunnelRoutesRequest {
	s.SortBy = &v
	return s
}

func (s *ListTunnelRoutesRequest) SetSortOrder(v string) *ListTunnelRoutesRequest {
	s.SortOrder = &v
	return s
}

func (s *ListTunnelRoutesRequest) SetStatus(v string) *ListTunnelRoutesRequest {
	s.Status = &v
	return s
}

func (s *ListTunnelRoutesRequest) SetType(v string) *ListTunnelRoutesRequest {
	s.Type = &v
	return s
}

func (s *ListTunnelRoutesRequest) SetVpcTunnelId(v int64) *ListTunnelRoutesRequest {
	s.VpcTunnelId = &v
	return s
}

func (s *ListTunnelRoutesRequest) Validate() error {
	return dara.Validate(s)
}
