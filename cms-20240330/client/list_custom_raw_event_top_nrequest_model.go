// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomRawEventTopNRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListCustomRawEventTopNRequest
	GetMaxResults() *int32
}

type ListCustomRawEventTopNRequest struct {
	// The maximum number of raw events to return. Default value: 10. If the value exceeds 10, it is treated as 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
}

func (s ListCustomRawEventTopNRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCustomRawEventTopNRequest) GoString() string {
	return s.String()
}

func (s *ListCustomRawEventTopNRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListCustomRawEventTopNRequest) SetMaxResults(v int32) *ListCustomRawEventTopNRequest {
	s.MaxResults = &v
	return s
}

func (s *ListCustomRawEventTopNRequest) Validate() error {
	return dara.Validate(s)
}
