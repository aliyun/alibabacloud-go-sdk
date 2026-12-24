// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopGatewayResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StopGatewayResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StopGatewayResponse
	GetStatusCode() *int32
	SetBody(v *StopGatewayResponseBody) *StopGatewayResponse
	GetBody() *StopGatewayResponseBody
}

type StopGatewayResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *StopGatewayResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StopGatewayResponse) String() string {
	return dara.Prettify(s)
}

func (s StopGatewayResponse) GoString() string {
	return s.String()
}

func (s *StopGatewayResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StopGatewayResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StopGatewayResponse) GetBody() *StopGatewayResponseBody {
	return s.Body
}

func (s *StopGatewayResponse) SetHeaders(v map[string]*string) *StopGatewayResponse {
	s.Headers = v
	return s
}

func (s *StopGatewayResponse) SetStatusCode(v int32) *StopGatewayResponse {
	s.StatusCode = &v
	return s
}

func (s *StopGatewayResponse) SetBody(v *StopGatewayResponseBody) *StopGatewayResponse {
	s.Body = v
	return s
}

func (s *StopGatewayResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
