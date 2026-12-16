// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMcpServersShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListMcpServersShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListMcpServersShrinkRequest
	GetNextToken() *string
	SetQ(v string) *ListMcpServersShrinkRequest
	GetQ() *string
	SetVisibilityShrink(v string) *ListMcpServersShrinkRequest
	GetVisibilityShrink() *string
}

type ListMcpServersShrinkRequest struct {
	// The maximum number of entries to return for this request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Do not specify this parameter for the first query. For subsequent queries, specify the NextToken returned in the previous response to retrieve the next page.
	//
	// example:
	//
	// 12345
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The search keyword for fuzzy matching by MCP server name.
	//
	// example:
	//
	// mcp
	Q *string `json:"Q,omitempty" xml:"Q,omitempty"`
	// The visibility levels used to filter results. You can specify multiple values.
	//
	// example:
	//
	// ["TENANT"]
	VisibilityShrink *string `json:"Visibility,omitempty" xml:"Visibility,omitempty"`
}

func (s ListMcpServersShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMcpServersShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListMcpServersShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMcpServersShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMcpServersShrinkRequest) GetQ() *string {
	return s.Q
}

func (s *ListMcpServersShrinkRequest) GetVisibilityShrink() *string {
	return s.VisibilityShrink
}

func (s *ListMcpServersShrinkRequest) SetMaxResults(v int32) *ListMcpServersShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMcpServersShrinkRequest) SetNextToken(v string) *ListMcpServersShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListMcpServersShrinkRequest) SetQ(v string) *ListMcpServersShrinkRequest {
	s.Q = &v
	return s
}

func (s *ListMcpServersShrinkRequest) SetVisibilityShrink(v string) *ListMcpServersShrinkRequest {
	s.VisibilityShrink = &v
	return s
}

func (s *ListMcpServersShrinkRequest) Validate() error {
	return dara.Validate(s)
}
