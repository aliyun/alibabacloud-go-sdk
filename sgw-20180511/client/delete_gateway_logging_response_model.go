// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayLoggingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteGatewayLoggingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteGatewayLoggingResponse
	GetStatusCode() *int32
	SetBody(v *DeleteGatewayLoggingResponseBody) *DeleteGatewayLoggingResponse
	GetBody() *DeleteGatewayLoggingResponseBody
}

type DeleteGatewayLoggingResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteGatewayLoggingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteGatewayLoggingResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayLoggingResponse) GoString() string {
	return s.String()
}

func (s *DeleteGatewayLoggingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteGatewayLoggingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteGatewayLoggingResponse) GetBody() *DeleteGatewayLoggingResponseBody {
	return s.Body
}

func (s *DeleteGatewayLoggingResponse) SetHeaders(v map[string]*string) *DeleteGatewayLoggingResponse {
	s.Headers = v
	return s
}

func (s *DeleteGatewayLoggingResponse) SetStatusCode(v int32) *DeleteGatewayLoggingResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteGatewayLoggingResponse) SetBody(v *DeleteGatewayLoggingResponseBody) *DeleteGatewayLoggingResponse {
	s.Body = v
	return s
}

func (s *DeleteGatewayLoggingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
