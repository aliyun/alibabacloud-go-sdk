// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileStorageCredentialWithEnvResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFileStorageCredentialWithEnvResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFileStorageCredentialWithEnvResponse
	GetStatusCode() *int32
	SetBody(v *GetFileStorageCredentialWithEnvResponseBody) *GetFileStorageCredentialWithEnvResponse
	GetBody() *GetFileStorageCredentialWithEnvResponseBody
}

type GetFileStorageCredentialWithEnvResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFileStorageCredentialWithEnvResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFileStorageCredentialWithEnvResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFileStorageCredentialWithEnvResponse) GoString() string {
	return s.String()
}

func (s *GetFileStorageCredentialWithEnvResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFileStorageCredentialWithEnvResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFileStorageCredentialWithEnvResponse) GetBody() *GetFileStorageCredentialWithEnvResponseBody {
	return s.Body
}

func (s *GetFileStorageCredentialWithEnvResponse) SetHeaders(v map[string]*string) *GetFileStorageCredentialWithEnvResponse {
	s.Headers = v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponse) SetStatusCode(v int32) *GetFileStorageCredentialWithEnvResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponse) SetBody(v *GetFileStorageCredentialWithEnvResponseBody) *GetFileStorageCredentialWithEnvResponse {
	s.Body = v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
