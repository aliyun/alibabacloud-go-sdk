// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateUploadResponse
	GetStatusCode() *int32
	SetBody(v *CreateUploadResponseBody) *CreateUploadResponse
	GetBody() *CreateUploadResponseBody
}

type CreateUploadResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateUploadResponse) GoString() string {
	return s.String()
}

func (s *CreateUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateUploadResponse) GetBody() *CreateUploadResponseBody {
	return s.Body
}

func (s *CreateUploadResponse) SetHeaders(v map[string]*string) *CreateUploadResponse {
	s.Headers = v
	return s
}

func (s *CreateUploadResponse) SetStatusCode(v int32) *CreateUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateUploadResponse) SetBody(v *CreateUploadResponseBody) *CreateUploadResponse {
	s.Body = v
	return s
}

func (s *CreateUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
