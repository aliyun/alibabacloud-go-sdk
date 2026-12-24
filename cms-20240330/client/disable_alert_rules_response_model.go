// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableAlertRulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableAlertRulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableAlertRulesResponse
	GetStatusCode() *int32
	SetBody(v *DisableAlertRulesResponseBody) *DisableAlertRulesResponse
	GetBody() *DisableAlertRulesResponseBody
}

type DisableAlertRulesResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableAlertRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableAlertRulesResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableAlertRulesResponse) GoString() string {
	return s.String()
}

func (s *DisableAlertRulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableAlertRulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableAlertRulesResponse) GetBody() *DisableAlertRulesResponseBody {
	return s.Body
}

func (s *DisableAlertRulesResponse) SetHeaders(v map[string]*string) *DisableAlertRulesResponse {
	s.Headers = v
	return s
}

func (s *DisableAlertRulesResponse) SetStatusCode(v int32) *DisableAlertRulesResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableAlertRulesResponse) SetBody(v *DisableAlertRulesResponseBody) *DisableAlertRulesResponse {
	s.Body = v
	return s
}

func (s *DisableAlertRulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
