// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTestObjectsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTestObjectsResponse
	GetStatusCode() *int32
	SetBody(v *ListTestObjectsResponseBody) *ListTestObjectsResponse
	GetBody() *ListTestObjectsResponseBody
}

type ListTestObjectsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTestObjectsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTestObjectsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectsResponse) GoString() string {
	return s.String()
}

func (s *ListTestObjectsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTestObjectsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTestObjectsResponse) GetBody() *ListTestObjectsResponseBody {
	return s.Body
}

func (s *ListTestObjectsResponse) SetHeaders(v map[string]*string) *ListTestObjectsResponse {
	s.Headers = v
	return s
}

func (s *ListTestObjectsResponse) SetStatusCode(v int32) *ListTestObjectsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTestObjectsResponse) SetBody(v *ListTestObjectsResponseBody) *ListTestObjectsResponse {
	s.Body = v
	return s
}

func (s *ListTestObjectsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
