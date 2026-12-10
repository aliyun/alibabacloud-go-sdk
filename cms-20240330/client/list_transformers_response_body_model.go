// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTransformersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTransformersResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListTransformersResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListTransformersResponseBody
	GetRequestId() *string
	SetTransformerList(v []*TransformerForView) *ListTransformersResponseBody
	GetTransformerList() []*TransformerForView
}

type ListTransformersResponseBody struct {
	// The maximum number of results per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// xxxxxxxxxx
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 111111-222-333-1111-33333
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of event transformers.
	TransformerList []*TransformerForView `json:"transformerList,omitempty" xml:"transformerList,omitempty" type:"Repeated"`
}

func (s ListTransformersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTransformersResponseBody) GoString() string {
	return s.String()
}

func (s *ListTransformersResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTransformersResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTransformersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTransformersResponseBody) GetTransformerList() []*TransformerForView {
	return s.TransformerList
}

func (s *ListTransformersResponseBody) SetMaxResults(v int32) *ListTransformersResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListTransformersResponseBody) SetNextToken(v string) *ListTransformersResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListTransformersResponseBody) SetRequestId(v string) *ListTransformersResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTransformersResponseBody) SetTransformerList(v []*TransformerForView) *ListTransformersResponseBody {
	s.TransformerList = v
	return s
}

func (s *ListTransformersResponseBody) Validate() error {
	if s.TransformerList != nil {
		for _, item := range s.TransformerList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
