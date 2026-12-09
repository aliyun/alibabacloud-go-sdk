// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRLSamplesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListRLSamplesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListRLSamplesResponse
	GetStatusCode() *int32
	SetBody(v *ListRLSamplesResponseBody) *ListRLSamplesResponse
	GetBody() *ListRLSamplesResponseBody
}

type ListRLSamplesResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListRLSamplesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListRLSamplesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListRLSamplesResponse) GoString() string {
	return s.String()
}

func (s *ListRLSamplesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListRLSamplesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListRLSamplesResponse) GetBody() *ListRLSamplesResponseBody {
	return s.Body
}

func (s *ListRLSamplesResponse) SetHeaders(v map[string]*string) *ListRLSamplesResponse {
	s.Headers = v
	return s
}

func (s *ListRLSamplesResponse) SetStatusCode(v int32) *ListRLSamplesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListRLSamplesResponse) SetBody(v *ListRLSamplesResponseBody) *ListRLSamplesResponse {
	s.Body = v
	return s
}

func (s *ListRLSamplesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
