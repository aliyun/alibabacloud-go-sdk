// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertRuleTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAlertRuleTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAlertRuleTemplateResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAlertRuleTemplateResponseBody) *UpdateAlertRuleTemplateResponse
	GetBody() *UpdateAlertRuleTemplateResponseBody
}

type UpdateAlertRuleTemplateResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAlertRuleTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAlertRuleTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleTemplateResponse) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAlertRuleTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAlertRuleTemplateResponse) GetBody() *UpdateAlertRuleTemplateResponseBody {
	return s.Body
}

func (s *UpdateAlertRuleTemplateResponse) SetHeaders(v map[string]*string) *UpdateAlertRuleTemplateResponse {
	s.Headers = v
	return s
}

func (s *UpdateAlertRuleTemplateResponse) SetStatusCode(v int32) *UpdateAlertRuleTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAlertRuleTemplateResponse) SetBody(v *UpdateAlertRuleTemplateResponseBody) *UpdateAlertRuleTemplateResponse {
	s.Body = v
	return s
}

func (s *UpdateAlertRuleTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
