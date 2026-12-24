// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyGatewayResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyGatewayResponse
	GetStatusCode() *int32
	SetBody(v *ModifyGatewayResponseBody) *ModifyGatewayResponse
	GetBody() *ModifyGatewayResponseBody
}

type ModifyGatewayResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyGatewayResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyGatewayResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayResponse) GoString() string {
	return s.String()
}

func (s *ModifyGatewayResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyGatewayResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyGatewayResponse) GetBody() *ModifyGatewayResponseBody {
	return s.Body
}

func (s *ModifyGatewayResponse) SetHeaders(v map[string]*string) *ModifyGatewayResponse {
	s.Headers = v
	return s
}

func (s *ModifyGatewayResponse) SetStatusCode(v int32) *ModifyGatewayResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyGatewayResponse) SetBody(v *ModifyGatewayResponseBody) *ModifyGatewayResponse {
	s.Body = v
	return s
}

func (s *ModifyGatewayResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
