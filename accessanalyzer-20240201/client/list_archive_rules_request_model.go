// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListArchiveRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *ListArchiveRulesRequest
	GetAnalyzerName() *string
	SetMaxResults(v int32) *ListArchiveRulesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListArchiveRulesRequest
	GetNextToken() *string
}

type ListArchiveRulesRequest struct {
	// The analyzer name.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The maximum number of archive rules to return in a single request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Leave this parameter empty for the first request. For subsequent requests, use the NextToken value returned in the previous response.
	//
	// example:
	//
	// eyJpbmRleCI6IjIifQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListArchiveRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListArchiveRulesRequest) GoString() string {
	return s.String()
}

func (s *ListArchiveRulesRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *ListArchiveRulesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListArchiveRulesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListArchiveRulesRequest) SetAnalyzerName(v string) *ListArchiveRulesRequest {
	s.AnalyzerName = &v
	return s
}

func (s *ListArchiveRulesRequest) SetMaxResults(v int32) *ListArchiveRulesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListArchiveRulesRequest) SetNextToken(v string) *ListArchiveRulesRequest {
	s.NextToken = &v
	return s
}

func (s *ListArchiveRulesRequest) Validate() error {
	return dara.Validate(s)
}
