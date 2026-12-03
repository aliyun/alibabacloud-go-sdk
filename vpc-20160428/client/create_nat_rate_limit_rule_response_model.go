// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNatRateLimitRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateNatRateLimitRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateNatRateLimitRuleResponse
	GetStatusCode() *int32
	SetBody(v *CreateNatRateLimitRuleResponseBody) *CreateNatRateLimitRuleResponse
	GetBody() *CreateNatRateLimitRuleResponseBody
}

type CreateNatRateLimitRuleResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateNatRateLimitRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateNatRateLimitRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateNatRateLimitRuleResponse) GoString() string {
	return s.String()
}

func (s *CreateNatRateLimitRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateNatRateLimitRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateNatRateLimitRuleResponse) GetBody() *CreateNatRateLimitRuleResponseBody {
	return s.Body
}

func (s *CreateNatRateLimitRuleResponse) SetHeaders(v map[string]*string) *CreateNatRateLimitRuleResponse {
	s.Headers = v
	return s
}

func (s *CreateNatRateLimitRuleResponse) SetStatusCode(v int32) *CreateNatRateLimitRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateNatRateLimitRuleResponse) SetBody(v *CreateNatRateLimitRuleResponseBody) *CreateNatRateLimitRuleResponse {
	s.Body = v
	return s
}

func (s *CreateNatRateLimitRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
