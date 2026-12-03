// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CompleteUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CompleteUploadResponse
	GetStatusCode() *int32
	SetBody(v *CompleteUploadResponseBody) *CompleteUploadResponse
	GetBody() *CompleteUploadResponseBody
}

type CompleteUploadResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CompleteUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CompleteUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s CompleteUploadResponse) GoString() string {
	return s.String()
}

func (s *CompleteUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CompleteUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CompleteUploadResponse) GetBody() *CompleteUploadResponseBody {
	return s.Body
}

func (s *CompleteUploadResponse) SetHeaders(v map[string]*string) *CompleteUploadResponse {
	s.Headers = v
	return s
}

func (s *CompleteUploadResponse) SetStatusCode(v int32) *CompleteUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *CompleteUploadResponse) SetBody(v *CompleteUploadResponseBody) *CompleteUploadResponse {
	s.Body = v
	return s
}

func (s *CompleteUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
