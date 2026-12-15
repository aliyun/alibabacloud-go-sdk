// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadProtectedOriginalPartResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DownloadProtectedOriginalPartResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DownloadProtectedOriginalPartResponse
	GetStatusCode() *int32
	SetBody(v *DownloadProtectedOriginalPartResponseBody) *DownloadProtectedOriginalPartResponse
	GetBody() *DownloadProtectedOriginalPartResponseBody
}

type DownloadProtectedOriginalPartResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DownloadProtectedOriginalPartResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DownloadProtectedOriginalPartResponse) String() string {
	return dara.Prettify(s)
}

func (s DownloadProtectedOriginalPartResponse) GoString() string {
	return s.String()
}

func (s *DownloadProtectedOriginalPartResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DownloadProtectedOriginalPartResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DownloadProtectedOriginalPartResponse) GetBody() *DownloadProtectedOriginalPartResponseBody {
	return s.Body
}

func (s *DownloadProtectedOriginalPartResponse) SetHeaders(v map[string]*string) *DownloadProtectedOriginalPartResponse {
	s.Headers = v
	return s
}

func (s *DownloadProtectedOriginalPartResponse) SetStatusCode(v int32) *DownloadProtectedOriginalPartResponse {
	s.StatusCode = &v
	return s
}

func (s *DownloadProtectedOriginalPartResponse) SetBody(v *DownloadProtectedOriginalPartResponseBody) *DownloadProtectedOriginalPartResponse {
	s.Body = v
	return s
}

func (s *DownloadProtectedOriginalPartResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
