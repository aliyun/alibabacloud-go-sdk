// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceCrossAccountAcrConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyword(v string) *ListWorkspaceCrossAccountAcrConfigsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListWorkspaceCrossAccountAcrConfigsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListWorkspaceCrossAccountAcrConfigsRequest
	GetNextToken() *string
}

type ListWorkspaceCrossAccountAcrConfigsRequest struct {
	// Performs a case-insensitive substring match by instance name, instance ID, or role ARN. Leading and trailing whitespaces are removed. An empty string queries all items.
	//
	// example:
	//
	// acr-pull
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of records returned per page. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The cursor returned from the previous page. Omit this parameter for the first page. Use the same query conditions for the next page.
	//
	// example:
	//
	// opaque-cursor
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListWorkspaceCrossAccountAcrConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceCrossAccountAcrConfigsRequest) GoString() string {
	return s.String()
}

func (s *ListWorkspaceCrossAccountAcrConfigsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListWorkspaceCrossAccountAcrConfigsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspaceCrossAccountAcrConfigsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceCrossAccountAcrConfigsRequest) SetKeyword(v string) *ListWorkspaceCrossAccountAcrConfigsRequest {
	s.Keyword = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsRequest) SetMaxResults(v int32) *ListWorkspaceCrossAccountAcrConfigsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsRequest) SetNextToken(v string) *ListWorkspaceCrossAccountAcrConfigsRequest {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsRequest) Validate() error {
	return dara.Validate(s)
}
