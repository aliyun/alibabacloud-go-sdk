// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListParameterVersionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *ListParameterVersionsRequest
	GetId() *int64
	SetPageNumber(v int32) *ListParameterVersionsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListParameterVersionsRequest
	GetPageSize() *int32
	SetSortBy(v string) *ListParameterVersionsRequest
	GetSortBy() *string
}

type ListParameterVersionsRequest struct {
	// The ID of the parameter whose version records you want to query. You can obtain the ID from the `PagingInfo.Parameters[].Id` field in the response of the [ListParameters](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListParameters) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sort order by version number. Valid values:
	//
	// - `Version Desc`: descending order.
	//
	// - `Version Asc`: ascending order.
	//
	// If you omit this parameter or specify only `Version`, the versions are sorted in descending order.
	//
	// example:
	//
	// Version Desc
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
}

func (s ListParameterVersionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListParameterVersionsRequest) GoString() string {
	return s.String()
}

func (s *ListParameterVersionsRequest) GetId() *int64 {
	return s.Id
}

func (s *ListParameterVersionsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListParameterVersionsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListParameterVersionsRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListParameterVersionsRequest) SetId(v int64) *ListParameterVersionsRequest {
	s.Id = &v
	return s
}

func (s *ListParameterVersionsRequest) SetPageNumber(v int32) *ListParameterVersionsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListParameterVersionsRequest) SetPageSize(v int32) *ListParameterVersionsRequest {
	s.PageSize = &v
	return s
}

func (s *ListParameterVersionsRequest) SetSortBy(v string) *ListParameterVersionsRequest {
	s.SortBy = &v
	return s
}

func (s *ListParameterVersionsRequest) Validate() error {
	return dara.Validate(s)
}
