// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateInboundEndpointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateInboundEndpointResponseBody
	GetRequestId() *string
}

type UpdateInboundEndpointResponseBody struct {
	// The unique request ID.
	//
	// example:
	//
	// 0B7AD377-7E86-44A8-B9A8-53E8666E72FE
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateInboundEndpointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateInboundEndpointResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateInboundEndpointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateInboundEndpointResponseBody) SetRequestId(v string) *UpdateInboundEndpointResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateInboundEndpointResponseBody) Validate() error {
	return dara.Validate(s)
}
