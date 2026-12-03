// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDrSitePairsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeDrSitePairsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeDrSitePairsRequest
	GetPageSize() *int32
	SetSitePairIds(v string) *DescribeDrSitePairsRequest
	GetSitePairIds() *string
	SetSitePairType(v string) *DescribeDrSitePairsRequest
	GetSitePairType() *string
	SetStatistics(v bool) *DescribeDrSitePairsRequest
	GetStatistics() *bool
}

type DescribeDrSitePairsRequest struct {
	// The page number of the current page in a paged query. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page in a paged query. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of site pair IDs. Separate multiple IDs with commas (,). JSON array strings enclosed in square brackets are also supported.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3,s-000es8qawka2wsqqsw2a
	SitePairIds *string `json:"SitePairIds,omitempty" xml:"SitePairIds,omitempty"`
	// Filters site pairs by disaster recovery type. Separate multiple values with commas (,). JSON array strings are also supported. Valid values:
	//
	// - zone2zone: cross-zone disaster recovery
	//
	// - cloud2cloud: cross-region disaster recovery
	//
	// - cross2cloud: cross-cloud disaster recovery
	//
	// - onpremise2cloud: on-premises to Alibaba Cloud
	//
	// example:
	//
	// zone2zone
	SitePairType *string `json:"SitePairType,omitempty" xml:"SitePairType,omitempty"`
	// Specifies whether to return statistics information. Valid values:
	//
	// - true: returns statistics information such as the number of protection groups
	//
	// - false: does not return statistics information
	Statistics *bool `json:"Statistics,omitempty" xml:"Statistics,omitempty"`
}

func (s DescribeDrSitePairsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDrSitePairsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDrSitePairsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeDrSitePairsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDrSitePairsRequest) GetSitePairIds() *string {
	return s.SitePairIds
}

func (s *DescribeDrSitePairsRequest) GetSitePairType() *string {
	return s.SitePairType
}

func (s *DescribeDrSitePairsRequest) GetStatistics() *bool {
	return s.Statistics
}

func (s *DescribeDrSitePairsRequest) SetPageNumber(v int32) *DescribeDrSitePairsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeDrSitePairsRequest) SetPageSize(v int32) *DescribeDrSitePairsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeDrSitePairsRequest) SetSitePairIds(v string) *DescribeDrSitePairsRequest {
	s.SitePairIds = &v
	return s
}

func (s *DescribeDrSitePairsRequest) SetSitePairType(v string) *DescribeDrSitePairsRequest {
	s.SitePairType = &v
	return s
}

func (s *DescribeDrSitePairsRequest) SetStatistics(v bool) *DescribeDrSitePairsRequest {
	s.Statistics = &v
	return s
}

func (s *DescribeDrSitePairsRequest) Validate() error {
	return dara.Validate(s)
}
