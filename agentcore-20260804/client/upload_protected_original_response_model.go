// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UploadProtectedOriginalResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UploadProtectedOriginalResponse
	GetStatusCode() *int32
	SetBody(v *UploadProtectedOriginalResponseBody) *UploadProtectedOriginalResponse
	GetBody() *UploadProtectedOriginalResponseBody
}

type UploadProtectedOriginalResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UploadProtectedOriginalResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UploadProtectedOriginalResponse) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponse) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UploadProtectedOriginalResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UploadProtectedOriginalResponse) GetBody() *UploadProtectedOriginalResponseBody {
	return s.Body
}

func (s *UploadProtectedOriginalResponse) SetHeaders(v map[string]*string) *UploadProtectedOriginalResponse {
	s.Headers = v
	return s
}

func (s *UploadProtectedOriginalResponse) SetStatusCode(v int32) *UploadProtectedOriginalResponse {
	s.StatusCode = &v
	return s
}

func (s *UploadProtectedOriginalResponse) SetBody(v *UploadProtectedOriginalResponseBody) *UploadProtectedOriginalResponse {
	s.Body = v
	return s
}

func (s *UploadProtectedOriginalResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
