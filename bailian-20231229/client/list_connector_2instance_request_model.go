// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConnector2InstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListConnector2InstanceRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListConnector2InstanceRequest
	GetNextToken() *string
}

type ListConnector2InstanceRequest struct {
	// The maximum number of entries to return per page. Valid values: 20 to 100. Default value: 20.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. If the data matching the query conditions is not fully retrieved, the server returns a nextToken. You can use this token to retrieve the remaining data. You do not need to specify this parameter for the first query.
	//
	// example:
	//
	// dc270401186b433f975d7e1faaa34e0e
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListConnector2InstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ListConnector2InstanceRequest) GoString() string {
	return s.String()
}

func (s *ListConnector2InstanceRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListConnector2InstanceRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListConnector2InstanceRequest) SetMaxResults(v int32) *ListConnector2InstanceRequest {
	s.MaxResults = &v
	return s
}

func (s *ListConnector2InstanceRequest) SetNextToken(v string) *ListConnector2InstanceRequest {
	s.NextToken = &v
	return s
}

func (s *ListConnector2InstanceRequest) Validate() error {
	return dara.Validate(s)
}
