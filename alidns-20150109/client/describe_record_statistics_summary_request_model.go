// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecordStatisticsSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainName(v string) *DescribeRecordStatisticsSummaryRequest
	GetDomainName() *string
	SetDomainType(v string) *DescribeRecordStatisticsSummaryRequest
	GetDomainType() *string
	SetEndDate(v string) *DescribeRecordStatisticsSummaryRequest
	GetEndDate() *string
	SetKeyword(v string) *DescribeRecordStatisticsSummaryRequest
	GetKeyword() *string
	SetLang(v string) *DescribeRecordStatisticsSummaryRequest
	GetLang() *string
	SetPageNumber(v int64) *DescribeRecordStatisticsSummaryRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeRecordStatisticsSummaryRequest
	GetPageSize() *int64
	SetSearchMode(v string) *DescribeRecordStatisticsSummaryRequest
	GetSearchMode() *string
	SetStartDate(v string) *DescribeRecordStatisticsSummaryRequest
	GetStartDate() *string
	SetThreshold(v int64) *DescribeRecordStatisticsSummaryRequest
	GetThreshold() *int64
}

type DescribeRecordStatisticsSummaryRequest struct {
	// The domain name.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.top
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The domain name type. This parameter is case-insensitive. Valid values:
	//
	// - PUBLIC: authoritative hosted domain name (default).
	//
	// - CACHE: authoritative proxy domain name.
	//
	// example:
	//
	// PUBLIC
	DomainType *string `json:"DomainType,omitempty" xml:"DomainType,omitempty"`
	// The end time of the query. Format: **YYYY-MM-DD**.
	//
	// Default value: the current day.
	//
	// example:
	//
	// 2019-07-04
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The keyword. The search is performed in the "%Keyword%" pattern and is case-insensitive.
	//
	// example:
	//
	// test
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The language of the returned values. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// Default value: en.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The current page number. Pages start from **1**. Default value: **1**.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page in the paging Settings for a paged query. Maximum value: **100**. Minimum value: **1**. Default value: **20**.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The search mode for keywords. Valid values:
	//
	// - **LIKE**: fuzzy search (default).
	//
	// - **EXACT**: exact search.
	//
	// example:
	//
	// EXACT
	SearchMode *string `json:"SearchMode,omitempty" xml:"SearchMode,omitempty"`
	// The start time of the query. Format: **YYYY-MM-DD**.
	//
	// You can only query records from the last 90 days. That is, StartDate >= Now - 90.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2019-07-04
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The threshold for the number of DNS resolution requests. This parameter is used to query domain names whose number of resolution requests is less than or equal to the specified threshold. The value must be an integer greater than or equal to 0. Examples:
	//
	// - If you set this parameter to 100, the system queries domain names that have 100 or fewer resolution requests within the specified time period.
	//
	// - If you leave this parameter empty, the system queries all domain names that have resolution requests within the specified time period.
	//
	// - If you set this parameter to 0, the system queries domain names that have no resolution requests within the specified time period. If a domain name is added on the current day and has no requests, you can query it the next day.
	//
	// example:
	//
	// 12
	Threshold *int64 `json:"Threshold,omitempty" xml:"Threshold,omitempty"`
}

func (s DescribeRecordStatisticsSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecordStatisticsSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeRecordStatisticsSummaryRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeRecordStatisticsSummaryRequest) GetDomainType() *string {
	return s.DomainType
}

func (s *DescribeRecordStatisticsSummaryRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *DescribeRecordStatisticsSummaryRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *DescribeRecordStatisticsSummaryRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeRecordStatisticsSummaryRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeRecordStatisticsSummaryRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeRecordStatisticsSummaryRequest) GetSearchMode() *string {
	return s.SearchMode
}

func (s *DescribeRecordStatisticsSummaryRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *DescribeRecordStatisticsSummaryRequest) GetThreshold() *int64 {
	return s.Threshold
}

func (s *DescribeRecordStatisticsSummaryRequest) SetDomainName(v string) *DescribeRecordStatisticsSummaryRequest {
	s.DomainName = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetDomainType(v string) *DescribeRecordStatisticsSummaryRequest {
	s.DomainType = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetEndDate(v string) *DescribeRecordStatisticsSummaryRequest {
	s.EndDate = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetKeyword(v string) *DescribeRecordStatisticsSummaryRequest {
	s.Keyword = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetLang(v string) *DescribeRecordStatisticsSummaryRequest {
	s.Lang = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetPageNumber(v int64) *DescribeRecordStatisticsSummaryRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetPageSize(v int64) *DescribeRecordStatisticsSummaryRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetSearchMode(v string) *DescribeRecordStatisticsSummaryRequest {
	s.SearchMode = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetStartDate(v string) *DescribeRecordStatisticsSummaryRequest {
	s.StartDate = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) SetThreshold(v int64) *DescribeRecordStatisticsSummaryRequest {
	s.Threshold = &v
	return s
}

func (s *DescribeRecordStatisticsSummaryRequest) Validate() error {
	return dara.Validate(s)
}
