// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFindingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *ListFindingsRequest
	GetAnalyzerName() *string
	SetFilter(v []*ListFindingsRequestFilter) *ListFindingsRequest
	GetFilter() []*ListFindingsRequestFilter
	SetMaxResults(v int32) *ListFindingsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListFindingsRequest
	GetNextToken() *string
}

type ListFindingsRequest struct {
	// The analyzer name.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The list of filter conditions.
	Filter []*ListFindingsRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The maximum number of findings to return in a single request. Default value: 100.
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

func (s ListFindingsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFindingsRequest) GoString() string {
	return s.String()
}

func (s *ListFindingsRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *ListFindingsRequest) GetFilter() []*ListFindingsRequestFilter {
	return s.Filter
}

func (s *ListFindingsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFindingsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFindingsRequest) SetAnalyzerName(v string) *ListFindingsRequest {
	s.AnalyzerName = &v
	return s
}

func (s *ListFindingsRequest) SetFilter(v []*ListFindingsRequestFilter) *ListFindingsRequest {
	s.Filter = v
	return s
}

func (s *ListFindingsRequest) SetMaxResults(v int32) *ListFindingsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListFindingsRequest) SetNextToken(v string) *ListFindingsRequest {
	s.NextToken = &v
	return s
}

func (s *ListFindingsRequest) Validate() error {
	if s.Filter != nil {
		for _, item := range s.Filter {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListFindingsRequestFilter struct {
	// The field name of the filter condition.
	//
	// example:
	//
	// ResourceType
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The match type of the filter condition.
	//
	// example:
	//
	// Equals
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The list of values for the filter condition.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListFindingsRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s ListFindingsRequestFilter) GoString() string {
	return s.String()
}

func (s *ListFindingsRequestFilter) GetKey() *string {
	return s.Key
}

func (s *ListFindingsRequestFilter) GetMatchType() *string {
	return s.MatchType
}

func (s *ListFindingsRequestFilter) GetValues() []*string {
	return s.Values
}

func (s *ListFindingsRequestFilter) SetKey(v string) *ListFindingsRequestFilter {
	s.Key = &v
	return s
}

func (s *ListFindingsRequestFilter) SetMatchType(v string) *ListFindingsRequestFilter {
	s.MatchType = &v
	return s
}

func (s *ListFindingsRequestFilter) SetValues(v []*string) *ListFindingsRequestFilter {
	s.Values = v
	return s
}

func (s *ListFindingsRequestFilter) Validate() error {
	return dara.Validate(s)
}
