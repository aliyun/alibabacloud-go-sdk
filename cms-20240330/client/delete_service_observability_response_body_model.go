// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteServiceObservabilityResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteServiceObservabilityResponseBody
	GetRequestId() *string
}

type DeleteServiceObservabilityResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 7F3E2D1C-6B4A-4C8D-9E0F-1234567890AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteServiceObservabilityResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteServiceObservabilityResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteServiceObservabilityResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteServiceObservabilityResponseBody) SetRequestId(v string) *DeleteServiceObservabilityResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteServiceObservabilityResponseBody) Validate() error {
	return dara.Validate(s)
}
