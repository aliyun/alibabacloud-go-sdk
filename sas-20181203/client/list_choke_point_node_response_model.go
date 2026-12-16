// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChokePointNodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListChokePointNodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListChokePointNodeResponse
	GetStatusCode() *int32
	SetBody(v *ListChokePointNodeResponseBody) *ListChokePointNodeResponse
	GetBody() *ListChokePointNodeResponseBody
}

type ListChokePointNodeResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListChokePointNodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListChokePointNodeResponse) String() string {
	return dara.Prettify(s)
}

func (s ListChokePointNodeResponse) GoString() string {
	return s.String()
}

func (s *ListChokePointNodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListChokePointNodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListChokePointNodeResponse) GetBody() *ListChokePointNodeResponseBody {
	return s.Body
}

func (s *ListChokePointNodeResponse) SetHeaders(v map[string]*string) *ListChokePointNodeResponse {
	s.Headers = v
	return s
}

func (s *ListChokePointNodeResponse) SetStatusCode(v int32) *ListChokePointNodeResponse {
	s.StatusCode = &v
	return s
}

func (s *ListChokePointNodeResponse) SetBody(v *ListChokePointNodeResponseBody) *ListChokePointNodeResponse {
	s.Body = v
	return s
}

func (s *ListChokePointNodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
