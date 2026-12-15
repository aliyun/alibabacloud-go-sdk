// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteProtectedOriginalUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CompleteProtectedOriginalUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CompleteProtectedOriginalUploadResponse
	GetStatusCode() *int32
	SetBody(v *CompleteProtectedOriginalUploadResponseBody) *CompleteProtectedOriginalUploadResponse
	GetBody() *CompleteProtectedOriginalUploadResponseBody
}

type CompleteProtectedOriginalUploadResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CompleteProtectedOriginalUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CompleteProtectedOriginalUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadResponse) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CompleteProtectedOriginalUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CompleteProtectedOriginalUploadResponse) GetBody() *CompleteProtectedOriginalUploadResponseBody {
	return s.Body
}

func (s *CompleteProtectedOriginalUploadResponse) SetHeaders(v map[string]*string) *CompleteProtectedOriginalUploadResponse {
	s.Headers = v
	return s
}

func (s *CompleteProtectedOriginalUploadResponse) SetStatusCode(v int32) *CompleteProtectedOriginalUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *CompleteProtectedOriginalUploadResponse) SetBody(v *CompleteProtectedOriginalUploadResponseBody) *CompleteProtectedOriginalUploadResponse {
	s.Body = v
	return s
}

func (s *CompleteProtectedOriginalUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
