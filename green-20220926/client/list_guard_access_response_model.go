// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGuardAccessResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListGuardAccessResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListGuardAccessResponse
	GetStatusCode() *int32
	SetBody(v *ListGuardAccessResponseBody) *ListGuardAccessResponse
	GetBody() *ListGuardAccessResponseBody
}

type ListGuardAccessResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListGuardAccessResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListGuardAccessResponse) String() string {
	return dara.Prettify(s)
}

func (s ListGuardAccessResponse) GoString() string {
	return s.String()
}

func (s *ListGuardAccessResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListGuardAccessResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListGuardAccessResponse) GetBody() *ListGuardAccessResponseBody {
	return s.Body
}

func (s *ListGuardAccessResponse) SetHeaders(v map[string]*string) *ListGuardAccessResponse {
	s.Headers = v
	return s
}

func (s *ListGuardAccessResponse) SetStatusCode(v int32) *ListGuardAccessResponse {
	s.StatusCode = &v
	return s
}

func (s *ListGuardAccessResponse) SetBody(v *ListGuardAccessResponseBody) *ListGuardAccessResponse {
	s.Body = v
	return s
}

func (s *ListGuardAccessResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
