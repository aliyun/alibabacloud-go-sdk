// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfirmUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ConfirmUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ConfirmUploadResponse
	GetStatusCode() *int32
	SetBody(v *ConfirmUploadResponseBody) *ConfirmUploadResponse
	GetBody() *ConfirmUploadResponseBody
}

type ConfirmUploadResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ConfirmUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ConfirmUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s ConfirmUploadResponse) GoString() string {
	return s.String()
}

func (s *ConfirmUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ConfirmUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ConfirmUploadResponse) GetBody() *ConfirmUploadResponseBody {
	return s.Body
}

func (s *ConfirmUploadResponse) SetHeaders(v map[string]*string) *ConfirmUploadResponse {
	s.Headers = v
	return s
}

func (s *ConfirmUploadResponse) SetStatusCode(v int32) *ConfirmUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *ConfirmUploadResponse) SetBody(v *ConfirmUploadResponseBody) *ConfirmUploadResponse {
	s.Body = v
	return s
}

func (s *ConfirmUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
