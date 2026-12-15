// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAuditRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAuditRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAuditRuleResponse
	GetStatusCode() *int32
	SetBody(v *CreateAuditRuleResponseBody) *CreateAuditRuleResponse
	GetBody() *CreateAuditRuleResponseBody
}

type CreateAuditRuleResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAuditRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAuditRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditRuleResponse) GoString() string {
	return s.String()
}

func (s *CreateAuditRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAuditRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAuditRuleResponse) GetBody() *CreateAuditRuleResponseBody {
	return s.Body
}

func (s *CreateAuditRuleResponse) SetHeaders(v map[string]*string) *CreateAuditRuleResponse {
	s.Headers = v
	return s
}

func (s *CreateAuditRuleResponse) SetStatusCode(v int32) *CreateAuditRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAuditRuleResponse) SetBody(v *CreateAuditRuleResponseBody) *CreateAuditRuleResponse {
	s.Body = v
	return s
}

func (s *CreateAuditRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
