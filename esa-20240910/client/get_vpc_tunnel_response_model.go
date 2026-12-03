// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVpcTunnelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetVpcTunnelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetVpcTunnelResponse
	GetStatusCode() *int32
	SetBody(v *GetVpcTunnelResponseBody) *GetVpcTunnelResponse
	GetBody() *GetVpcTunnelResponseBody
}

type GetVpcTunnelResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetVpcTunnelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetVpcTunnelResponse) String() string {
	return dara.Prettify(s)
}

func (s GetVpcTunnelResponse) GoString() string {
	return s.String()
}

func (s *GetVpcTunnelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetVpcTunnelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetVpcTunnelResponse) GetBody() *GetVpcTunnelResponseBody {
	return s.Body
}

func (s *GetVpcTunnelResponse) SetHeaders(v map[string]*string) *GetVpcTunnelResponse {
	s.Headers = v
	return s
}

func (s *GetVpcTunnelResponse) SetStatusCode(v int32) *GetVpcTunnelResponse {
	s.StatusCode = &v
	return s
}

func (s *GetVpcTunnelResponse) SetBody(v *GetVpcTunnelResponseBody) *GetVpcTunnelResponse {
	s.Body = v
	return s
}

func (s *GetVpcTunnelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
