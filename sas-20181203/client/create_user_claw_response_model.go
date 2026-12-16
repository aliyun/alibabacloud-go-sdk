// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserClawResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateUserClawResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateUserClawResponse
	GetStatusCode() *int32
	SetBody(v *CreateUserClawResponseBody) *CreateUserClawResponse
	GetBody() *CreateUserClawResponseBody
}

type CreateUserClawResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateUserClawResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateUserClawResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateUserClawResponse) GoString() string {
	return s.String()
}

func (s *CreateUserClawResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateUserClawResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateUserClawResponse) GetBody() *CreateUserClawResponseBody {
	return s.Body
}

func (s *CreateUserClawResponse) SetHeaders(v map[string]*string) *CreateUserClawResponse {
	s.Headers = v
	return s
}

func (s *CreateUserClawResponse) SetStatusCode(v int32) *CreateUserClawResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateUserClawResponse) SetBody(v *CreateUserClawResponseBody) *CreateUserClawResponse {
	s.Body = v
	return s
}

func (s *CreateUserClawResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
