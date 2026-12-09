// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGymsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListGymsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListGymsResponse
	GetStatusCode() *int32
	SetBody(v *ListGymsResponseBody) *ListGymsResponse
	GetBody() *ListGymsResponseBody
}

type ListGymsResponse struct {
	Headers    map[string]*string    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListGymsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListGymsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListGymsResponse) GoString() string {
	return s.String()
}

func (s *ListGymsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListGymsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListGymsResponse) GetBody() *ListGymsResponseBody {
	return s.Body
}

func (s *ListGymsResponse) SetHeaders(v map[string]*string) *ListGymsResponse {
	s.Headers = v
	return s
}

func (s *ListGymsResponse) SetStatusCode(v int32) *ListGymsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListGymsResponse) SetBody(v *ListGymsResponseBody) *ListGymsResponse {
	s.Body = v
	return s
}

func (s *ListGymsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
