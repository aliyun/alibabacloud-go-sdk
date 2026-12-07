// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBeginAssetUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BeginAssetUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BeginAssetUploadResponse
	GetStatusCode() *int32
	SetBody(v *BeginAssetUploadResponseBody) *BeginAssetUploadResponse
	GetBody() *BeginAssetUploadResponseBody
}

type BeginAssetUploadResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BeginAssetUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BeginAssetUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadResponse) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BeginAssetUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BeginAssetUploadResponse) GetBody() *BeginAssetUploadResponseBody {
	return s.Body
}

func (s *BeginAssetUploadResponse) SetHeaders(v map[string]*string) *BeginAssetUploadResponse {
	s.Headers = v
	return s
}

func (s *BeginAssetUploadResponse) SetStatusCode(v int32) *BeginAssetUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *BeginAssetUploadResponse) SetBody(v *BeginAssetUploadResponseBody) *BeginAssetUploadResponse {
	s.Body = v
	return s
}

func (s *BeginAssetUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
