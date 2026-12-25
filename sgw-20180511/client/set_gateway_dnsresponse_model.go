// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewayDNSResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetGatewayDNSResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetGatewayDNSResponse
	GetStatusCode() *int32
	SetBody(v *SetGatewayDNSResponseBody) *SetGatewayDNSResponse
	GetBody() *SetGatewayDNSResponseBody
}

type SetGatewayDNSResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetGatewayDNSResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetGatewayDNSResponse) String() string {
	return dara.Prettify(s)
}

func (s SetGatewayDNSResponse) GoString() string {
	return s.String()
}

func (s *SetGatewayDNSResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetGatewayDNSResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetGatewayDNSResponse) GetBody() *SetGatewayDNSResponseBody {
	return s.Body
}

func (s *SetGatewayDNSResponse) SetHeaders(v map[string]*string) *SetGatewayDNSResponse {
	s.Headers = v
	return s
}

func (s *SetGatewayDNSResponse) SetStatusCode(v int32) *SetGatewayDNSResponse {
	s.StatusCode = &v
	return s
}

func (s *SetGatewayDNSResponse) SetBody(v *SetGatewayDNSResponseBody) *SetGatewayDNSResponse {
	s.Body = v
	return s
}

func (s *SetGatewayDNSResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
