// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiAgentRegistrationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListAiAgentRegistrationsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAiAgentRegistrationsRequest
	GetNextToken() *string
	SetWorkspace(v string) *ListAiAgentRegistrationsRequest
	GetWorkspace() *string
}

type ListAiAgentRegistrationsRequest struct {
	// The maximum number of registration records to return per page. If you omit this parameter or specify a non-positive number, the default value 20 is used. If you specify a value greater than 100, the value 100 is used.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Omit this parameter for the first query. For subsequent queries, pass the non-empty nextToken value returned in the previous response.
	//
	// example:
	//
	// c3lzOjIw
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The workspace identifier in the query context.
	//
	// example:
	//
	// default-cms-0000000000000000-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListAiAgentRegistrationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAiAgentRegistrationsRequest) GoString() string {
	return s.String()
}

func (s *ListAiAgentRegistrationsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAiAgentRegistrationsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAiAgentRegistrationsRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListAiAgentRegistrationsRequest) SetMaxResults(v int32) *ListAiAgentRegistrationsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAiAgentRegistrationsRequest) SetNextToken(v string) *ListAiAgentRegistrationsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAiAgentRegistrationsRequest) SetWorkspace(v string) *ListAiAgentRegistrationsRequest {
	s.Workspace = &v
	return s
}

func (s *ListAiAgentRegistrationsRequest) Validate() error {
	return dara.Validate(s)
}
