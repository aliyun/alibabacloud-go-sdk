// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPoolsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListPoolsRequest
	GetMaxResults() *int32
	SetName(v string) *ListPoolsRequest
	GetName() *string
	SetNextToken(v string) *ListPoolsRequest
	GetNextToken() *string
	SetPageNumber(v int32) *ListPoolsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListPoolsRequest
	GetPageSize() *int32
	SetRegionId(v string) *ListPoolsRequest
	GetRegionId() *string
	SetStatus(v string) *ListPoolsRequest
	GetStatus() *string
}

type ListPoolsRequest struct {
	// The number of entries per page for cursor-based pagination. Default value: 10. Maximum value: 100. This parameter is used together with NextToken.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pool name filter for fuzzy match.
	//
	// example:
	//
	// newNameXXX
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The pagination cursor. Do not specify this parameter for the first query. For subsequent queries, use the NextToken value returned from the previous call. This parameter and PageNumber are mutually exclusive.
	//
	// example:
	//
	// a24c3a9cc8e6xxxx
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number. Default value: 1. This parameter and NextToken are mutually exclusive. PageNumber takes precedence.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100. This parameter is used together with PageNumber.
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
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The pool status filter. Valid values: Creating, Created, Stopping, Stopped, Resuming, and Deleting.
	//
	// example:
	//
	// Creating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListPoolsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPoolsRequest) GoString() string {
	return s.String()
}

func (s *ListPoolsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPoolsRequest) GetName() *string {
	return s.Name
}

func (s *ListPoolsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPoolsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListPoolsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListPoolsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListPoolsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListPoolsRequest) SetMaxResults(v int32) *ListPoolsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListPoolsRequest) SetName(v string) *ListPoolsRequest {
	s.Name = &v
	return s
}

func (s *ListPoolsRequest) SetNextToken(v string) *ListPoolsRequest {
	s.NextToken = &v
	return s
}

func (s *ListPoolsRequest) SetPageNumber(v int32) *ListPoolsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListPoolsRequest) SetPageSize(v int32) *ListPoolsRequest {
	s.PageSize = &v
	return s
}

func (s *ListPoolsRequest) SetRegionId(v string) *ListPoolsRequest {
	s.RegionId = &v
	return s
}

func (s *ListPoolsRequest) SetStatus(v string) *ListPoolsRequest {
	s.Status = &v
	return s
}

func (s *ListPoolsRequest) Validate() error {
	return dara.Validate(s)
}
