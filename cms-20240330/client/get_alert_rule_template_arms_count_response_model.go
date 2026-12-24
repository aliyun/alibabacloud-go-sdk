// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertRuleTemplateArmsCountResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAlertRuleTemplateArmsCountResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAlertRuleTemplateArmsCountResponse
	GetStatusCode() *int32
	SetBody(v *GetAlertRuleTemplateArmsCountResponseBody) *GetAlertRuleTemplateArmsCountResponse
	GetBody() *GetAlertRuleTemplateArmsCountResponseBody
}

type GetAlertRuleTemplateArmsCountResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAlertRuleTemplateArmsCountResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAlertRuleTemplateArmsCountResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAlertRuleTemplateArmsCountResponse) GoString() string {
	return s.String()
}

func (s *GetAlertRuleTemplateArmsCountResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAlertRuleTemplateArmsCountResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAlertRuleTemplateArmsCountResponse) GetBody() *GetAlertRuleTemplateArmsCountResponseBody {
	return s.Body
}

func (s *GetAlertRuleTemplateArmsCountResponse) SetHeaders(v map[string]*string) *GetAlertRuleTemplateArmsCountResponse {
	s.Headers = v
	return s
}

func (s *GetAlertRuleTemplateArmsCountResponse) SetStatusCode(v int32) *GetAlertRuleTemplateArmsCountResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAlertRuleTemplateArmsCountResponse) SetBody(v *GetAlertRuleTemplateArmsCountResponseBody) *GetAlertRuleTemplateArmsCountResponse {
	s.Body = v
	return s
}

func (s *GetAlertRuleTemplateArmsCountResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
