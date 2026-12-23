// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcConnectionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilter(v *ListVpcConnectionsRequestFilter) *ListVpcConnectionsRequest
	GetFilter() *ListVpcConnectionsRequestFilter
	SetPageNumber(v int32) *ListVpcConnectionsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVpcConnectionsRequest
	GetPageSize() *int32
}

type ListVpcConnectionsRequest struct {
	// The filter conditions for the query.
	Filter *ListVpcConnectionsRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Struct"`
	// The current page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page for a paging query. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListVpcConnectionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVpcConnectionsRequest) GoString() string {
	return s.String()
}

func (s *ListVpcConnectionsRequest) GetFilter() *ListVpcConnectionsRequestFilter {
	return s.Filter
}

func (s *ListVpcConnectionsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVpcConnectionsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVpcConnectionsRequest) SetFilter(v *ListVpcConnectionsRequestFilter) *ListVpcConnectionsRequest {
	s.Filter = v
	return s
}

func (s *ListVpcConnectionsRequest) SetPageNumber(v int32) *ListVpcConnectionsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListVpcConnectionsRequest) SetPageSize(v int32) *ListVpcConnectionsRequest {
	s.PageSize = &v
	return s
}

func (s *ListVpcConnectionsRequest) Validate() error {
	if s.Filter != nil {
		if err := s.Filter.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListVpcConnectionsRequestFilter struct {
	// The VPC ID.
	//
	// example:
	//
	// vpc-xxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListVpcConnectionsRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s ListVpcConnectionsRequestFilter) GoString() string {
	return s.String()
}

func (s *ListVpcConnectionsRequestFilter) GetVpcId() *string {
	return s.VpcId
}

func (s *ListVpcConnectionsRequestFilter) SetVpcId(v string) *ListVpcConnectionsRequestFilter {
	s.VpcId = &v
	return s
}

func (s *ListVpcConnectionsRequestFilter) Validate() error {
	return dara.Validate(s)
}
