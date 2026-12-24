// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckDGEnabledResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckDGEnabledResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckDGEnabledResponse
	GetStatusCode() *int32
	SetBody(v *CheckDGEnabledResponseBody) *CheckDGEnabledResponse
	GetBody() *CheckDGEnabledResponseBody
}

type CheckDGEnabledResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckDGEnabledResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckDGEnabledResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckDGEnabledResponse) GoString() string {
	return s.String()
}

func (s *CheckDGEnabledResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckDGEnabledResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckDGEnabledResponse) GetBody() *CheckDGEnabledResponseBody {
	return s.Body
}

func (s *CheckDGEnabledResponse) SetHeaders(v map[string]*string) *CheckDGEnabledResponse {
	s.Headers = v
	return s
}

func (s *CheckDGEnabledResponse) SetStatusCode(v int32) *CheckDGEnabledResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckDGEnabledResponse) SetBody(v *CheckDGEnabledResponseBody) *CheckDGEnabledResponse {
	s.Body = v
	return s
}

func (s *CheckDGEnabledResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
