// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCheckConfigsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCheckConfigsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCheckConfigsResponse
	GetStatusCode() *int32
	SetBody(v *ListCheckConfigsResponseBody) *ListCheckConfigsResponse
	GetBody() *ListCheckConfigsResponseBody
}

type ListCheckConfigsResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCheckConfigsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCheckConfigsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCheckConfigsResponse) GoString() string {
	return s.String()
}

func (s *ListCheckConfigsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCheckConfigsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCheckConfigsResponse) GetBody() *ListCheckConfigsResponseBody {
	return s.Body
}

func (s *ListCheckConfigsResponse) SetHeaders(v map[string]*string) *ListCheckConfigsResponse {
	s.Headers = v
	return s
}

func (s *ListCheckConfigsResponse) SetStatusCode(v int32) *ListCheckConfigsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCheckConfigsResponse) SetBody(v *ListCheckConfigsResponseBody) *ListCheckConfigsResponse {
	s.Body = v
	return s
}

func (s *ListCheckConfigsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
