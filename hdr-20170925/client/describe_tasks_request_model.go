// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeTasksRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeTasksRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *DescribeTasksRequest
	GetSecurityToken() *string
	SetSitePairId(v string) *DescribeTasksRequest
	GetSitePairId() *string
	SetSortBy(v string) *DescribeTasksRequest
	GetSortBy() *string
}

type DescribeTasksRequest struct {
	// Page number of the paged query.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// Number of entries per page.
	//
	// example:
	//
	// 10
	PageSize      *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// ID of the site pair.
	//
	// example:
	//
	// s-000cm9ax8sh22u8r9gs0
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// Sort by creation time or update time.
	//
	// example:
	//
	// createdTime
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
}

func (s DescribeTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTasksRequest) GoString() string {
	return s.String()
}

func (s *DescribeTasksRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeTasksRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeTasksRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeTasksRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeTasksRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *DescribeTasksRequest) SetPageNumber(v int32) *DescribeTasksRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeTasksRequest) SetPageSize(v int32) *DescribeTasksRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeTasksRequest) SetSecurityToken(v string) *DescribeTasksRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeTasksRequest) SetSitePairId(v string) *DescribeTasksRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeTasksRequest) SetSortBy(v string) *DescribeTasksRequest {
	s.SortBy = &v
	return s
}

func (s *DescribeTasksRequest) Validate() error {
	return dara.Validate(s)
}
