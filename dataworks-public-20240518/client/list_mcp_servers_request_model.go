// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMcpServersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListMcpServersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListMcpServersRequest
	GetNextToken() *string
	SetQ(v string) *ListMcpServersRequest
	GetQ() *string
	SetVisibility(v []*string) *ListMcpServersRequest
	GetVisibility() []*string
}

type ListMcpServersRequest struct {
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
	Visibility []*string `json:"Visibility,omitempty" xml:"Visibility,omitempty" type:"Repeated"`
}

func (s ListMcpServersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMcpServersRequest) GoString() string {
	return s.String()
}

func (s *ListMcpServersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMcpServersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMcpServersRequest) GetQ() *string {
	return s.Q
}

func (s *ListMcpServersRequest) GetVisibility() []*string {
	return s.Visibility
}

func (s *ListMcpServersRequest) SetMaxResults(v int32) *ListMcpServersRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMcpServersRequest) SetNextToken(v string) *ListMcpServersRequest {
	s.NextToken = &v
	return s
}

func (s *ListMcpServersRequest) SetQ(v string) *ListMcpServersRequest {
	s.Q = &v
	return s
}

func (s *ListMcpServersRequest) SetVisibility(v []*string) *ListMcpServersRequest {
	s.Visibility = v
	return s
}

func (s *ListMcpServersRequest) Validate() error {
	return dara.Validate(s)
}
