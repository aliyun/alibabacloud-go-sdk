// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeGatewayChargeTypeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ChangeGatewayChargeTypeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ChangeGatewayChargeTypeResponse
	GetStatusCode() *int32
	SetBody(v *ChangeGatewayChargeTypeResponseBody) *ChangeGatewayChargeTypeResponse
	GetBody() *ChangeGatewayChargeTypeResponseBody
}

type ChangeGatewayChargeTypeResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ChangeGatewayChargeTypeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ChangeGatewayChargeTypeResponse) String() string {
	return dara.Prettify(s)
}

func (s ChangeGatewayChargeTypeResponse) GoString() string {
	return s.String()
}

func (s *ChangeGatewayChargeTypeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ChangeGatewayChargeTypeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ChangeGatewayChargeTypeResponse) GetBody() *ChangeGatewayChargeTypeResponseBody {
	return s.Body
}

func (s *ChangeGatewayChargeTypeResponse) SetHeaders(v map[string]*string) *ChangeGatewayChargeTypeResponse {
	s.Headers = v
	return s
}

func (s *ChangeGatewayChargeTypeResponse) SetStatusCode(v int32) *ChangeGatewayChargeTypeResponse {
	s.StatusCode = &v
	return s
}

func (s *ChangeGatewayChargeTypeResponse) SetBody(v *ChangeGatewayChargeTypeResponseBody) *ChangeGatewayChargeTypeResponse {
	s.Body = v
	return s
}

func (s *ChangeGatewayChargeTypeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
