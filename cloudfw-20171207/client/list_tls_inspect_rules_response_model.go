// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTlsInspectRulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTlsInspectRulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTlsInspectRulesResponse
	GetStatusCode() *int32
	SetBody(v *ListTlsInspectRulesResponseBody) *ListTlsInspectRulesResponse
	GetBody() *ListTlsInspectRulesResponseBody
}

type ListTlsInspectRulesResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTlsInspectRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTlsInspectRulesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTlsInspectRulesResponse) GoString() string {
	return s.String()
}

func (s *ListTlsInspectRulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTlsInspectRulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTlsInspectRulesResponse) GetBody() *ListTlsInspectRulesResponseBody {
	return s.Body
}

func (s *ListTlsInspectRulesResponse) SetHeaders(v map[string]*string) *ListTlsInspectRulesResponse {
	s.Headers = v
	return s
}

func (s *ListTlsInspectRulesResponse) SetStatusCode(v int32) *ListTlsInspectRulesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTlsInspectRulesResponse) SetBody(v *ListTlsInspectRulesResponseBody) *ListTlsInspectRulesResponse {
	s.Body = v
	return s
}

func (s *ListTlsInspectRulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
