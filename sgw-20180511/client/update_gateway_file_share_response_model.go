// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayFileShareResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateGatewayFileShareResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateGatewayFileShareResponse
	GetStatusCode() *int32
	SetBody(v *UpdateGatewayFileShareResponseBody) *UpdateGatewayFileShareResponse
	GetBody() *UpdateGatewayFileShareResponseBody
}

type UpdateGatewayFileShareResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateGatewayFileShareResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateGatewayFileShareResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayFileShareResponse) GoString() string {
	return s.String()
}

func (s *UpdateGatewayFileShareResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateGatewayFileShareResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateGatewayFileShareResponse) GetBody() *UpdateGatewayFileShareResponseBody {
	return s.Body
}

func (s *UpdateGatewayFileShareResponse) SetHeaders(v map[string]*string) *UpdateGatewayFileShareResponse {
	s.Headers = v
	return s
}

func (s *UpdateGatewayFileShareResponse) SetStatusCode(v int32) *UpdateGatewayFileShareResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateGatewayFileShareResponse) SetBody(v *UpdateGatewayFileShareResponseBody) *UpdateGatewayFileShareResponse {
	s.Body = v
	return s
}

func (s *UpdateGatewayFileShareResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
