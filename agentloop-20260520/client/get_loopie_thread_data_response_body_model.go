// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieThreadDataResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []map[string]interface{}) *GetLoopieThreadDataResponseBody
	GetData() []map[string]interface{}
	SetMaxResults(v int64) *GetLoopieThreadDataResponseBody
	GetMaxResults() *int64
	SetNextToken(v string) *GetLoopieThreadDataResponseBody
	GetNextToken() *string
	SetRequestId(v string) *GetLoopieThreadDataResponseBody
	GetRequestId() *string
	SetThreadId(v string) *GetLoopieThreadDataResponseBody
	GetThreadId() *string
}

type GetLoopieThreadDataResponseBody struct {
	// The session history records on the current page. Each record can contain a group of messages.
	//
	// example:
	//
	// [{"messages":[{"role":"user","contents":[{"type":"text","value":"List the datasets in the current workspace"}]}]}]
	Data []map[string]interface{} `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The maximum number of records to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. If this value is not empty, use it as the nextToken parameter in the next request. If this value is not returned or is empty, stop pagination.
	//
	// example:
	//
	// token-example-002
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 7B6B5D4C-3F28-4AE2-9BCF-98B4A7A3C211
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The session ID.
	//
	// example:
	//
	// thread-abc123
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
}

func (s GetLoopieThreadDataResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieThreadDataResponseBody) GoString() string {
	return s.String()
}

func (s *GetLoopieThreadDataResponseBody) GetData() []map[string]interface{} {
	return s.Data
}

func (s *GetLoopieThreadDataResponseBody) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *GetLoopieThreadDataResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *GetLoopieThreadDataResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLoopieThreadDataResponseBody) GetThreadId() *string {
	return s.ThreadId
}

func (s *GetLoopieThreadDataResponseBody) SetData(v []map[string]interface{}) *GetLoopieThreadDataResponseBody {
	s.Data = v
	return s
}

func (s *GetLoopieThreadDataResponseBody) SetMaxResults(v int64) *GetLoopieThreadDataResponseBody {
	s.MaxResults = &v
	return s
}

func (s *GetLoopieThreadDataResponseBody) SetNextToken(v string) *GetLoopieThreadDataResponseBody {
	s.NextToken = &v
	return s
}

func (s *GetLoopieThreadDataResponseBody) SetRequestId(v string) *GetLoopieThreadDataResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLoopieThreadDataResponseBody) SetThreadId(v string) *GetLoopieThreadDataResponseBody {
	s.ThreadId = &v
	return s
}

func (s *GetLoopieThreadDataResponseBody) Validate() error {
	return dara.Validate(s)
}
