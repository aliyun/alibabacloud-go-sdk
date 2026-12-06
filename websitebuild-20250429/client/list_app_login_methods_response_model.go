// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAppLoginMethodsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAppLoginMethodsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAppLoginMethodsResponse
	GetStatusCode() *int32
	SetBody(v *ListAppLoginMethodsResponseBody) *ListAppLoginMethodsResponse
	GetBody() *ListAppLoginMethodsResponseBody
}

type ListAppLoginMethodsResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAppLoginMethodsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAppLoginMethodsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAppLoginMethodsResponse) GoString() string {
	return s.String()
}

func (s *ListAppLoginMethodsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAppLoginMethodsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAppLoginMethodsResponse) GetBody() *ListAppLoginMethodsResponseBody {
	return s.Body
}

func (s *ListAppLoginMethodsResponse) SetHeaders(v map[string]*string) *ListAppLoginMethodsResponse {
	s.Headers = v
	return s
}

func (s *ListAppLoginMethodsResponse) SetStatusCode(v int32) *ListAppLoginMethodsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAppLoginMethodsResponse) SetBody(v *ListAppLoginMethodsResponseBody) *ListAppLoginMethodsResponse {
	s.Body = v
	return s
}

func (s *ListAppLoginMethodsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
