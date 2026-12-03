// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAuthorizeSaseResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AuthorizeSaseResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AuthorizeSaseResponse
	GetStatusCode() *int32
	SetBody(v *AuthorizeSaseResponseBody) *AuthorizeSaseResponse
	GetBody() *AuthorizeSaseResponseBody
}

type AuthorizeSaseResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AuthorizeSaseResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AuthorizeSaseResponse) String() string {
	return dara.Prettify(s)
}

func (s AuthorizeSaseResponse) GoString() string {
	return s.String()
}

func (s *AuthorizeSaseResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AuthorizeSaseResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AuthorizeSaseResponse) GetBody() *AuthorizeSaseResponseBody {
	return s.Body
}

func (s *AuthorizeSaseResponse) SetHeaders(v map[string]*string) *AuthorizeSaseResponse {
	s.Headers = v
	return s
}

func (s *AuthorizeSaseResponse) SetStatusCode(v int32) *AuthorizeSaseResponse {
	s.StatusCode = &v
	return s
}

func (s *AuthorizeSaseResponse) SetBody(v *AuthorizeSaseResponseBody) *AuthorizeSaseResponse {
	s.Body = v
	return s
}

func (s *AuthorizeSaseResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
