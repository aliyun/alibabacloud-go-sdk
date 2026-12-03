// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpcTunnelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateVpcTunnelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateVpcTunnelResponse
	GetStatusCode() *int32
	SetBody(v *CreateVpcTunnelResponseBody) *CreateVpcTunnelResponse
	GetBody() *CreateVpcTunnelResponseBody
}

type CreateVpcTunnelResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateVpcTunnelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateVpcTunnelResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcTunnelResponse) GoString() string {
	return s.String()
}

func (s *CreateVpcTunnelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateVpcTunnelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateVpcTunnelResponse) GetBody() *CreateVpcTunnelResponseBody {
	return s.Body
}

func (s *CreateVpcTunnelResponse) SetHeaders(v map[string]*string) *CreateVpcTunnelResponse {
	s.Headers = v
	return s
}

func (s *CreateVpcTunnelResponse) SetStatusCode(v int32) *CreateVpcTunnelResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateVpcTunnelResponse) SetBody(v *CreateVpcTunnelResponseBody) *CreateVpcTunnelResponse {
	s.Body = v
	return s
}

func (s *CreateVpcTunnelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
