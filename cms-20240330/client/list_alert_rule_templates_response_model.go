// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRuleTemplatesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAlertRuleTemplatesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAlertRuleTemplatesResponse
	GetStatusCode() *int32
	SetBody(v *ListAlertRuleTemplatesResponseBody) *ListAlertRuleTemplatesResponse
	GetBody() *ListAlertRuleTemplatesResponseBody
}

type ListAlertRuleTemplatesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAlertRuleTemplatesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAlertRuleTemplatesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRuleTemplatesResponse) GoString() string {
	return s.String()
}

func (s *ListAlertRuleTemplatesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAlertRuleTemplatesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAlertRuleTemplatesResponse) GetBody() *ListAlertRuleTemplatesResponseBody {
	return s.Body
}

func (s *ListAlertRuleTemplatesResponse) SetHeaders(v map[string]*string) *ListAlertRuleTemplatesResponse {
	s.Headers = v
	return s
}

func (s *ListAlertRuleTemplatesResponse) SetStatusCode(v int32) *ListAlertRuleTemplatesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAlertRuleTemplatesResponse) SetBody(v *ListAlertRuleTemplatesResponseBody) *ListAlertRuleTemplatesResponse {
	s.Body = v
	return s
}

func (s *ListAlertRuleTemplatesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
