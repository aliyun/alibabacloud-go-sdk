// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventLabelCacheValuesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListEventLabelCacheValuesResponseBody
	GetMaxResults() *int32
	SetRequestId(v string) *ListEventLabelCacheValuesResponseBody
	GetRequestId() *string
	SetValues(v []*string) *ListEventLabelCacheValuesResponseBody
	GetValues() []*string
}

type ListEventLabelCacheValuesResponseBody struct {
	// The maximum number of results returned for the current request.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of all matched tag values.
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s ListEventLabelCacheValuesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEventLabelCacheValuesResponseBody) GoString() string {
	return s.String()
}

func (s *ListEventLabelCacheValuesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventLabelCacheValuesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEventLabelCacheValuesResponseBody) GetValues() []*string {
	return s.Values
}

func (s *ListEventLabelCacheValuesResponseBody) SetMaxResults(v int32) *ListEventLabelCacheValuesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEventLabelCacheValuesResponseBody) SetRequestId(v string) *ListEventLabelCacheValuesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEventLabelCacheValuesResponseBody) SetValues(v []*string) *ListEventLabelCacheValuesResponseBody {
	s.Values = v
	return s
}

func (s *ListEventLabelCacheValuesResponseBody) Validate() error {
	return dara.Validate(s)
}
