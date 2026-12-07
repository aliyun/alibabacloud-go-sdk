// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteAssetUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CompleteAssetUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CompleteAssetUploadResponse
	GetStatusCode() *int32
	SetBody(v *CompleteAssetUploadResponseBody) *CompleteAssetUploadResponse
	GetBody() *CompleteAssetUploadResponseBody
}

type CompleteAssetUploadResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CompleteAssetUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CompleteAssetUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadResponse) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CompleteAssetUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CompleteAssetUploadResponse) GetBody() *CompleteAssetUploadResponseBody {
	return s.Body
}

func (s *CompleteAssetUploadResponse) SetHeaders(v map[string]*string) *CompleteAssetUploadResponse {
	s.Headers = v
	return s
}

func (s *CompleteAssetUploadResponse) SetStatusCode(v int32) *CompleteAssetUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *CompleteAssetUploadResponse) SetBody(v *CompleteAssetUploadResponseBody) *CompleteAssetUploadResponse {
	s.Body = v
	return s
}

func (s *CompleteAssetUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
