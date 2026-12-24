// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPatchAlertRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PatchAlertRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PatchAlertRuleResponse
	GetStatusCode() *int32
	SetBody(v *PatchAlertRuleResponseBody) *PatchAlertRuleResponse
	GetBody() *PatchAlertRuleResponseBody
}

type PatchAlertRuleResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PatchAlertRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PatchAlertRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s PatchAlertRuleResponse) GoString() string {
	return s.String()
}

func (s *PatchAlertRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PatchAlertRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PatchAlertRuleResponse) GetBody() *PatchAlertRuleResponseBody {
	return s.Body
}

func (s *PatchAlertRuleResponse) SetHeaders(v map[string]*string) *PatchAlertRuleResponse {
	s.Headers = v
	return s
}

func (s *PatchAlertRuleResponse) SetStatusCode(v int32) *PatchAlertRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *PatchAlertRuleResponse) SetBody(v *PatchAlertRuleResponseBody) *PatchAlertRuleResponse {
	s.Body = v
	return s
}

func (s *PatchAlertRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
