// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateQuotaRoutingRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateQuotaRoutingRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateQuotaRoutingRuleResponse
	GetStatusCode() *int32
	SetBody(v *CreateQuotaRoutingRuleResponseBody) *CreateQuotaRoutingRuleResponse
	GetBody() *CreateQuotaRoutingRuleResponseBody
}

type CreateQuotaRoutingRuleResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateQuotaRoutingRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateQuotaRoutingRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateQuotaRoutingRuleResponse) GoString() string {
	return s.String()
}

func (s *CreateQuotaRoutingRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateQuotaRoutingRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateQuotaRoutingRuleResponse) GetBody() *CreateQuotaRoutingRuleResponseBody {
	return s.Body
}

func (s *CreateQuotaRoutingRuleResponse) SetHeaders(v map[string]*string) *CreateQuotaRoutingRuleResponse {
	s.Headers = v
	return s
}

func (s *CreateQuotaRoutingRuleResponse) SetStatusCode(v int32) *CreateQuotaRoutingRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateQuotaRoutingRuleResponse) SetBody(v *CreateQuotaRoutingRuleResponseBody) *CreateQuotaRoutingRuleResponse {
	s.Body = v
	return s
}

func (s *CreateQuotaRoutingRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
