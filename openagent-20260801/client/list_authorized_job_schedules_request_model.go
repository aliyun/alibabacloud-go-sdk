// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAuthorizedJobSchedulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListAuthorizedJobSchedulesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAuthorizedJobSchedulesRequest
	GetNextToken() *string
}

type ListAuthorizedJobSchedulesRequest struct {
	// The maximum number of entries to return on a single page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor, which can be up to 2,048 characters in length. Do not specify this parameter for the first query. For subsequent queries, keep the filter conditions unchanged and pass the non-null nextToken value returned in the response of the previous page.
	//
	// example:
	//
	// eyJ2IjoyLCJpZCI6MTIzNDV9
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListAuthorizedJobSchedulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAuthorizedJobSchedulesRequest) GoString() string {
	return s.String()
}

func (s *ListAuthorizedJobSchedulesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAuthorizedJobSchedulesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAuthorizedJobSchedulesRequest) SetMaxResults(v int32) *ListAuthorizedJobSchedulesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAuthorizedJobSchedulesRequest) SetNextToken(v string) *ListAuthorizedJobSchedulesRequest {
	s.NextToken = &v
	return s
}

func (s *ListAuthorizedJobSchedulesRequest) Validate() error {
	return dara.Validate(s)
}
