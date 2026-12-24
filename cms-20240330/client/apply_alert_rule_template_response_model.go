// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyAlertRuleTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ApplyAlertRuleTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ApplyAlertRuleTemplateResponse
	GetStatusCode() *int32
	SetBody(v *ApplyAlertRuleTemplateResponseBody) *ApplyAlertRuleTemplateResponse
	GetBody() *ApplyAlertRuleTemplateResponseBody
}

type ApplyAlertRuleTemplateResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ApplyAlertRuleTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ApplyAlertRuleTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s ApplyAlertRuleTemplateResponse) GoString() string {
	return s.String()
}

func (s *ApplyAlertRuleTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ApplyAlertRuleTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ApplyAlertRuleTemplateResponse) GetBody() *ApplyAlertRuleTemplateResponseBody {
	return s.Body
}

func (s *ApplyAlertRuleTemplateResponse) SetHeaders(v map[string]*string) *ApplyAlertRuleTemplateResponse {
	s.Headers = v
	return s
}

func (s *ApplyAlertRuleTemplateResponse) SetStatusCode(v int32) *ApplyAlertRuleTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *ApplyAlertRuleTemplateResponse) SetBody(v *ApplyAlertRuleTemplateResponseBody) *ApplyAlertRuleTemplateResponse {
	s.Body = v
	return s
}

func (s *ApplyAlertRuleTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
