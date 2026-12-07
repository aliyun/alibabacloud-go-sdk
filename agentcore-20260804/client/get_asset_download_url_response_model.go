// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetDownloadUrlResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAssetDownloadUrlResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAssetDownloadUrlResponse
	GetStatusCode() *int32
	SetBody(v *GetAssetDownloadUrlResponseBody) *GetAssetDownloadUrlResponse
	GetBody() *GetAssetDownloadUrlResponseBody
}

type GetAssetDownloadUrlResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAssetDownloadUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAssetDownloadUrlResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAssetDownloadUrlResponse) GoString() string {
	return s.String()
}

func (s *GetAssetDownloadUrlResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAssetDownloadUrlResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAssetDownloadUrlResponse) GetBody() *GetAssetDownloadUrlResponseBody {
	return s.Body
}

func (s *GetAssetDownloadUrlResponse) SetHeaders(v map[string]*string) *GetAssetDownloadUrlResponse {
	s.Headers = v
	return s
}

func (s *GetAssetDownloadUrlResponse) SetStatusCode(v int32) *GetAssetDownloadUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAssetDownloadUrlResponse) SetBody(v *GetAssetDownloadUrlResponseBody) *GetAssetDownloadUrlResponse {
	s.Body = v
	return s
}

func (s *GetAssetDownloadUrlResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
