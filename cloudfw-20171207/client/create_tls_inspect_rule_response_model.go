// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTlsInspectRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateTlsInspectRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateTlsInspectRuleResponse
	GetStatusCode() *int32
	SetBody(v *CreateTlsInspectRuleResponseBody) *CreateTlsInspectRuleResponse
	GetBody() *CreateTlsInspectRuleResponseBody
}

type CreateTlsInspectRuleResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateTlsInspectRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateTlsInspectRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateTlsInspectRuleResponse) GoString() string {
	return s.String()
}

func (s *CreateTlsInspectRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateTlsInspectRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateTlsInspectRuleResponse) GetBody() *CreateTlsInspectRuleResponseBody {
	return s.Body
}

func (s *CreateTlsInspectRuleResponse) SetHeaders(v map[string]*string) *CreateTlsInspectRuleResponse {
	s.Headers = v
	return s
}

func (s *CreateTlsInspectRuleResponse) SetStatusCode(v int32) *CreateTlsInspectRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateTlsInspectRuleResponse) SetBody(v *CreateTlsInspectRuleResponseBody) *CreateTlsInspectRuleResponse {
	s.Body = v
	return s
}

func (s *CreateTlsInspectRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
