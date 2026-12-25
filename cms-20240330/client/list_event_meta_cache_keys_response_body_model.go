// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheKeysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*string) *ListEventMetaCacheKeysResponseBody
	GetData() []*string
	SetMaxResults(v int32) *ListEventMetaCacheKeysResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEventMetaCacheKeysResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEventMetaCacheKeysResponseBody
	GetRequestId() *string
}

type ListEventMetaCacheKeysResponseBody struct {
	// The key list.
	//
	// example:
	//
	// ["_cms_rule_id","_cms_rule_name"]
	Data []*string `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The maximum number of results returned per page by the server for the current request.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor used to query the next page. If a value is returned, pass this value as is in the nextToken parameter of the next request. If the cursor is empty, the pagination for the current query ends.
	//
	// example:
	//
	// eyJ0eXBlIjoiZ3JvdXBieSIsImN1cnNvciI6Il9jbXNfcnVsZV9uYW1lIn0
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 452faed9-ab3b-4340-8a92-bc7d9b98f17a
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListEventMetaCacheKeysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheKeysResponseBody) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheKeysResponseBody) GetData() []*string {
	return s.Data
}

func (s *ListEventMetaCacheKeysResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventMetaCacheKeysResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEventMetaCacheKeysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEventMetaCacheKeysResponseBody) SetData(v []*string) *ListEventMetaCacheKeysResponseBody {
	s.Data = v
	return s
}

func (s *ListEventMetaCacheKeysResponseBody) SetMaxResults(v int32) *ListEventMetaCacheKeysResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEventMetaCacheKeysResponseBody) SetNextToken(v string) *ListEventMetaCacheKeysResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEventMetaCacheKeysResponseBody) SetRequestId(v string) *ListEventMetaCacheKeysResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEventMetaCacheKeysResponseBody) Validate() error {
	return dara.Validate(s)
}
