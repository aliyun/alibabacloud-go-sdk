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
	CommonFiltersShrink         *string `json:"CommonFilters,omitempty" xml:"CommonFilters,omitempty"`
	CostCategoriesFiltersShrink *string `json:"CostCategoriesFilters,omitempty" xml:"CostCategoriesFilters,omitempty"`
	EcIdAccountIdsShrink        *string `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty"`
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// example:
	//
	// 26842
	Nbid *string `json:"Nbid,omitempty" xml:"Nbid,omitempty"`
	// example:
	//
	// example-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// This parameter is required.
	PeriodShrink     *string `json:"Period,omitempty" xml:"Period,omitempty"`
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
