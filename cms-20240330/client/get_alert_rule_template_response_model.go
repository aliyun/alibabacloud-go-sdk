// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertRuleTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAlertRuleTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAlertRuleTemplateResponse
	GetStatusCode() *int32
	SetBody(v *GetAlertRuleTemplateResponseBody) *GetAlertRuleTemplateResponse
	GetBody() *GetAlertRuleTemplateResponseBody
}

type GetAlertRuleTemplateResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAlertRuleTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAlertRuleTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAlertRuleTemplateResponse) GoString() string {
	return s.String()
}

func (s *GetAlertRuleTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAlertRuleTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAlertRuleTemplateResponse) GetBody() *GetAlertRuleTemplateResponseBody {
	return s.Body
}

func (s *GetAlertRuleTemplateResponse) SetHeaders(v map[string]*string) *GetAlertRuleTemplateResponse {
	s.Headers = v
	return s
}

func (s *GetAlertRuleTemplateResponse) SetStatusCode(v int32) *GetAlertRuleTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAlertRuleTemplateResponse) SetBody(v *GetAlertRuleTemplateResponseBody) *GetAlertRuleTemplateResponse {
	s.Body = v
	return s
}

func (s *GetAlertRuleTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
