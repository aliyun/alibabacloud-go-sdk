// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationJobInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *ListMvRecommendationJobInfoRequest
	GetFrom() *string
	SetPageNumber(v int64) *ListMvRecommendationJobInfoRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListMvRecommendationJobInfoRequest
	GetPageSize() *int64
}

type ListMvRecommendationJobInfoRequest struct {
	// The start date for job statistics, inclusive. If this parameter is not specified, the query starts from 5 days before the current date. The format is yyyyMMdd.
	//
	// example:
	//
	// 20261120
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. The value must be a positive integer. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
}

func (s ListMvRecommendationJobInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationJobInfoRequest) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationJobInfoRequest) GetFrom() *string {
	return s.From
}

func (s *ListMvRecommendationJobInfoRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMvRecommendationJobInfoRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMvRecommendationJobInfoRequest) SetFrom(v string) *ListMvRecommendationJobInfoRequest {
	s.From = &v
	return s
}

func (s *ListMvRecommendationJobInfoRequest) SetPageNumber(v int64) *ListMvRecommendationJobInfoRequest {
	s.PageNumber = &v
	return s
}

func (s *ListMvRecommendationJobInfoRequest) SetPageSize(v int64) *ListMvRecommendationJobInfoRequest {
	s.PageSize = &v
	return s
}

func (s *ListMvRecommendationJobInfoRequest) Validate() error {
	return dara.Validate(s)
}
