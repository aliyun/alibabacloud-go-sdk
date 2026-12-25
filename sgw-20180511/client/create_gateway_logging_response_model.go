// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayLoggingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateGatewayLoggingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateGatewayLoggingResponse
	GetStatusCode() *int32
	SetBody(v *CreateGatewayLoggingResponseBody) *CreateGatewayLoggingResponse
	GetBody() *CreateGatewayLoggingResponseBody
}

type CreateGatewayLoggingResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateGatewayLoggingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateGatewayLoggingResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayLoggingResponse) GoString() string {
	return s.String()
}

func (s *CreateGatewayLoggingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateGatewayLoggingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateGatewayLoggingResponse) GetBody() *CreateGatewayLoggingResponseBody {
	return s.Body
}

func (s *CreateGatewayLoggingResponse) SetHeaders(v map[string]*string) *CreateGatewayLoggingResponse {
	s.Headers = v
	return s
}

func (s *CreateGatewayLoggingResponse) SetStatusCode(v int32) *CreateGatewayLoggingResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateGatewayLoggingResponse) SetBody(v *CreateGatewayLoggingResponseBody) *CreateGatewayLoggingResponse {
	s.Body = v
	return s
}

func (s *CreateGatewayLoggingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
