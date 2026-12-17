// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateInboundEndpointResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateInboundEndpointResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateInboundEndpointResponse
	GetStatusCode() *int32
	SetBody(v *UpdateInboundEndpointResponseBody) *UpdateInboundEndpointResponse
	GetBody() *UpdateInboundEndpointResponseBody
}

type UpdateInboundEndpointResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateInboundEndpointResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateInboundEndpointResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateInboundEndpointResponse) GoString() string {
	return s.String()
}

func (s *UpdateInboundEndpointResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateInboundEndpointResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateInboundEndpointResponse) GetBody() *UpdateInboundEndpointResponseBody {
	return s.Body
}

func (s *UpdateInboundEndpointResponse) SetHeaders(v map[string]*string) *UpdateInboundEndpointResponse {
	s.Headers = v
	return s
}

func (s *UpdateInboundEndpointResponse) SetStatusCode(v int32) *UpdateInboundEndpointResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateInboundEndpointResponse) SetBody(v *UpdateInboundEndpointResponseBody) *UpdateInboundEndpointResponse {
	s.Body = v
	return s
}

func (s *UpdateInboundEndpointResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
