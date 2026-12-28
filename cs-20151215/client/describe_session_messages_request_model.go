// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSessionMessagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeSessionMessagesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeSessionMessagesRequest
	GetNextToken() *string
}

type DescribeSessionMessagesRequest struct {
	// The maximum number of messages to return per page. Valid values: 1 to 100. Specify this parameter for the first paging query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"max_results,omitempty" xml:"max_results,omitempty"`
	// The next_token returned from the previous page. Omit this parameter for the first query. If only the token is provided without specifying max_results, a maximum of 100 messages are returned per page.
	//
	// example:
	//
	// eyJpZCI6MTAwfQ==
	NextToken *string `json:"next_token,omitempty" xml:"next_token,omitempty"`
}

func (s DescribeSessionMessagesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSessionMessagesRequest) GoString() string {
	return s.String()
}

func (s *DescribeSessionMessagesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeSessionMessagesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSessionMessagesRequest) SetMaxResults(v int32) *DescribeSessionMessagesRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeSessionMessagesRequest) SetNextToken(v string) *DescribeSessionMessagesRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeSessionMessagesRequest) Validate() error {
	return dara.Validate(s)
}
