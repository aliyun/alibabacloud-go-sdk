// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewaySMBSecurityStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetGatewaySMBSecurityStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetGatewaySMBSecurityStrategyResponse
	GetStatusCode() *int32
	SetBody(v *SetGatewaySMBSecurityStrategyResponseBody) *SetGatewaySMBSecurityStrategyResponse
	GetBody() *SetGatewaySMBSecurityStrategyResponseBody
}

type SetGatewaySMBSecurityStrategyResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetGatewaySMBSecurityStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetGatewaySMBSecurityStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s SetGatewaySMBSecurityStrategyResponse) GoString() string {
	return s.String()
}

func (s *SetGatewaySMBSecurityStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetGatewaySMBSecurityStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetGatewaySMBSecurityStrategyResponse) GetBody() *SetGatewaySMBSecurityStrategyResponseBody {
	return s.Body
}

func (s *SetGatewaySMBSecurityStrategyResponse) SetHeaders(v map[string]*string) *SetGatewaySMBSecurityStrategyResponse {
	s.Headers = v
	return s
}

func (s *SetGatewaySMBSecurityStrategyResponse) SetStatusCode(v int32) *SetGatewaySMBSecurityStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyResponse) SetBody(v *SetGatewaySMBSecurityStrategyResponseBody) *SetGatewaySMBSecurityStrategyResponse {
	s.Body = v
	return s
}

func (s *SetGatewaySMBSecurityStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
