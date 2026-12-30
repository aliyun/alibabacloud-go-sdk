// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertRuleTemplateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteAlertRuleTemplateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteAlertRuleTemplateResponse
	GetStatusCode() *int32
	SetBody(v *DeleteAlertRuleTemplateResponseBody) *DeleteAlertRuleTemplateResponse
	GetBody() *DeleteAlertRuleTemplateResponseBody
}

type DeleteAlertRuleTemplateResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteAlertRuleTemplateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteAlertRuleTemplateResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertRuleTemplateResponse) GoString() string {
	return s.String()
}

func (s *DeleteAlertRuleTemplateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteAlertRuleTemplateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteAlertRuleTemplateResponse) GetBody() *DeleteAlertRuleTemplateResponseBody {
	return s.Body
}

func (s *DeleteAlertRuleTemplateResponse) SetHeaders(v map[string]*string) *DeleteAlertRuleTemplateResponse {
	s.Headers = v
	return s
}

func (s *DeleteAlertRuleTemplateResponse) SetStatusCode(v int32) *DeleteAlertRuleTemplateResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteAlertRuleTemplateResponse) SetBody(v *DeleteAlertRuleTemplateResponseBody) *DeleteAlertRuleTemplateResponse {
	s.Body = v
	return s
}

func (s *DeleteAlertRuleTemplateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
