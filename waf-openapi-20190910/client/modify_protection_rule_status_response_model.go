// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyProtectionRuleStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyProtectionRuleStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyProtectionRuleStatusResponse
	GetStatusCode() *int32
	SetBody(v *ModifyProtectionRuleStatusResponseBody) *ModifyProtectionRuleStatusResponse
	GetBody() *ModifyProtectionRuleStatusResponseBody
}

type ModifyProtectionRuleStatusResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyProtectionRuleStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyProtectionRuleStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyProtectionRuleStatusResponse) GoString() string {
	return s.String()
}

func (s *ModifyProtectionRuleStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyProtectionRuleStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyProtectionRuleStatusResponse) GetBody() *ModifyProtectionRuleStatusResponseBody {
	return s.Body
}

func (s *ModifyProtectionRuleStatusResponse) SetHeaders(v map[string]*string) *ModifyProtectionRuleStatusResponse {
	s.Headers = v
	return s
}

func (s *ModifyProtectionRuleStatusResponse) SetStatusCode(v int32) *ModifyProtectionRuleStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyProtectionRuleStatusResponse) SetBody(v *ModifyProtectionRuleStatusResponseBody) *ModifyProtectionRuleStatusResponse {
	s.Body = v
	return s
}

func (s *ModifyProtectionRuleStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
