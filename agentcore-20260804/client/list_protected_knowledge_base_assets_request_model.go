// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProtectedKnowledgeBaseAssetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListProtectedKnowledgeBaseAssetsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListProtectedKnowledgeBaseAssetsRequest
	GetNextToken() *string
}

type ListProtectedKnowledgeBaseAssetsRequest struct {
	// The maximum number of entries to return on a single page. Maximum value: 100. Default value: 20. Only undeleted protected assets are included in the response.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Omit this parameter for the first query. To retrieve the next page, pass the nextToken value returned in the previous response.
	//
	// example:
	//
	// opaque-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListProtectedKnowledgeBaseAssetsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListProtectedKnowledgeBaseAssetsRequest) GoString() string {
	return s.String()
}

func (s *ListProtectedKnowledgeBaseAssetsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListProtectedKnowledgeBaseAssetsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListProtectedKnowledgeBaseAssetsRequest) SetMaxResults(v int32) *ListProtectedKnowledgeBaseAssetsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsRequest) SetNextToken(v string) *ListProtectedKnowledgeBaseAssetsRequest {
	s.NextToken = &v
	return s
}

func (s *ListProtectedKnowledgeBaseAssetsRequest) Validate() error {
	return dara.Validate(s)
}
