// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveQuotaRoutingRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveQuotaRoutingRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveQuotaRoutingRuleResponse
	GetStatusCode() *int32
	SetBody(v *RemoveQuotaRoutingRuleResponseBody) *RemoveQuotaRoutingRuleResponse
	GetBody() *RemoveQuotaRoutingRuleResponseBody
}

type RemoveQuotaRoutingRuleResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveQuotaRoutingRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveQuotaRoutingRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveQuotaRoutingRuleResponse) GoString() string {
	return s.String()
}

func (s *RemoveQuotaRoutingRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveQuotaRoutingRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveQuotaRoutingRuleResponse) GetBody() *RemoveQuotaRoutingRuleResponseBody {
	return s.Body
}

func (s *RemoveQuotaRoutingRuleResponse) SetHeaders(v map[string]*string) *RemoveQuotaRoutingRuleResponse {
	s.Headers = v
	return s
}

func (s *RemoveQuotaRoutingRuleResponse) SetStatusCode(v int32) *RemoveQuotaRoutingRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveQuotaRoutingRuleResponse) SetBody(v *RemoveQuotaRoutingRuleResponseBody) *RemoveQuotaRoutingRuleResponse {
	s.Body = v
	return s
}

func (s *RemoveQuotaRoutingRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
