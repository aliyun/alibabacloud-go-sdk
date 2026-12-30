// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRuleTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAlertRuleTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAlertRuleTemplateResponse
	GetStatusCode() *int32
	SetBody(v *ListAlertRuleTemplateResponseBody) *ListAlertRuleTemplateResponse
	GetBody() *ListAlertRuleTemplateResponseBody
}

type ListAlertRuleTemplateResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAlertRuleTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAlertRuleTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRuleTemplateResponse) GoString() string {
	return s.String()
}

func (s *ListAlertRuleTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAlertRuleTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAlertRuleTemplateResponse) GetBody() *ListAlertRuleTemplateResponseBody {
	return s.Body
}

func (s *ListAlertRuleTemplateResponse) SetHeaders(v map[string]*string) *ListAlertRuleTemplateResponse {
	s.Headers = v
	return s
}

func (s *ListAlertRuleTemplateResponse) SetStatusCode(v int32) *ListAlertRuleTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAlertRuleTemplateResponse) SetBody(v *ListAlertRuleTemplateResponseBody) *ListAlertRuleTemplateResponse {
	s.Body = v
	return s
}

func (s *ListAlertRuleTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
