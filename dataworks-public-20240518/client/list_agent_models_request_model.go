// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentModelsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListAgentModelsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAgentModelsRequest
	GetNextToken() *string
}

type ListAgentModelsRequest struct {
	// The maximum number of results per page. If omitted or set to 0, the default value 50 is used. If the value exceeds 100, 100 is used. A negative value returns a parameter error.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Omit this parameter for the first request. For subsequent requests, use the NextToken returned from the previous page. If the token becomes invalid due to directory changes, query again from the first page.
	//
	// example:
	//
	// cXdlbjMuOC1tYXg
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListAgentModelsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentModelsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentModelsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentModelsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentModelsRequest) SetMaxResults(v int32) *ListAgentModelsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAgentModelsRequest) SetNextToken(v string) *ListAgentModelsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAgentModelsRequest) Validate() error {
	return dara.Validate(s)
}
