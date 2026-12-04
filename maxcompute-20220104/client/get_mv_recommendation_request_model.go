// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int64) *GetMvRecommendationRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *GetMvRecommendationRequest
	GetPageSize() *int64
}

type GetMvRecommendationRequest struct {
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

func (s GetMvRecommendationRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationRequest) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetMvRecommendationRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetMvRecommendationRequest) SetPageNumber(v int64) *GetMvRecommendationRequest {
	s.PageNumber = &v
	return s
}

func (s *GetMvRecommendationRequest) SetPageSize(v int64) *GetMvRecommendationRequest {
	s.PageSize = &v
	return s
}

func (s *GetMvRecommendationRequest) Validate() error {
	return dara.Validate(s)
}
