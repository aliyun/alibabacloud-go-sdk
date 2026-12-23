// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidateResponseRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ValidateResponseRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ValidateResponseRuleResponse
	GetStatusCode() *int32
	SetBody(v *ValidateResponseRuleResponseBody) *ValidateResponseRuleResponse
	GetBody() *ValidateResponseRuleResponseBody
}

type ValidateResponseRuleResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ValidateResponseRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ValidateResponseRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s ValidateResponseRuleResponse) GoString() string {
	return s.String()
}

func (s *ValidateResponseRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ValidateResponseRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ValidateResponseRuleResponse) GetBody() *ValidateResponseRuleResponseBody {
	return s.Body
}

func (s *ValidateResponseRuleResponse) SetHeaders(v map[string]*string) *ValidateResponseRuleResponse {
	s.Headers = v
	return s
}

func (s *ValidateResponseRuleResponse) SetStatusCode(v int32) *ValidateResponseRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *ValidateResponseRuleResponse) SetBody(v *ValidateResponseRuleResponseBody) *ValidateResponseRuleResponse {
	s.Body = v
	return s
}

func (s *ValidateResponseRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
