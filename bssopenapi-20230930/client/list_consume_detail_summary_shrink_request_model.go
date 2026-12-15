// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConsumeDetailSummaryShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommonFiltersShrink(v string) *ListConsumeDetailSummaryShrinkRequest
	GetCommonFiltersShrink() *string
	SetDimensionType(v string) *ListConsumeDetailSummaryShrinkRequest
	GetDimensionType() *string
	SetEcIdAccountIdsShrink(v string) *ListConsumeDetailSummaryShrinkRequest
	GetEcIdAccountIdsShrink() *string
	SetMaxResults(v int32) *ListConsumeDetailSummaryShrinkRequest
	GetMaxResults() *int32
	SetNbid(v string) *ListConsumeDetailSummaryShrinkRequest
	GetNbid() *string
	SetNextToken(v string) *ListConsumeDetailSummaryShrinkRequest
	GetNextToken() *string
	SetPeriodShrink(v string) *ListConsumeDetailSummaryShrinkRequest
	GetPeriodShrink() *string
}

type ListConsumeDetailSummaryShrinkRequest struct {
	// The list of billing filter conditions. Each item specifies a field, a matching method, and candidate values. Multiple fields can be combined for filtering.
	//
	// example:
	//
	// [{"FilterField":"ProductCode","Operation":"IN","Values":["ecs"]}]
	CommonFiltersShrink *string `json:"CommonFilters,omitempty" xml:"CommonFilters,omitempty"`
	// The aggregation dimension. BILLING_ITEM aggregates by billing item, which is the default value. RESOURCE aggregates by resource. PRODUCT aggregates by product. ACCOUNT aggregates by account.
	//
	// example:
	//
	// BILLING_ITEM
	DimensionType *string `json:"DimensionType,omitempty" xml:"DimensionType,omitempty"`
	// The enterprises and their accounts to query. If omitted or an empty list is passed, the current account is queried.
	//
	// example:
	//
	// [{"EcId":"100001","AccountIds":[1234567890123456]}]
	EcIdAccountIdsShrink *string `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty"`
	// The maximum number of summary records to return per page. Specify a positive integer.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The ID of the primary sales site. If omitted, the sales site to which the current user belongs is used.
	//
	// example:
	//
	// 26842
	Nbid *string `json:"Nbid,omitempty" xml:"Nbid,omitempty"`
	// The pagination token. Omit this parameter for the first query. For subsequent queries, pass the NextToken returned in the previous response.
	//
	// example:
	//
	// eyJwYWdlIjoyfQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The billing period and time granularity for the query. Specify a date range within the same billing month for daily queries, or a single billing month for monthly queries.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Granularity":"DAILY","StartTime":"2025-08-06","EndTime":"2025-08-06"}
	PeriodShrink *string `json:"Period,omitempty" xml:"Period,omitempty"`
}

func (s ListConsumeDetailSummaryShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListConsumeDetailSummaryShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListConsumeDetailSummaryShrinkRequest) GetCommonFiltersShrink() *string {
	return s.CommonFiltersShrink
}

func (s *ListConsumeDetailSummaryShrinkRequest) GetDimensionType() *string {
	return s.DimensionType
}

func (s *ListConsumeDetailSummaryShrinkRequest) GetEcIdAccountIdsShrink() *string {
	return s.EcIdAccountIdsShrink
}

func (s *ListConsumeDetailSummaryShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListConsumeDetailSummaryShrinkRequest) GetNbid() *string {
	return s.Nbid
}

func (s *ListConsumeDetailSummaryShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListConsumeDetailSummaryShrinkRequest) GetPeriodShrink() *string {
	return s.PeriodShrink
}

func (s *ListConsumeDetailSummaryShrinkRequest) SetCommonFiltersShrink(v string) *ListConsumeDetailSummaryShrinkRequest {
	s.CommonFiltersShrink = &v
	return s
}

func (s *ListConsumeDetailSummaryShrinkRequest) SetDimensionType(v string) *ListConsumeDetailSummaryShrinkRequest {
	s.DimensionType = &v
	return s
}

func (s *ListConsumeDetailSummaryShrinkRequest) SetEcIdAccountIdsShrink(v string) *ListConsumeDetailSummaryShrinkRequest {
	s.EcIdAccountIdsShrink = &v
	return s
}

func (s *ListConsumeDetailSummaryShrinkRequest) SetMaxResults(v int32) *ListConsumeDetailSummaryShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListConsumeDetailSummaryShrinkRequest) SetNbid(v string) *ListConsumeDetailSummaryShrinkRequest {
	s.Nbid = &v
	return s
}

func (s *ListConsumeDetailSummaryShrinkRequest) SetNextToken(v string) *ListConsumeDetailSummaryShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListConsumeDetailSummaryShrinkRequest) SetPeriodShrink(v string) *ListConsumeDetailSummaryShrinkRequest {
	s.PeriodShrink = &v
	return s
}

func (s *ListConsumeDetailSummaryShrinkRequest) Validate() error {
	return dara.Validate(s)
}
