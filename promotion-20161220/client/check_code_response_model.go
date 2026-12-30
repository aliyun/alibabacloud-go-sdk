// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckCodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckCodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckCodeResponse
	GetStatusCode() *int32
	SetBody(v *CheckCodeResponseBody) *CheckCodeResponse
	GetBody() *CheckCodeResponseBody
}

type CheckCodeResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckCodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckCodeResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckCodeResponse) GoString() string {
	return s.String()
}

func (s *CheckCodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckCodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckCodeResponse) GetBody() *CheckCodeResponseBody {
	return s.Body
}

func (s *CheckCodeResponse) SetHeaders(v map[string]*string) *CheckCodeResponse {
	s.Headers = v
	return s
}

func (s *CheckCodeResponse) SetStatusCode(v int32) *CheckCodeResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckCodeResponse) SetBody(v *CheckCodeResponseBody) *CheckCodeResponse {
	s.Body = v
	return s
}

func (s *CheckCodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
