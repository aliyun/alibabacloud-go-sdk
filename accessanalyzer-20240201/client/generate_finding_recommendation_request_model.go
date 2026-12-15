// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateFindingRecommendationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *GenerateFindingRecommendationRequest
	GetAnalyzerName() *string
	SetFindingId(v string) *GenerateFindingRecommendationRequest
	GetFindingId() *string
}

type GenerateFindingRecommendationRequest struct {
	// The name of the analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The ID of the finding.
	//
	// This parameter is required.
	//
	// example:
	//
	// fd0c7370-3cae-4c80-a01d-6a05dfb707e4
	FindingId *string `json:"FindingId,omitempty" xml:"FindingId,omitempty"`
}

func (s GenerateFindingRecommendationRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateFindingRecommendationRequest) GoString() string {
	return s.String()
}

func (s *GenerateFindingRecommendationRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *GenerateFindingRecommendationRequest) GetFindingId() *string {
	return s.FindingId
}

func (s *GenerateFindingRecommendationRequest) SetAnalyzerName(v string) *GenerateFindingRecommendationRequest {
	s.AnalyzerName = &v
	return s
}

func (s *GenerateFindingRecommendationRequest) SetFindingId(v string) *GenerateFindingRecommendationRequest {
	s.FindingId = &v
	return s
}

func (s *GenerateFindingRecommendationRequest) Validate() error {
	return dara.Validate(s)
}
