// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheValuesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*string) *ListEventMetaCacheValuesResponseBody
	GetData() []*string
	SetMaxResults(v int32) *ListEventMetaCacheValuesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEventMetaCacheValuesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEventMetaCacheValuesResponseBody
	GetRequestId() *string
}

type ListEventMetaCacheValuesResponseBody struct {
	// The list of values.
	//
	// example:
	//
	// ["rule-abc-123","rule-xyz-456"]
	Data []*string `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The maximum number of entries returned for the current request.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to query the next page. An empty value indicates that the query is complete.
	//
	// example:
	//
	// eyJ0eXBlIjoiZ3JvdXBieSIsImN1cnNvciI6InJ1bGUteHl6LTQ1NiJ9
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 452faed9-ab3b-4340-8a92-bc7d9b98f17a
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListEventMetaCacheValuesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheValuesResponseBody) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheValuesResponseBody) GetData() []*string {
	return s.Data
}

func (s *ListEventMetaCacheValuesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventMetaCacheValuesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEventMetaCacheValuesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEventMetaCacheValuesResponseBody) SetData(v []*string) *ListEventMetaCacheValuesResponseBody {
	s.Data = v
	return s
}

func (s *ListEventMetaCacheValuesResponseBody) SetMaxResults(v int32) *ListEventMetaCacheValuesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEventMetaCacheValuesResponseBody) SetNextToken(v string) *ListEventMetaCacheValuesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEventMetaCacheValuesResponseBody) SetRequestId(v string) *ListEventMetaCacheValuesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEventMetaCacheValuesResponseBody) Validate() error {
	return dara.Validate(s)
}
