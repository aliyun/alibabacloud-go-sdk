// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMatchedResourcesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *GetMatchedResourcesResponseBody
	GetData() interface{}
	SetMaxResults(v int32) *GetMatchedResourcesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *GetMatchedResourcesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *GetMatchedResourcesResponseBody
	GetRequestId() *string
}

type GetMatchedResourcesResponseBody struct {
	// The data returned by the API operation.
	//
	// example:
	//
	// []
	Data interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The maximum number of entries in the result set. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. If the value is empty, no more results are available.
	//
	// example:
	//
	// 1d2db86sca4384811e0b5e8707e68181f
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 26F62CED-1E0E-51AA-B8EB-BCD61C5B0C50
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetMatchedResourcesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMatchedResourcesResponseBody) GoString() string {
	return s.String()
}

func (s *GetMatchedResourcesResponseBody) GetData() interface{} {
	return s.Data
}

func (s *GetMatchedResourcesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *GetMatchedResourcesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *GetMatchedResourcesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMatchedResourcesResponseBody) SetData(v interface{}) *GetMatchedResourcesResponseBody {
	s.Data = v
	return s
}

func (s *GetMatchedResourcesResponseBody) SetMaxResults(v int32) *GetMatchedResourcesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *GetMatchedResourcesResponseBody) SetNextToken(v string) *GetMatchedResourcesResponseBody {
	s.NextToken = &v
	return s
}

func (s *GetMatchedResourcesResponseBody) SetRequestId(v string) *GetMatchedResourcesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMatchedResourcesResponseBody) Validate() error {
	return dara.Validate(s)
}
