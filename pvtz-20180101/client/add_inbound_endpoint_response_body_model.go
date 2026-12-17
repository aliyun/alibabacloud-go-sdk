// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddInboundEndpointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEndpointId(v string) *AddInboundEndpointResponseBody
	GetEndpointId() *string
	SetRequestId(v string) *AddInboundEndpointResponseBody
	GetRequestId() *string
}

type AddInboundEndpointResponseBody struct {
	// The endpoint ID.
	//
	// example:
	//
	// 872630462376975360
	EndpointId *string `json:"EndpointId,omitempty" xml:"EndpointId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 46973D4C-E3E4-4ABA-9190-9A9DE406C7E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s AddInboundEndpointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddInboundEndpointResponseBody) GoString() string {
	return s.String()
}

func (s *AddInboundEndpointResponseBody) GetEndpointId() *string {
	return s.EndpointId
}

func (s *AddInboundEndpointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddInboundEndpointResponseBody) SetEndpointId(v string) *AddInboundEndpointResponseBody {
	s.EndpointId = &v
	return s
}

func (s *AddInboundEndpointResponseBody) SetRequestId(v string) *AddInboundEndpointResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddInboundEndpointResponseBody) Validate() error {
	return dara.Validate(s)
}
