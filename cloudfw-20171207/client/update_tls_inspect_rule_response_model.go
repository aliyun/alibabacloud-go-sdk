// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTlsInspectRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTlsInspectRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTlsInspectRuleResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTlsInspectRuleResponseBody) *UpdateTlsInspectRuleResponse
	GetBody() *UpdateTlsInspectRuleResponseBody
}

type UpdateTlsInspectRuleResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTlsInspectRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTlsInspectRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTlsInspectRuleResponse) GoString() string {
	return s.String()
}

func (s *UpdateTlsInspectRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTlsInspectRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTlsInspectRuleResponse) GetBody() *UpdateTlsInspectRuleResponseBody {
	return s.Body
}

func (s *UpdateTlsInspectRuleResponse) SetHeaders(v map[string]*string) *UpdateTlsInspectRuleResponse {
	s.Headers = v
	return s
}

func (s *UpdateTlsInspectRuleResponse) SetStatusCode(v int32) *UpdateTlsInspectRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTlsInspectRuleResponse) SetBody(v *UpdateTlsInspectRuleResponseBody) *UpdateTlsInspectRuleResponse {
	s.Body = v
	return s
}

func (s *UpdateTlsInspectRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
