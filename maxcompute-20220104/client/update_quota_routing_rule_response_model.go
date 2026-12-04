// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateQuotaRoutingRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateQuotaRoutingRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateQuotaRoutingRuleResponse
	GetStatusCode() *int32
	SetBody(v *UpdateQuotaRoutingRuleResponseBody) *UpdateQuotaRoutingRuleResponse
	GetBody() *UpdateQuotaRoutingRuleResponseBody
}

type UpdateQuotaRoutingRuleResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateQuotaRoutingRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateQuotaRoutingRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateQuotaRoutingRuleResponse) GoString() string {
	return s.String()
}

func (s *UpdateQuotaRoutingRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateQuotaRoutingRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateQuotaRoutingRuleResponse) GetBody() *UpdateQuotaRoutingRuleResponseBody {
	return s.Body
}

func (s *UpdateQuotaRoutingRuleResponse) SetHeaders(v map[string]*string) *UpdateQuotaRoutingRuleResponse {
	s.Headers = v
	return s
}

func (s *UpdateQuotaRoutingRuleResponse) SetStatusCode(v int32) *UpdateQuotaRoutingRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateQuotaRoutingRuleResponse) SetBody(v *UpdateQuotaRoutingRuleResponseBody) *UpdateQuotaRoutingRuleResponse {
	s.Body = v
	return s
}

func (s *UpdateQuotaRoutingRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
