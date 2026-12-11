// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadInstanceCertificatesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListUploadInstanceCertificatesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListUploadInstanceCertificatesResponse
	GetStatusCode() *int32
	SetBody(v *ListUploadInstanceCertificatesResponseBody) *ListUploadInstanceCertificatesResponse
	GetBody() *ListUploadInstanceCertificatesResponseBody
}

type ListUploadInstanceCertificatesResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListUploadInstanceCertificatesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListUploadInstanceCertificatesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListUploadInstanceCertificatesResponse) GoString() string {
	return s.String()
}

func (s *ListUploadInstanceCertificatesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListUploadInstanceCertificatesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListUploadInstanceCertificatesResponse) GetBody() *ListUploadInstanceCertificatesResponseBody {
	return s.Body
}

func (s *ListUploadInstanceCertificatesResponse) SetHeaders(v map[string]*string) *ListUploadInstanceCertificatesResponse {
	s.Headers = v
	return s
}

func (s *ListUploadInstanceCertificatesResponse) SetStatusCode(v int32) *ListUploadInstanceCertificatesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponse) SetBody(v *ListUploadInstanceCertificatesResponseBody) *ListUploadInstanceCertificatesResponse {
	s.Body = v
	return s
}

func (s *ListUploadInstanceCertificatesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
