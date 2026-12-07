// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckCustomDomainCnameBindResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckCustomDomainCnameBindResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckCustomDomainCnameBindResponse
	GetStatusCode() *int32
	SetBody(v *CheckCustomDomainCnameBindResponseBody) *CheckCustomDomainCnameBindResponse
	GetBody() *CheckCustomDomainCnameBindResponseBody
}

type CheckCustomDomainCnameBindResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckCustomDomainCnameBindResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckCustomDomainCnameBindResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckCustomDomainCnameBindResponse) GoString() string {
	return s.String()
}

func (s *CheckCustomDomainCnameBindResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckCustomDomainCnameBindResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckCustomDomainCnameBindResponse) GetBody() *CheckCustomDomainCnameBindResponseBody {
	return s.Body
}

func (s *CheckCustomDomainCnameBindResponse) SetHeaders(v map[string]*string) *CheckCustomDomainCnameBindResponse {
	s.Headers = v
	return s
}

func (s *CheckCustomDomainCnameBindResponse) SetStatusCode(v int32) *CheckCustomDomainCnameBindResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckCustomDomainCnameBindResponse) SetBody(v *CheckCustomDomainCnameBindResponseBody) *CheckCustomDomainCnameBindResponse {
	s.Body = v
	return s
}

func (s *CheckCustomDomainCnameBindResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
