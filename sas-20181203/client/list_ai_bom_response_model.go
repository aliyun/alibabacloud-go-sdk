// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiBomResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAiBomResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAiBomResponse
	GetStatusCode() *int32
	SetBody(v *ListAiBomResponseBody) *ListAiBomResponse
	GetBody() *ListAiBomResponseBody
}

type ListAiBomResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAiBomResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAiBomResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAiBomResponse) GoString() string {
	return s.String()
}

func (s *ListAiBomResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAiBomResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAiBomResponse) GetBody() *ListAiBomResponseBody {
	return s.Body
}

func (s *ListAiBomResponse) SetHeaders(v map[string]*string) *ListAiBomResponse {
	s.Headers = v
	return s
}

func (s *ListAiBomResponse) SetStatusCode(v int32) *ListAiBomResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAiBomResponse) SetBody(v *ListAiBomResponseBody) *ListAiBomResponse {
	s.Body = v
	return s
}

func (s *ListAiBomResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
