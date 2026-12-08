// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListAgentEventsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAgentEventsRequest
	GetNextToken() *string
	SetOrder(v string) *ListAgentEventsRequest
	GetOrder() *string
}

type ListAgentEventsRequest struct {
	// The number of entries per page. Default value: 50. Maximum value: 100.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Obtain the token from the response of the previous query. Do not specify this parameter for the first query.
	//
	// example:
	//
	// ZXZ0OmV2***MmdoOA
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sort order. Valid values: asc (ascending order) and desc (descending order). Default value: asc.
	//
	// example:
	//
	// ASC
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
}

func (s ListAgentEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentEventsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentEventsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentEventsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentEventsRequest) GetOrder() *string {
	return s.Order
}

func (s *ListAgentEventsRequest) SetMaxResults(v int32) *ListAgentEventsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAgentEventsRequest) SetNextToken(v string) *ListAgentEventsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAgentEventsRequest) SetOrder(v string) *ListAgentEventsRequest {
	s.Order = &v
	return s
}

func (s *ListAgentEventsRequest) Validate() error {
	return dara.Validate(s)
}
