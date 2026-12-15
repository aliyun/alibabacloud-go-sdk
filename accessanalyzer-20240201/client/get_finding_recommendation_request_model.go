// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingRecommendationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *GetFindingRecommendationRequest
	GetAnalyzerName() *string
	SetFindingId(v string) *GetFindingRecommendationRequest
	GetFindingId() *string
	SetMaxResults(v int32) *GetFindingRecommendationRequest
	GetMaxResults() *int32
	SetNextToken(v string) *GetFindingRecommendationRequest
	GetNextToken() *string
}

type GetFindingRecommendationRequest struct {
	// The analyzer name.
	//
	// This parameter is required.
	//
	// example:
	//
	// analyzer-example
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The ID of the finding.
	//
	// This parameter is required.
	//
	// example:
	//
	// fffdab46-bf80-4d2e-a9c5-cbcfa091f44a
	FindingId *string `json:"FindingId,omitempty" xml:"FindingId,omitempty"`
	// The maximum number of governance recommendations to return in a single request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token for the next page of data. If this parameter is empty, the first page is returned.
	//
	// example:
	//
	// eyJpbmRleCI6IjIifQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s GetFindingRecommendationRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFindingRecommendationRequest) GoString() string {
	return s.String()
}

func (s *GetFindingRecommendationRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *GetFindingRecommendationRequest) GetFindingId() *string {
	return s.FindingId
}

func (s *GetFindingRecommendationRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *GetFindingRecommendationRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *GetFindingRecommendationRequest) SetAnalyzerName(v string) *GetFindingRecommendationRequest {
	s.AnalyzerName = &v
	return s
}

func (s *GetFindingRecommendationRequest) SetFindingId(v string) *GetFindingRecommendationRequest {
	s.FindingId = &v
	return s
}

func (s *GetFindingRecommendationRequest) SetMaxResults(v int32) *GetFindingRecommendationRequest {
	s.MaxResults = &v
	return s
}

func (s *GetFindingRecommendationRequest) SetNextToken(v string) *GetFindingRecommendationRequest {
	s.NextToken = &v
	return s
}

func (s *GetFindingRecommendationRequest) Validate() error {
	return dara.Validate(s)
}
