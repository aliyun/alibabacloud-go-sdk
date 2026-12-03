// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateVpcTunnelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateVpcTunnelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateVpcTunnelResponse
	GetStatusCode() *int32
	SetBody(v *UpdateVpcTunnelResponseBody) *UpdateVpcTunnelResponse
	GetBody() *UpdateVpcTunnelResponseBody
}

type UpdateVpcTunnelResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateVpcTunnelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateVpcTunnelResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateVpcTunnelResponse) GoString() string {
	return s.String()
}

func (s *UpdateVpcTunnelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateVpcTunnelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateVpcTunnelResponse) GetBody() *UpdateVpcTunnelResponseBody {
	return s.Body
}

func (s *UpdateVpcTunnelResponse) SetHeaders(v map[string]*string) *UpdateVpcTunnelResponse {
	s.Headers = v
	return s
}

func (s *UpdateVpcTunnelResponse) SetStatusCode(v int32) *UpdateVpcTunnelResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateVpcTunnelResponse) SetBody(v *UpdateVpcTunnelResponseBody) *UpdateVpcTunnelResponse {
	s.Body = v
	return s
}

func (s *UpdateVpcTunnelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
