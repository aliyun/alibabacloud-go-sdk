// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddInboundEndpointResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddInboundEndpointResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddInboundEndpointResponse
	GetStatusCode() *int32
	SetBody(v *AddInboundEndpointResponseBody) *AddInboundEndpointResponse
	GetBody() *AddInboundEndpointResponseBody
}

type AddInboundEndpointResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddInboundEndpointResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddInboundEndpointResponse) String() string {
	return dara.Prettify(s)
}

func (s AddInboundEndpointResponse) GoString() string {
	return s.String()
}

func (s *AddInboundEndpointResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddInboundEndpointResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddInboundEndpointResponse) GetBody() *AddInboundEndpointResponseBody {
	return s.Body
}

func (s *AddInboundEndpointResponse) SetHeaders(v map[string]*string) *AddInboundEndpointResponse {
	s.Headers = v
	return s
}

func (s *AddInboundEndpointResponse) SetStatusCode(v int32) *AddInboundEndpointResponse {
	s.StatusCode = &v
	return s
}

func (s *AddInboundEndpointResponse) SetBody(v *AddInboundEndpointResponseBody) *AddInboundEndpointResponse {
	s.Body = v
	return s
}

func (s *AddInboundEndpointResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
