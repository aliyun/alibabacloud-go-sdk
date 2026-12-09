// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSplitDetailSummaryShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommonFiltersShrink(v string) *ListSplitDetailSummaryShrinkRequest
	GetCommonFiltersShrink() *string
	SetCostCategoriesFiltersShrink(v string) *ListSplitDetailSummaryShrinkRequest
	GetCostCategoriesFiltersShrink() *string
	SetEcIdAccountIdsShrink(v string) *ListSplitDetailSummaryShrinkRequest
	GetEcIdAccountIdsShrink() *string
	SetMaxResults(v int32) *ListSplitDetailSummaryShrinkRequest
	GetMaxResults() *int32
	SetNbid(v string) *ListSplitDetailSummaryShrinkRequest
	GetNbid() *string
	SetNextToken(v string) *ListSplitDetailSummaryShrinkRequest
	GetNextToken() *string
	SetPeriodShrink(v string) *ListSplitDetailSummaryShrinkRequest
	GetPeriodShrink() *string
	SetTagFiltersShrink(v string) *ListSplitDetailSummaryShrinkRequest
	GetTagFiltersShrink() *string
}

type ListSplitDetailSummaryShrinkRequest struct {
	// The list of common filter conditions. Each item specifies the filter field, matching operation, and values through FilterField, Operation, and Values. For supported combinations, refer to the supplementary description of request parameters below.
	CommonFiltersShrink *string `json:"CommonFilters,omitempty" xml:"CommonFilters,omitempty"`
	// Filters results by cost category. Each condition specifies a cost category name and the category values to match.
	CostCategoriesFiltersShrink *string `json:"CostCategoriesFilters,omitempty" xml:"CostCategoriesFilters,omitempty"`
	// The list of enterprises and accounts. If this parameter is empty, the current account is queried.
	EcIdAccountIdsShrink *string `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty"`
	// The maximum number of split bill summary records returned per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The ID of the primary sales site. If this parameter is empty, the ID of the sales site to which the current user belongs is used by default.
	//
	// example:
	//
	// 26842
	Nbid *string `json:"Nbid,omitempty" xml:"Nbid,omitempty"`
	// The pagination cursor. Omit this parameter for the first query. To query the next page, pass the NextToken returned from the previous page as is, and keep the billing cycle and filter conditions consistent.
	//
	// example:
	//
	// example-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The billing cycle and time granularity for the query. For daily queries, specify a date range within the same billing month. For monthly queries, specify a single billing month.
	//
	// This parameter is required.
	PeriodShrink *string `json:"Period,omitempty" xml:"Period,omitempty"`
	// Filters results by custom tags on cloud resources. Each condition specifies a tag key and the values to match.
	TagFiltersShrink *string `json:"TagFilters,omitempty" xml:"TagFilters,omitempty"`
}

func (s ListSplitDetailSummaryShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSplitDetailSummaryShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListSplitDetailSummaryShrinkRequest) GetCommonFiltersShrink() *string {
	return s.CommonFiltersShrink
}

func (s *ListSplitDetailSummaryShrinkRequest) GetCostCategoriesFiltersShrink() *string {
	return s.CostCategoriesFiltersShrink
}

func (s *ListSplitDetailSummaryShrinkRequest) GetEcIdAccountIdsShrink() *string {
	return s.EcIdAccountIdsShrink
}

func (s *ListSplitDetailSummaryShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSplitDetailSummaryShrinkRequest) GetNbid() *string {
	return s.Nbid
}

func (s *ListSplitDetailSummaryShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSplitDetailSummaryShrinkRequest) GetPeriodShrink() *string {
	return s.PeriodShrink
}

func (s *ListSplitDetailSummaryShrinkRequest) GetTagFiltersShrink() *string {
	return s.TagFiltersShrink
}

func (s *ListSplitDetailSummaryShrinkRequest) SetCommonFiltersShrink(v string) *ListSplitDetailSummaryShrinkRequest {
	s.CommonFiltersShrink = &v
	return s
}

func (s *ListSplitDetailSummaryShrinkRequest) SetCostCategoriesFiltersShrink(v string) *ListSplitDetailSummaryShrinkRequest {
	s.CostCategoriesFiltersShrink = &v
	return s
}

func (s *ListSplitDetailSummaryShrinkRequest) SetEcIdAccountIdsShrink(v string) *ListSplitDetailSummaryShrinkRequest {
	s.EcIdAccountIdsShrink = &v
	return s
}

func (s *ListSplitDetailSummaryShrinkRequest) SetMaxResults(v int32) *ListSplitDetailSummaryShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSplitDetailSummaryShrinkRequest) SetNbid(v string) *ListSplitDetailSummaryShrinkRequest {
	s.Nbid = &v
	return s
}

func (s *ListSplitDetailSummaryShrinkRequest) SetNextToken(v string) *ListSplitDetailSummaryShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListSplitDetailSummaryShrinkRequest) SetPeriodShrink(v string) *ListSplitDetailSummaryShrinkRequest {
	s.PeriodShrink = &v
	return s
}

func (s *ListSplitDetailSummaryShrinkRequest) SetTagFiltersShrink(v string) *ListSplitDetailSummaryShrinkRequest {
	s.TagFiltersShrink = &v
	return s
}

func (s *ListSplitDetailSummaryShrinkRequest) Validate() error {
	return dara.Validate(s)
}
