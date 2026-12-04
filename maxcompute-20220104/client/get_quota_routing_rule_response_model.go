// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQuotaRoutingRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetQuotaRoutingRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetQuotaRoutingRuleResponse
	GetStatusCode() *int32
	SetBody(v *GetQuotaRoutingRuleResponseBody) *GetQuotaRoutingRuleResponse
	GetBody() *GetQuotaRoutingRuleResponseBody
}

type GetQuotaRoutingRuleResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetQuotaRoutingRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetQuotaRoutingRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaRoutingRuleResponse) GoString() string {
	return s.String()
}

func (s *GetQuotaRoutingRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetQuotaRoutingRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetQuotaRoutingRuleResponse) GetBody() *GetQuotaRoutingRuleResponseBody {
	return s.Body
}

func (s *GetQuotaRoutingRuleResponse) SetHeaders(v map[string]*string) *GetQuotaRoutingRuleResponse {
	s.Headers = v
	return s
}

func (s *GetQuotaRoutingRuleResponse) SetStatusCode(v int32) *GetQuotaRoutingRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *GetQuotaRoutingRuleResponse) SetBody(v *GetQuotaRoutingRuleResponseBody) *GetQuotaRoutingRuleResponse {
	s.Body = v
	return s
}

func (s *GetQuotaRoutingRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
