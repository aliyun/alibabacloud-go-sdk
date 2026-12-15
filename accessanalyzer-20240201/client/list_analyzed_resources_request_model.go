// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAnalyzedResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *ListAnalyzedResourcesRequest
	GetAnalyzerName() *string
	SetMaxResults(v int32) *ListAnalyzedResourcesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAnalyzedResourcesRequest
	GetNextToken() *string
	SetResourceType(v string) *ListAnalyzedResourcesRequest
	GetResourceType() *string
}

type ListAnalyzedResourcesRequest struct {
	// The analyzer name.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The maximum resource count to return in a single request.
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
	// The resource type supported by the analyzer. You can use this parameter to filter resources by type.
	//
	// example:
	//
	// ACS::OSS::Bucket
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
}

func (s ListAnalyzedResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzedResourcesRequest) GoString() string {
	return s.String()
}

func (s *ListAnalyzedResourcesRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *ListAnalyzedResourcesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAnalyzedResourcesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAnalyzedResourcesRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *ListAnalyzedResourcesRequest) SetAnalyzerName(v string) *ListAnalyzedResourcesRequest {
	s.AnalyzerName = &v
	return s
}

func (s *ListAnalyzedResourcesRequest) SetMaxResults(v int32) *ListAnalyzedResourcesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAnalyzedResourcesRequest) SetNextToken(v string) *ListAnalyzedResourcesRequest {
	s.NextToken = &v
	return s
}

func (s *ListAnalyzedResourcesRequest) SetResourceType(v string) *ListAnalyzedResourcesRequest {
	s.ResourceType = &v
	return s
}

func (s *ListAnalyzedResourcesRequest) Validate() error {
	return dara.Validate(s)
}
