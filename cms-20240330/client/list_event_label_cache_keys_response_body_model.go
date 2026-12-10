// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventLabelCacheKeysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetKeys(v []*string) *ListEventLabelCacheKeysResponseBody
	GetKeys() []*string
	SetMaxResults(v int32) *ListEventLabelCacheKeysResponseBody
	GetMaxResults() *int32
	SetRequestId(v string) *ListEventLabelCacheKeysResponseBody
	GetRequestId() *string
}

type ListEventLabelCacheKeysResponseBody struct {
	// The list of all matched tag keys.
	Keys []*string `json:"keys,omitempty" xml:"keys,omitempty" type:"Repeated"`
	// The maximum number of results returned for the current request.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The unique ID of the request.
	//
	// example:
	//
	// E5B1D3D4-BB28-5996-8AD2-***********
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListEventLabelCacheKeysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEventLabelCacheKeysResponseBody) GoString() string {
	return s.String()
}

func (s *ListEventLabelCacheKeysResponseBody) GetKeys() []*string {
	return s.Keys
}

func (s *ListEventLabelCacheKeysResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventLabelCacheKeysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEventLabelCacheKeysResponseBody) SetKeys(v []*string) *ListEventLabelCacheKeysResponseBody {
	s.Keys = v
	return s
}

func (s *ListEventLabelCacheKeysResponseBody) SetMaxResults(v int32) *ListEventLabelCacheKeysResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEventLabelCacheKeysResponseBody) SetRequestId(v string) *ListEventLabelCacheKeysResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEventLabelCacheKeysResponseBody) Validate() error {
	return dara.Validate(s)
}
