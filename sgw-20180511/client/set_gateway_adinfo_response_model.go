// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewayADInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetGatewayADInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetGatewayADInfoResponse
	GetStatusCode() *int32
	SetBody(v *SetGatewayADInfoResponseBody) *SetGatewayADInfoResponse
	GetBody() *SetGatewayADInfoResponseBody
}

type SetGatewayADInfoResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetGatewayADInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetGatewayADInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s SetGatewayADInfoResponse) GoString() string {
	return s.String()
}

func (s *SetGatewayADInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetGatewayADInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetGatewayADInfoResponse) GetBody() *SetGatewayADInfoResponseBody {
	return s.Body
}

func (s *SetGatewayADInfoResponse) SetHeaders(v map[string]*string) *SetGatewayADInfoResponse {
	s.Headers = v
	return s
}

func (s *SetGatewayADInfoResponse) SetStatusCode(v int32) *SetGatewayADInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *SetGatewayADInfoResponse) SetBody(v *SetGatewayADInfoResponseBody) *SetGatewayADInfoResponse {
	s.Body = v
	return s
}

func (s *SetGatewayADInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
