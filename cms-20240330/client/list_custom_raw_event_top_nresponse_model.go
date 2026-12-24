// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomRawEventTopNResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCustomRawEventTopNResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCustomRawEventTopNResponse
	GetStatusCode() *int32
	SetBody(v *ListCustomRawEventTopNResponseBody) *ListCustomRawEventTopNResponse
	GetBody() *ListCustomRawEventTopNResponseBody
}

type ListCustomRawEventTopNResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCustomRawEventTopNResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCustomRawEventTopNResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCustomRawEventTopNResponse) GoString() string {
	return s.String()
}

func (s *ListCustomRawEventTopNResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCustomRawEventTopNResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCustomRawEventTopNResponse) GetBody() *ListCustomRawEventTopNResponseBody {
	return s.Body
}

func (s *ListCustomRawEventTopNResponse) SetHeaders(v map[string]*string) *ListCustomRawEventTopNResponse {
	s.Headers = v
	return s
}

func (s *ListCustomRawEventTopNResponse) SetStatusCode(v int32) *ListCustomRawEventTopNResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCustomRawEventTopNResponse) SetBody(v *ListCustomRawEventTopNResponseBody) *ListCustomRawEventTopNResponse {
	s.Body = v
	return s
}

func (s *ListCustomRawEventTopNResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
