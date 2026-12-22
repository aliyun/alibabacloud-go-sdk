// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteProtectionModuleRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteProtectionModuleRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteProtectionModuleRuleResponse
	GetStatusCode() *int32
	SetBody(v *DeleteProtectionModuleRuleResponseBody) *DeleteProtectionModuleRuleResponse
	GetBody() *DeleteProtectionModuleRuleResponseBody
}

type DeleteProtectionModuleRuleResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteProtectionModuleRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteProtectionModuleRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteProtectionModuleRuleResponse) GoString() string {
	return s.String()
}

func (s *DeleteProtectionModuleRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteProtectionModuleRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteProtectionModuleRuleResponse) GetBody() *DeleteProtectionModuleRuleResponseBody {
	return s.Body
}

func (s *DeleteProtectionModuleRuleResponse) SetHeaders(v map[string]*string) *DeleteProtectionModuleRuleResponse {
	s.Headers = v
	return s
}

func (s *DeleteProtectionModuleRuleResponse) SetStatusCode(v int32) *DeleteProtectionModuleRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteProtectionModuleRuleResponse) SetBody(v *DeleteProtectionModuleRuleResponseBody) *DeleteProtectionModuleRuleResponse {
	s.Body = v
	return s
}

func (s *DeleteProtectionModuleRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
