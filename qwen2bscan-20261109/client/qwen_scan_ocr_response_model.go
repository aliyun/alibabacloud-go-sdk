// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQwenScanOcrResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QwenScanOcrResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QwenScanOcrResponse
	GetStatusCode() *int32
	SetBody(v *QwenScanOcrResponseBody) *QwenScanOcrResponse
	GetBody() *QwenScanOcrResponseBody
}

type QwenScanOcrResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QwenScanOcrResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QwenScanOcrResponse) String() string {
	return dara.Prettify(s)
}

func (s QwenScanOcrResponse) GoString() string {
	return s.String()
}

func (s *QwenScanOcrResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QwenScanOcrResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QwenScanOcrResponse) GetBody() *QwenScanOcrResponseBody {
	return s.Body
}

func (s *QwenScanOcrResponse) SetHeaders(v map[string]*string) *QwenScanOcrResponse {
	s.Headers = v
	return s
}

func (s *QwenScanOcrResponse) SetStatusCode(v int32) *QwenScanOcrResponse {
	s.StatusCode = &v
	return s
}

func (s *QwenScanOcrResponse) SetBody(v *QwenScanOcrResponseBody) *QwenScanOcrResponse {
	s.Body = v
	return s
}

func (s *QwenScanOcrResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
