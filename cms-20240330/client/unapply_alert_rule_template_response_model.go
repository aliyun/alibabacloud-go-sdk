// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnapplyAlertRuleTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UnapplyAlertRuleTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UnapplyAlertRuleTemplateResponse
	GetStatusCode() *int32
	SetBody(v *UnapplyAlertRuleTemplateResponseBody) *UnapplyAlertRuleTemplateResponse
	GetBody() *UnapplyAlertRuleTemplateResponseBody
}

type UnapplyAlertRuleTemplateResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UnapplyAlertRuleTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UnapplyAlertRuleTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s UnapplyAlertRuleTemplateResponse) GoString() string {
	return s.String()
}

func (s *UnapplyAlertRuleTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UnapplyAlertRuleTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UnapplyAlertRuleTemplateResponse) GetBody() *UnapplyAlertRuleTemplateResponseBody {
	return s.Body
}

func (s *UnapplyAlertRuleTemplateResponse) SetHeaders(v map[string]*string) *UnapplyAlertRuleTemplateResponse {
	s.Headers = v
	return s
}

func (s *UnapplyAlertRuleTemplateResponse) SetStatusCode(v int32) *UnapplyAlertRuleTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *UnapplyAlertRuleTemplateResponse) SetBody(v *UnapplyAlertRuleTemplateResponseBody) *UnapplyAlertRuleTemplateResponse {
	s.Body = v
	return s
}

func (s *UnapplyAlertRuleTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
