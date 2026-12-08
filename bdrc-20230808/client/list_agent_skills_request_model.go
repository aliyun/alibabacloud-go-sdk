// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentSkillsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListAgentSkillsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAgentSkillsRequest
	GetNextToken() *string
}

type ListAgentSkillsRequest struct {
	// The page size. Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Obtain it from the response of the previous query. Do not specify this parameter for the first query.
	//
	// example:
	//
	// MTA=
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListAgentSkillsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSkillsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentSkillsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentSkillsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentSkillsRequest) SetMaxResults(v int32) *ListAgentSkillsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAgentSkillsRequest) SetNextToken(v string) *ListAgentSkillsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAgentSkillsRequest) Validate() error {
	return dara.Validate(s)
}
