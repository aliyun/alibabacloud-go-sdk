// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUploadBlindWatermarkLinkResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetUploadBlindWatermarkLinkResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetUploadBlindWatermarkLinkResponse
	GetStatusCode() *int32
	SetBody(v *GetUploadBlindWatermarkLinkResponseBody) *GetUploadBlindWatermarkLinkResponse
	GetBody() *GetUploadBlindWatermarkLinkResponseBody
}

type GetUploadBlindWatermarkLinkResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetUploadBlindWatermarkLinkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetUploadBlindWatermarkLinkResponse) String() string {
	return dara.Prettify(s)
}

func (s GetUploadBlindWatermarkLinkResponse) GoString() string {
	return s.String()
}

func (s *GetUploadBlindWatermarkLinkResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetUploadBlindWatermarkLinkResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetUploadBlindWatermarkLinkResponse) GetBody() *GetUploadBlindWatermarkLinkResponseBody {
	return s.Body
}

func (s *GetUploadBlindWatermarkLinkResponse) SetHeaders(v map[string]*string) *GetUploadBlindWatermarkLinkResponse {
	s.Headers = v
	return s
}

func (s *GetUploadBlindWatermarkLinkResponse) SetStatusCode(v int32) *GetUploadBlindWatermarkLinkResponse {
	s.StatusCode = &v
	return s
}

func (s *GetUploadBlindWatermarkLinkResponse) SetBody(v *GetUploadBlindWatermarkLinkResponseBody) *GetUploadBlindWatermarkLinkResponse {
	s.Body = v
	return s
}

func (s *GetUploadBlindWatermarkLinkResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
