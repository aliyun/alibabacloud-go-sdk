// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentSessionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListAgentSessionsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAgentSessionsRequest
	GetNextToken() *string
}

type ListAgentSessionsRequest struct {
	// The maximum number of results to return per page. Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Obtain this token from the response of the previous query. Do not specify this parameter for the first query.
	//
	// example:
	//
	// aWQjREVTQyMxMCMx
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListAgentSessionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSessionsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentSessionsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentSessionsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentSessionsRequest) SetMaxResults(v int32) *ListAgentSessionsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAgentSessionsRequest) SetNextToken(v string) *ListAgentSessionsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAgentSessionsRequest) Validate() error {
	return dara.Validate(s)
}
