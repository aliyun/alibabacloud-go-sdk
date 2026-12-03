// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteVpcTunnelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteVpcTunnelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteVpcTunnelResponse
	GetStatusCode() *int32
	SetBody(v *DeleteVpcTunnelResponseBody) *DeleteVpcTunnelResponse
	GetBody() *DeleteVpcTunnelResponseBody
}

type DeleteVpcTunnelResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteVpcTunnelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteVpcTunnelResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteVpcTunnelResponse) GoString() string {
	return s.String()
}

func (s *DeleteVpcTunnelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteVpcTunnelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteVpcTunnelResponse) GetBody() *DeleteVpcTunnelResponseBody {
	return s.Body
}

func (s *DeleteVpcTunnelResponse) SetHeaders(v map[string]*string) *DeleteVpcTunnelResponse {
	s.Headers = v
	return s
}

func (s *DeleteVpcTunnelResponse) SetStatusCode(v int32) *DeleteVpcTunnelResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteVpcTunnelResponse) SetBody(v *DeleteVpcTunnelResponseBody) *DeleteVpcTunnelResponse {
	s.Body = v
	return s
}

func (s *DeleteVpcTunnelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
