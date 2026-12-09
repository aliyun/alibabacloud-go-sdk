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
	CommonFiltersShrink *string `json:"CommonFilters,omitempty" xml:"CommonFilters,omitempty"`
	// example:
	//
	// BILLING_ITEM
	DimensionType        *string `json:"DimensionType,omitempty" xml:"DimensionType,omitempty"`
	EcIdAccountIdsShrink *string `json:"EcIdAccountIds,omitempty" xml:"EcIdAccountIds,omitempty"`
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
	// eyJwYWdlIjoyfQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// This parameter is required.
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
