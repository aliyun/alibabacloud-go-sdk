// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMcpReferencesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListMcpReferencesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListMcpReferencesRequest
	GetNextToken() *string
}

type ListMcpReferencesRequest struct {
	// The maximum number of results per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token returned from the previous page.
	//
	// example:
	//
	// next-token-123
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListMcpReferencesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMcpReferencesRequest) GoString() string {
	return s.String()
}

func (s *ListMcpReferencesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMcpReferencesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMcpReferencesRequest) SetMaxResults(v int32) *ListMcpReferencesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMcpReferencesRequest) SetNextToken(v string) *ListMcpReferencesRequest {
	s.NextToken = &v
	return s
}

func (s *ListMcpReferencesRequest) Validate() error {
	return dara.Validate(s)
}
