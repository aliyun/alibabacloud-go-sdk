// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPlansRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeRecoveryPlansRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeRecoveryPlansRequest
	GetPageSize() *int32
	SetSitePairId(v string) *DescribeRecoveryPlansRequest
	GetSitePairId() *string
}

type DescribeRecoveryPlansRequest struct {
	// The page number settings for paging in a paged query. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page settings for paging in a paged query. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-0005qxusucbii5ab6wuj
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s DescribeRecoveryPlansRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPlansRequest) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPlansRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeRecoveryPlansRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeRecoveryPlansRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeRecoveryPlansRequest) SetPageNumber(v int32) *DescribeRecoveryPlansRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeRecoveryPlansRequest) SetPageSize(v int32) *DescribeRecoveryPlansRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeRecoveryPlansRequest) SetSitePairId(v string) *DescribeRecoveryPlansRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeRecoveryPlansRequest) Validate() error {
	return dara.Validate(s)
}
