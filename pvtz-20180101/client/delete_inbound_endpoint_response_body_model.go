// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInboundEndpointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteInboundEndpointResponseBody
	GetRequestId() *string
}

type DeleteInboundEndpointResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 39CB16E5-4180-49F2-A060-23C0ECEB80D9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteInboundEndpointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteInboundEndpointResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteInboundEndpointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteInboundEndpointResponseBody) SetRequestId(v string) *DeleteInboundEndpointResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteInboundEndpointResponseBody) Validate() error {
	return dara.Validate(s)
}
