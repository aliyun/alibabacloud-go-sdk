// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInboundEndpointResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteInboundEndpointResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteInboundEndpointResponse
	GetStatusCode() *int32
	SetBody(v *DeleteInboundEndpointResponseBody) *DeleteInboundEndpointResponse
	GetBody() *DeleteInboundEndpointResponseBody
}

type DeleteInboundEndpointResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteInboundEndpointResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteInboundEndpointResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteInboundEndpointResponse) GoString() string {
	return s.String()
}

func (s *DeleteInboundEndpointResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteInboundEndpointResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteInboundEndpointResponse) GetBody() *DeleteInboundEndpointResponseBody {
	return s.Body
}

func (s *DeleteInboundEndpointResponse) SetHeaders(v map[string]*string) *DeleteInboundEndpointResponse {
	s.Headers = v
	return s
}

func (s *DeleteInboundEndpointResponse) SetStatusCode(v int32) *DeleteInboundEndpointResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteInboundEndpointResponse) SetBody(v *DeleteInboundEndpointResponseBody) *DeleteInboundEndpointResponse {
	s.Body = v
	return s
}

func (s *DeleteInboundEndpointResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
