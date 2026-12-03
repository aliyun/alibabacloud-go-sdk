// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindCustomDomainResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UnbindCustomDomainResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UnbindCustomDomainResponse
	GetStatusCode() *int32
	SetBody(v *UnbindCustomDomainResponseBody) *UnbindCustomDomainResponse
	GetBody() *UnbindCustomDomainResponseBody
}

type UnbindCustomDomainResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UnbindCustomDomainResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UnbindCustomDomainResponse) String() string {
	return dara.Prettify(s)
}

func (s UnbindCustomDomainResponse) GoString() string {
	return s.String()
}

func (s *UnbindCustomDomainResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UnbindCustomDomainResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UnbindCustomDomainResponse) GetBody() *UnbindCustomDomainResponseBody {
	return s.Body
}

func (s *UnbindCustomDomainResponse) SetHeaders(v map[string]*string) *UnbindCustomDomainResponse {
	s.Headers = v
	return s
}

func (s *UnbindCustomDomainResponse) SetStatusCode(v int32) *UnbindCustomDomainResponse {
	s.StatusCode = &v
	return s
}

func (s *UnbindCustomDomainResponse) SetBody(v *UnbindCustomDomainResponseBody) *UnbindCustomDomainResponse {
	s.Body = v
	return s
}

func (s *UnbindCustomDomainResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
