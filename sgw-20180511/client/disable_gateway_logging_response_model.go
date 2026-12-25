// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableGatewayLoggingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableGatewayLoggingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableGatewayLoggingResponse
	GetStatusCode() *int32
	SetBody(v *DisableGatewayLoggingResponseBody) *DisableGatewayLoggingResponse
	GetBody() *DisableGatewayLoggingResponseBody
}

type DisableGatewayLoggingResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableGatewayLoggingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableGatewayLoggingResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableGatewayLoggingResponse) GoString() string {
	return s.String()
}

func (s *DisableGatewayLoggingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableGatewayLoggingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableGatewayLoggingResponse) GetBody() *DisableGatewayLoggingResponseBody {
	return s.Body
}

func (s *DisableGatewayLoggingResponse) SetHeaders(v map[string]*string) *DisableGatewayLoggingResponse {
	s.Headers = v
	return s
}

func (s *DisableGatewayLoggingResponse) SetStatusCode(v int32) *DisableGatewayLoggingResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableGatewayLoggingResponse) SetBody(v *DisableGatewayLoggingResponseBody) *DisableGatewayLoggingResponse {
	s.Body = v
	return s
}

func (s *DisableGatewayLoggingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
