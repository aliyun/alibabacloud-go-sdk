// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteGatewayInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteGatewayInstanceResponse
	GetStatusCode() *int32
	SetBody(v *DeleteGatewayInstanceResponseBody) *DeleteGatewayInstanceResponse
	GetBody() *DeleteGatewayInstanceResponseBody
}

type DeleteGatewayInstanceResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteGatewayInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteGatewayInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayInstanceResponse) GoString() string {
	return s.String()
}

func (s *DeleteGatewayInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteGatewayInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteGatewayInstanceResponse) GetBody() *DeleteGatewayInstanceResponseBody {
	return s.Body
}

func (s *DeleteGatewayInstanceResponse) SetHeaders(v map[string]*string) *DeleteGatewayInstanceResponse {
	s.Headers = v
	return s
}

func (s *DeleteGatewayInstanceResponse) SetStatusCode(v int32) *DeleteGatewayInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteGatewayInstanceResponse) SetBody(v *DeleteGatewayInstanceResponseBody) *DeleteGatewayInstanceResponse {
	s.Body = v
	return s
}

func (s *DeleteGatewayInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
