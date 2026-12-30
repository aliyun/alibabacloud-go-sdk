// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubtitleUploadCredentialResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSubtitleUploadCredentialResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSubtitleUploadCredentialResponse
	GetStatusCode() *int32
	SetBody(v *GetSubtitleUploadCredentialResponseBody) *GetSubtitleUploadCredentialResponse
	GetBody() *GetSubtitleUploadCredentialResponseBody
}

type GetSubtitleUploadCredentialResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSubtitleUploadCredentialResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSubtitleUploadCredentialResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSubtitleUploadCredentialResponse) GoString() string {
	return s.String()
}

func (s *GetSubtitleUploadCredentialResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSubtitleUploadCredentialResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSubtitleUploadCredentialResponse) GetBody() *GetSubtitleUploadCredentialResponseBody {
	return s.Body
}

func (s *GetSubtitleUploadCredentialResponse) SetHeaders(v map[string]*string) *GetSubtitleUploadCredentialResponse {
	s.Headers = v
	return s
}

func (s *GetSubtitleUploadCredentialResponse) SetStatusCode(v int32) *GetSubtitleUploadCredentialResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponse) SetBody(v *GetSubtitleUploadCredentialResponseBody) *GetSubtitleUploadCredentialResponse {
	s.Body = v
	return s
}

func (s *GetSubtitleUploadCredentialResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
