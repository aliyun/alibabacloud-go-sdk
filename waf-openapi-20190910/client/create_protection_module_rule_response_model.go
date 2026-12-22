// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProtectionModuleRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateProtectionModuleRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateProtectionModuleRuleResponse
	GetStatusCode() *int32
	SetBody(v *CreateProtectionModuleRuleResponseBody) *CreateProtectionModuleRuleResponse
	GetBody() *CreateProtectionModuleRuleResponseBody
}

type CreateProtectionModuleRuleResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateProtectionModuleRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateProtectionModuleRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateProtectionModuleRuleResponse) GoString() string {
	return s.String()
}

func (s *CreateProtectionModuleRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateProtectionModuleRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateProtectionModuleRuleResponse) GetBody() *CreateProtectionModuleRuleResponseBody {
	return s.Body
}

func (s *CreateProtectionModuleRuleResponse) SetHeaders(v map[string]*string) *CreateProtectionModuleRuleResponse {
	s.Headers = v
	return s
}

func (s *CreateProtectionModuleRuleResponse) SetStatusCode(v int32) *CreateProtectionModuleRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateProtectionModuleRuleResponse) SetBody(v *CreateProtectionModuleRuleResponseBody) *CreateProtectionModuleRuleResponse {
	s.Body = v
	return s
}

func (s *CreateProtectionModuleRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
