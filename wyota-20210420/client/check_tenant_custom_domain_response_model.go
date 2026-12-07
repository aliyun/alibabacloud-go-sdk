// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckTenantCustomDomainResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckTenantCustomDomainResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckTenantCustomDomainResponse
	GetStatusCode() *int32
	SetBody(v *CheckTenantCustomDomainResponseBody) *CheckTenantCustomDomainResponse
	GetBody() *CheckTenantCustomDomainResponseBody
}

type CheckTenantCustomDomainResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckTenantCustomDomainResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckTenantCustomDomainResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckTenantCustomDomainResponse) GoString() string {
	return s.String()
}

func (s *CheckTenantCustomDomainResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckTenantCustomDomainResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckTenantCustomDomainResponse) GetBody() *CheckTenantCustomDomainResponseBody {
	return s.Body
}

func (s *CheckTenantCustomDomainResponse) SetHeaders(v map[string]*string) *CheckTenantCustomDomainResponse {
	s.Headers = v
	return s
}

func (s *CheckTenantCustomDomainResponse) SetStatusCode(v int32) *CheckTenantCustomDomainResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckTenantCustomDomainResponse) SetBody(v *CheckTenantCustomDomainResponseBody) *CheckTenantCustomDomainResponse {
	s.Body = v
	return s
}

func (s *CheckTenantCustomDomainResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
