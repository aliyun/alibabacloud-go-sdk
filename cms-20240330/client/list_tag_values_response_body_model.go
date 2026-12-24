// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTagValuesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTagValuesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListTagValuesResponseBody
	GetNextToken() *string
	SetValues(v []*string) *ListTagValuesResponseBody
	GetValues() []*string
}

type ListTagValuesResponseBody struct {
	// The maximum number of tag values returned per page in this query.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. To query the next page, pass this value as is to the nextToken parameter in the request. If no next page exists, the value is an empty string.
	//
	// example:
	//
	// cGFnaW5hdGlvbi10b2tlbi1mb3JtYXQtZXhhbXBsZS1vbmx5
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The list of tag values returned on the current page. Each element corresponds to a value of the queried tag key.
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s ListTagValuesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTagValuesResponseBody) GoString() string {
	return s.String()
}

func (s *ListTagValuesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTagValuesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTagValuesResponseBody) GetValues() []*string {
	return s.Values
}

func (s *ListTagValuesResponseBody) SetMaxResults(v int32) *ListTagValuesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListTagValuesResponseBody) SetNextToken(v string) *ListTagValuesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListTagValuesResponseBody) SetValues(v []*string) *ListTagValuesResponseBody {
	s.Values = v
	return s
}

func (s *ListTagValuesResponseBody) Validate() error {
	return dara.Validate(s)
}
