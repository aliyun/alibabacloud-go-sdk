// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayClassResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyGatewayClassResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyGatewayClassResponse
	GetStatusCode() *int32
	SetBody(v *ModifyGatewayClassResponseBody) *ModifyGatewayClassResponse
	GetBody() *ModifyGatewayClassResponseBody
}

type ModifyGatewayClassResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyGatewayClassResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyGatewayClassResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayClassResponse) GoString() string {
	return s.String()
}

func (s *ModifyGatewayClassResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyGatewayClassResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyGatewayClassResponse) GetBody() *ModifyGatewayClassResponseBody {
	return s.Body
}

func (s *ModifyGatewayClassResponse) SetHeaders(v map[string]*string) *ModifyGatewayClassResponse {
	s.Headers = v
	return s
}

func (s *ModifyGatewayClassResponse) SetStatusCode(v int32) *ModifyGatewayClassResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyGatewayClassResponse) SetBody(v *ModifyGatewayClassResponseBody) *ModifyGatewayClassResponse {
	s.Body = v
	return s
}

func (s *ModifyGatewayClassResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
