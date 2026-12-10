// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTransformersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTransformersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTransformersResponse
	GetStatusCode() *int32
	SetBody(v *ListTransformersResponseBody) *ListTransformersResponse
	GetBody() *ListTransformersResponseBody
}

type ListTransformersResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTransformersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTransformersResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTransformersResponse) GoString() string {
	return s.String()
}

func (s *ListTransformersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTransformersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTransformersResponse) GetBody() *ListTransformersResponseBody {
	return s.Body
}

func (s *ListTransformersResponse) SetHeaders(v map[string]*string) *ListTransformersResponse {
	s.Headers = v
	return s
}

func (s *ListTransformersResponse) SetStatusCode(v int32) *ListTransformersResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTransformersResponse) SetBody(v *ListTransformersResponseBody) *ListTransformersResponse {
	s.Body = v
	return s
}

func (s *ListTransformersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
