// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserCloudAccessResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateUserCloudAccessResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateUserCloudAccessResponse
	GetStatusCode() *int32
	SetBody(v *CreateUserCloudAccessResponseBody) *CreateUserCloudAccessResponse
	GetBody() *CreateUserCloudAccessResponseBody
}

type CreateUserCloudAccessResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateUserCloudAccessResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateUserCloudAccessResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateUserCloudAccessResponse) GoString() string {
	return s.String()
}

func (s *CreateUserCloudAccessResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateUserCloudAccessResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateUserCloudAccessResponse) GetBody() *CreateUserCloudAccessResponseBody {
	return s.Body
}

func (s *CreateUserCloudAccessResponse) SetHeaders(v map[string]*string) *CreateUserCloudAccessResponse {
	s.Headers = v
	return s
}

func (s *CreateUserCloudAccessResponse) SetStatusCode(v int32) *CreateUserCloudAccessResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateUserCloudAccessResponse) SetBody(v *CreateUserCloudAccessResponseBody) *CreateUserCloudAccessResponse {
	s.Body = v
	return s
}

func (s *CreateUserCloudAccessResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
