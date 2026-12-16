// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateUploadFileInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GenerateUploadFileInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GenerateUploadFileInfoResponse
	GetStatusCode() *int32
	SetBody(v *GenerateUploadFileInfoResponseBody) *GenerateUploadFileInfoResponse
	GetBody() *GenerateUploadFileInfoResponseBody
}

type GenerateUploadFileInfoResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GenerateUploadFileInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GenerateUploadFileInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GenerateUploadFileInfoResponse) GoString() string {
	return s.String()
}

func (s *GenerateUploadFileInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GenerateUploadFileInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GenerateUploadFileInfoResponse) GetBody() *GenerateUploadFileInfoResponseBody {
	return s.Body
}

func (s *GenerateUploadFileInfoResponse) SetHeaders(v map[string]*string) *GenerateUploadFileInfoResponse {
	s.Headers = v
	return s
}

func (s *GenerateUploadFileInfoResponse) SetStatusCode(v int32) *GenerateUploadFileInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GenerateUploadFileInfoResponse) SetBody(v *GenerateUploadFileInfoResponseBody) *GenerateUploadFileInfoResponse {
	s.Body = v
	return s
}

func (s *GenerateUploadFileInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
