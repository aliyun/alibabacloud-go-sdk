// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalPartResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UploadProtectedOriginalPartResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UploadProtectedOriginalPartResponse
	GetStatusCode() *int32
	SetBody(v *UploadProtectedOriginalPartResponseBody) *UploadProtectedOriginalPartResponse
	GetBody() *UploadProtectedOriginalPartResponseBody
}

type UploadProtectedOriginalPartResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UploadProtectedOriginalPartResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UploadProtectedOriginalPartResponse) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalPartResponse) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalPartResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UploadProtectedOriginalPartResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UploadProtectedOriginalPartResponse) GetBody() *UploadProtectedOriginalPartResponseBody {
	return s.Body
}

func (s *UploadProtectedOriginalPartResponse) SetHeaders(v map[string]*string) *UploadProtectedOriginalPartResponse {
	s.Headers = v
	return s
}

func (s *UploadProtectedOriginalPartResponse) SetStatusCode(v int32) *UploadProtectedOriginalPartResponse {
	s.StatusCode = &v
	return s
}

func (s *UploadProtectedOriginalPartResponse) SetBody(v *UploadProtectedOriginalPartResponseBody) *UploadProtectedOriginalPartResponse {
	s.Body = v
	return s
}

func (s *UploadProtectedOriginalPartResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
