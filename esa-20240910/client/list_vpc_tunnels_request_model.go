// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcTunnelsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *ListVpcTunnelsRequest
	GetName() *string
	SetPageNumber(v int32) *ListVpcTunnelsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVpcTunnelsRequest
	GetPageSize() *int32
	SetSortBy(v string) *ListVpcTunnelsRequest
	GetSortBy() *string
	SetSortOrder(v string) *ListVpcTunnelsRequest
	GetSortOrder() *string
	SetStatus(v string) *ListVpcTunnelsRequest
	GetStatus() *string
}

type ListVpcTunnelsRequest struct {
	// The name of the VPC tunnel. Fuzzy matching is supported.
	//
	// example:
	//
	// my-vpc-tunnel
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Maximum value: 100. Default value: 20.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The field by which to sort the results. Valid values: CreateTime and UpdateTime. If you do not specify this parameter, the results are sorted by tunnel ID. If the time is the same, the results are sorted by tunnel ID in the same direction.
	//
	// example:
	//
	// CreateTime
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The sort order. Valid values: asc and desc. Default value: desc.
	//
	// example:
	//
	// desc
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
	// The status of the VPC tunnel.
	//
	// example:
	//
	// active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListVpcTunnelsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVpcTunnelsRequest) GoString() string {
	return s.String()
}

func (s *ListVpcTunnelsRequest) GetName() *string {
	return s.Name
}

func (s *ListVpcTunnelsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVpcTunnelsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVpcTunnelsRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListVpcTunnelsRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *ListVpcTunnelsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListVpcTunnelsRequest) SetName(v string) *ListVpcTunnelsRequest {
	s.Name = &v
	return s
}

func (s *ListVpcTunnelsRequest) SetPageNumber(v int32) *ListVpcTunnelsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListVpcTunnelsRequest) SetPageSize(v int32) *ListVpcTunnelsRequest {
	s.PageSize = &v
	return s
}

func (s *ListVpcTunnelsRequest) SetSortBy(v string) *ListVpcTunnelsRequest {
	s.SortBy = &v
	return s
}

func (s *ListVpcTunnelsRequest) SetSortOrder(v string) *ListVpcTunnelsRequest {
	s.SortOrder = &v
	return s
}

func (s *ListVpcTunnelsRequest) SetStatus(v string) *ListVpcTunnelsRequest {
	s.Status = &v
	return s
}

func (s *ListVpcTunnelsRequest) Validate() error {
	return dara.Validate(s)
}
