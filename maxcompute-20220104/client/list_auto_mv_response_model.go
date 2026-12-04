// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoMvResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoMvResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoMvResponseBody) *ListAutoMvResponse
	GetBody() *ListAutoMvResponseBody
}

type ListAutoMvResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoMvResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoMvResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvResponse) GoString() string {
	return s.String()
}

func (s *ListAutoMvResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoMvResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoMvResponse) GetBody() *ListAutoMvResponseBody {
	return s.Body
}

func (s *ListAutoMvResponse) SetHeaders(v map[string]*string) *ListAutoMvResponse {
	s.Headers = v
	return s
}

func (s *ListAutoMvResponse) SetStatusCode(v int32) *ListAutoMvResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoMvResponse) SetBody(v *ListAutoMvResponseBody) *ListAutoMvResponse {
	s.Body = v
	return s
}

func (s *ListAutoMvResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
