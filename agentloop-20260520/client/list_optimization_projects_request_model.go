// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOptimizationProjectsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListOptimizationProjectsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListOptimizationProjectsRequest
	GetNextToken() *string
}

type ListOptimizationProjectsRequest struct {
	// Valid values: 1 to 100. Default value: 50.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token returned from the previous page. Use the same maxResults value for subsequent pages.
	//
	// example:
	//
	// eyJ2IjoxLCJsayI6ImRpbmd0YWxrLXFhIn0.9-SlYAIYfBTWhYruMsV3m1UPW0JDDb1GDtwT5aTT0Wg
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListOptimizationProjectsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOptimizationProjectsRequest) GoString() string {
	return s.String()
}

func (s *ListOptimizationProjectsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListOptimizationProjectsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListOptimizationProjectsRequest) SetMaxResults(v int32) *ListOptimizationProjectsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListOptimizationProjectsRequest) SetNextToken(v string) *ListOptimizationProjectsRequest {
	s.NextToken = &v
	return s
}

func (s *ListOptimizationProjectsRequest) Validate() error {
	return dara.Validate(s)
}
