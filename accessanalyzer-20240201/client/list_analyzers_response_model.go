// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAnalyzersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAnalyzersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAnalyzersResponse
	GetStatusCode() *int32
	SetBody(v *ListAnalyzersResponseBody) *ListAnalyzersResponse
	GetBody() *ListAnalyzersResponseBody
}

type ListAnalyzersResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAnalyzersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAnalyzersResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzersResponse) GoString() string {
	return s.String()
}

func (s *ListAnalyzersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAnalyzersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAnalyzersResponse) GetBody() *ListAnalyzersResponseBody {
	return s.Body
}

func (s *ListAnalyzersResponse) SetHeaders(v map[string]*string) *ListAnalyzersResponse {
	s.Headers = v
	return s
}

func (s *ListAnalyzersResponse) SetStatusCode(v int32) *ListAnalyzersResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAnalyzersResponse) SetBody(v *ListAnalyzersResponseBody) *ListAnalyzersResponse {
	s.Body = v
	return s
}

func (s *ListAnalyzersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
