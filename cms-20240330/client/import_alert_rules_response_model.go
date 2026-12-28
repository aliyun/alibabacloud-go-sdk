// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImportAlertRulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ImportAlertRulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ImportAlertRulesResponse
	GetStatusCode() *int32
	SetBody(v *ImportAlertRulesResponseBody) *ImportAlertRulesResponse
	GetBody() *ImportAlertRulesResponseBody
}

type ImportAlertRulesResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ImportAlertRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ImportAlertRulesResponse) String() string {
	return dara.Prettify(s)
}

func (s ImportAlertRulesResponse) GoString() string {
	return s.String()
}

func (s *ImportAlertRulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ImportAlertRulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ImportAlertRulesResponse) GetBody() *ImportAlertRulesResponseBody {
	return s.Body
}

func (s *ImportAlertRulesResponse) SetHeaders(v map[string]*string) *ImportAlertRulesResponse {
	s.Headers = v
	return s
}

func (s *ImportAlertRulesResponse) SetStatusCode(v int32) *ImportAlertRulesResponse {
	s.StatusCode = &v
	return s
}

func (s *ImportAlertRulesResponse) SetBody(v *ImportAlertRulesResponseBody) *ImportAlertRulesResponse {
	s.Body = v
	return s
}

func (s *ImportAlertRulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
