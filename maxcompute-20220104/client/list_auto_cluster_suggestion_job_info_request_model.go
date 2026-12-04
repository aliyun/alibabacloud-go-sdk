// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionJobInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDate(v string) *ListAutoClusterSuggestionJobInfoRequest
	GetDate() *string
	SetPageNumber(v int64) *ListAutoClusterSuggestionJobInfoRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAutoClusterSuggestionJobInfoRequest
	GetPageSize() *int64
	SetSchema(v string) *ListAutoClusterSuggestionJobInfoRequest
	GetSchema() *string
}

type ListAutoClusterSuggestionJobInfoRequest struct {
	// The date of the analysis batch in the yyyyMMdd format. If this parameter is not specified, the latest batch of the corresponding dataset is used.
	//
	// example:
	//
	// 20251123
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s ListAutoClusterSuggestionJobInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionJobInfoRequest) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionJobInfoRequest) GetDate() *string {
	return s.Date
}

func (s *ListAutoClusterSuggestionJobInfoRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterSuggestionJobInfoRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterSuggestionJobInfoRequest) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoClusterSuggestionJobInfoRequest) SetDate(v string) *ListAutoClusterSuggestionJobInfoRequest {
	s.Date = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoRequest) SetPageNumber(v int64) *ListAutoClusterSuggestionJobInfoRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoRequest) SetPageSize(v int64) *ListAutoClusterSuggestionJobInfoRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoRequest) SetSchema(v string) *ListAutoClusterSuggestionJobInfoRequest {
	s.Schema = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoRequest) Validate() error {
	return dara.Validate(s)
}
