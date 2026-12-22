// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionModuleRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyProtectionModuleRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyProtectionModuleRuleResponse
	GetStatusCode() *int32
	SetBody(v *ModifyProtectionModuleRuleResponseBody) *ModifyProtectionModuleRuleResponse
	GetBody() *ModifyProtectionModuleRuleResponseBody
}

type ModifyProtectionModuleRuleResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyProtectionModuleRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyProtectionModuleRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionModuleRuleResponse) GoString() string {
	return s.String()
}

func (s *ModifyProtectionModuleRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyProtectionModuleRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyProtectionModuleRuleResponse) GetBody() *ModifyProtectionModuleRuleResponseBody {
	return s.Body
}

func (s *ModifyProtectionModuleRuleResponse) SetHeaders(v map[string]*string) *ModifyProtectionModuleRuleResponse {
	s.Headers = v
	return s
}

func (s *ModifyProtectionModuleRuleResponse) SetStatusCode(v int32) *ModifyProtectionModuleRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyProtectionModuleRuleResponse) SetBody(v *ModifyProtectionModuleRuleResponseBody) *ModifyProtectionModuleRuleResponse {
	s.Body = v
	return s
}

func (s *ModifyProtectionModuleRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
