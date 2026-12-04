// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPreviewTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PreviewTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PreviewTableResponse
	GetStatusCode() *int32
	SetBody(v *PreviewTableResponseBody) *PreviewTableResponse
	GetBody() *PreviewTableResponseBody
}

type PreviewTableResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PreviewTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PreviewTableResponse) String() string {
	return dara.Prettify(s)
}

func (s PreviewTableResponse) GoString() string {
	return s.String()
}

func (s *PreviewTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PreviewTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PreviewTableResponse) GetBody() *PreviewTableResponseBody {
	return s.Body
}

func (s *PreviewTableResponse) SetHeaders(v map[string]*string) *PreviewTableResponse {
	s.Headers = v
	return s
}

func (s *PreviewTableResponse) SetStatusCode(v int32) *PreviewTableResponse {
	s.StatusCode = &v
	return s
}

func (s *PreviewTableResponse) SetBody(v *PreviewTableResponseBody) *PreviewTableResponse {
	s.Body = v
	return s
}

func (s *PreviewTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
