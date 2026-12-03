// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeSitePairsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeSitePairsRequest
	GetPageSize() *int32
	SetSitePairType(v string) *DescribeSitePairsRequest
	GetSitePairType() *string
}

type DescribeSitePairsRequest struct {
	// Current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// Number of entries per page for paged query. Default value is 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Site pair type
	//
	// example:
	//
	// cloud2cloud
	SitePairType *string `json:"SitePairType,omitempty" xml:"SitePairType,omitempty"`
}

func (s DescribeSitePairsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSitePairsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeSitePairsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSitePairsRequest) GetSitePairType() *string {
	return s.SitePairType
}

func (s *DescribeSitePairsRequest) SetPageNumber(v int32) *DescribeSitePairsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSitePairsRequest) SetPageSize(v int32) *DescribeSitePairsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSitePairsRequest) SetSitePairType(v string) *DescribeSitePairsRequest {
	s.SitePairType = &v
	return s
}

func (s *DescribeSitePairsRequest) Validate() error {
	return dara.Validate(s)
}
