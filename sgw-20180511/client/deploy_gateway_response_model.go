// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeployGatewayResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeployGatewayResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeployGatewayResponse
	GetStatusCode() *int32
	SetBody(v *DeployGatewayResponseBody) *DeployGatewayResponse
	GetBody() *DeployGatewayResponseBody
}

type DeployGatewayResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeployGatewayResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeployGatewayResponse) String() string {
	return dara.Prettify(s)
}

func (s DeployGatewayResponse) GoString() string {
	return s.String()
}

func (s *DeployGatewayResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeployGatewayResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeployGatewayResponse) GetBody() *DeployGatewayResponseBody {
	return s.Body
}

func (s *DeployGatewayResponse) SetHeaders(v map[string]*string) *DeployGatewayResponse {
	s.Headers = v
	return s
}

func (s *DeployGatewayResponse) SetStatusCode(v int32) *DeployGatewayResponse {
	s.StatusCode = &v
	return s
}

func (s *DeployGatewayResponse) SetBody(v *DeployGatewayResponseBody) *DeployGatewayResponse {
	s.Body = v
	return s
}

func (s *DeployGatewayResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
