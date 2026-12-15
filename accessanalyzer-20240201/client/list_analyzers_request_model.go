// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAnalyzersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListAnalyzersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAnalyzersRequest
	GetNextToken() *string
	SetScope(v string) *ListAnalyzersRequest
	GetScope() *string
	SetType(v string) *ListAnalyzersRequest
	GetType() *string
}

type ListAnalyzersRequest struct {
	// The maximum number of analyzers to return in a single request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// eyJpbmRleCI6IjIifQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// Filters the results by the scan scope of the analyzer.
	//
	// example:
	//
	// Account
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// Filters the results by analyzer type.
	//
	// example:
	//
	// ExternalAccess
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListAnalyzersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzersRequest) GoString() string {
	return s.String()
}

func (s *ListAnalyzersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAnalyzersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAnalyzersRequest) GetScope() *string {
	return s.Scope
}

func (s *ListAnalyzersRequest) GetType() *string {
	return s.Type
}

func (s *ListAnalyzersRequest) SetMaxResults(v int32) *ListAnalyzersRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAnalyzersRequest) SetNextToken(v string) *ListAnalyzersRequest {
	s.NextToken = &v
	return s
}

func (s *ListAnalyzersRequest) SetScope(v string) *ListAnalyzersRequest {
	s.Scope = &v
	return s
}

func (s *ListAnalyzersRequest) SetType(v string) *ListAnalyzersRequest {
	s.Type = &v
	return s
}

func (s *ListAnalyzersRequest) Validate() error {
	return dara.Validate(s)
}
