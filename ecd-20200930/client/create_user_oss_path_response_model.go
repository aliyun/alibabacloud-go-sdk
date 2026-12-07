// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserOssPathResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateUserOssPathResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateUserOssPathResponse
	GetStatusCode() *int32
	SetBody(v *CreateUserOssPathResponseBody) *CreateUserOssPathResponse
	GetBody() *CreateUserOssPathResponseBody
}

type CreateUserOssPathResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateUserOssPathResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateUserOssPathResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateUserOssPathResponse) GoString() string {
	return s.String()
}

func (s *CreateUserOssPathResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateUserOssPathResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateUserOssPathResponse) GetBody() *CreateUserOssPathResponseBody {
	return s.Body
}

func (s *CreateUserOssPathResponse) SetHeaders(v map[string]*string) *CreateUserOssPathResponse {
	s.Headers = v
	return s
}

func (s *CreateUserOssPathResponse) SetStatusCode(v int32) *CreateUserOssPathResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateUserOssPathResponse) SetBody(v *CreateUserOssPathResponseBody) *CreateUserOssPathResponse {
	s.Body = v
	return s
}

func (s *CreateUserOssPathResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
