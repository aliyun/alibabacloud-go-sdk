// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchAddRgToSdnResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchAddRgToSdnResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchAddRgToSdnResponse
	GetStatusCode() *int32
	SetBody(v *BatchAddRgToSdnResponseBody) *BatchAddRgToSdnResponse
	GetBody() *BatchAddRgToSdnResponseBody
}

type BatchAddRgToSdnResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchAddRgToSdnResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchAddRgToSdnResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchAddRgToSdnResponse) GoString() string {
	return s.String()
}

func (s *BatchAddRgToSdnResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchAddRgToSdnResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchAddRgToSdnResponse) GetBody() *BatchAddRgToSdnResponseBody {
	return s.Body
}

func (s *BatchAddRgToSdnResponse) SetHeaders(v map[string]*string) *BatchAddRgToSdnResponse {
	s.Headers = v
	return s
}

func (s *BatchAddRgToSdnResponse) SetStatusCode(v int32) *BatchAddRgToSdnResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchAddRgToSdnResponse) SetBody(v *BatchAddRgToSdnResponseBody) *BatchAddRgToSdnResponse {
	s.Body = v
	return s
}

func (s *BatchAddRgToSdnResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
