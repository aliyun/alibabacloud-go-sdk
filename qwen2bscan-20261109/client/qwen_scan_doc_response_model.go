// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQwenScanDocResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QwenScanDocResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QwenScanDocResponse
	GetStatusCode() *int32
	SetBody(v *QwenScanDocResponseBody) *QwenScanDocResponse
	GetBody() *QwenScanDocResponseBody
}

type QwenScanDocResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QwenScanDocResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QwenScanDocResponse) String() string {
	return dara.Prettify(s)
}

func (s QwenScanDocResponse) GoString() string {
	return s.String()
}

func (s *QwenScanDocResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QwenScanDocResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QwenScanDocResponse) GetBody() *QwenScanDocResponseBody {
	return s.Body
}

func (s *QwenScanDocResponse) SetHeaders(v map[string]*string) *QwenScanDocResponse {
	s.Headers = v
	return s
}

func (s *QwenScanDocResponse) SetStatusCode(v int32) *QwenScanDocResponse {
	s.StatusCode = &v
	return s
}

func (s *QwenScanDocResponse) SetBody(v *QwenScanDocResponseBody) *QwenScanDocResponse {
	s.Body = v
	return s
}

func (s *QwenScanDocResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
