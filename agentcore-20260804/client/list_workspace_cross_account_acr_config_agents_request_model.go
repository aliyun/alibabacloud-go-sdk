// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceCrossAccountAcrConfigAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListWorkspaceCrossAccountAcrConfigAgentsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListWorkspaceCrossAccountAcrConfigAgentsRequest
	GetNextToken() *string
}

type ListWorkspaceCrossAccountAcrConfigAgentsRequest struct {
	// The maximum number of records to return per page. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The cursor returned from the previous page. Omit this parameter for the first page, and use the same query conditions for the next page.
	//
	// example:
	//
	// opaque-cursor
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListWorkspaceCrossAccountAcrConfigAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceCrossAccountAcrConfigAgentsRequest) GoString() string {
	return s.String()
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsRequest) SetMaxResults(v int32) *ListWorkspaceCrossAccountAcrConfigAgentsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsRequest) SetNextToken(v string) *ListWorkspaceCrossAccountAcrConfigAgentsRequest {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsRequest) Validate() error {
	return dara.Validate(s)
}
