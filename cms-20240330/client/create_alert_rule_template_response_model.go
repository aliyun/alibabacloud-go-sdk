// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAlertRuleTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAlertRuleTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAlertRuleTemplateResponse
	GetStatusCode() *int32
	SetBody(v *CreateAlertRuleTemplateResponseBody) *CreateAlertRuleTemplateResponse
	GetBody() *CreateAlertRuleTemplateResponseBody
}

type CreateAlertRuleTemplateResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAlertRuleTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAlertRuleTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertRuleTemplateResponse) GoString() string {
	return s.String()
}

func (s *CreateAlertRuleTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAlertRuleTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAlertRuleTemplateResponse) GetBody() *CreateAlertRuleTemplateResponseBody {
	return s.Body
}

func (s *CreateAlertRuleTemplateResponse) SetHeaders(v map[string]*string) *CreateAlertRuleTemplateResponse {
	s.Headers = v
	return s
}

func (s *CreateAlertRuleTemplateResponse) SetStatusCode(v int32) *CreateAlertRuleTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAlertRuleTemplateResponse) SetBody(v *CreateAlertRuleTemplateResponseBody) *CreateAlertRuleTemplateResponse {
	s.Body = v
	return s
}

func (s *CreateAlertRuleTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
