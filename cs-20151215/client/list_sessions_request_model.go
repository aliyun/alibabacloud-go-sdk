// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilters(v string) *ListSessionsRequest
	GetFilters() *string
	SetMaxResults(v int32) *ListSessionsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListSessionsRequest
	GetNextToken() *string
}

type ListSessionsRequest struct {
	// The filter conditions. Pass a serialized JSON array as a string. Multiple conditions take effect simultaneously. For each item, use key to specify the field (such as source or cluster_id) and operator to specify the operator. For Equal and NotEqual, values is a single-element string array. For In and NotIn, provide at least one value. For Exists and DoesNotExist, do not pass values.
	//
	// example:
	//
	// [{"key":"source","operator":"Equal","values":["user"]}]
	Filters *string `json:"filters,omitempty" xml:"filters,omitempty"`
	// The maximum number of sessions to return per page. Default value: 20. Valid values: 1 to 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"max_results,omitempty" xml:"max_results,omitempty"`
	// The pagination token. Omit this parameter for the first query. To query the next page, keep the filter conditions unchanged and pass the next_token returned from the previous request as is.
	//
	// example:
	//
	// eyJpZCI6MTAwfQ==
	NextToken *string `json:"next_token,omitempty" xml:"next_token,omitempty"`
}

func (s ListSessionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSessionsRequest) GoString() string {
	return s.String()
}

func (s *ListSessionsRequest) GetFilters() *string {
	return s.Filters
}

func (s *ListSessionsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSessionsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSessionsRequest) SetFilters(v string) *ListSessionsRequest {
	s.Filters = &v
	return s
}

func (s *ListSessionsRequest) SetMaxResults(v int32) *ListSessionsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSessionsRequest) SetNextToken(v string) *ListSessionsRequest {
	s.NextToken = &v
	return s
}

func (s *ListSessionsRequest) Validate() error {
	return dara.Validate(s)
}
