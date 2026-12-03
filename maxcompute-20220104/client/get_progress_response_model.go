// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetProgressResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetProgressResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetProgressResponse
	GetStatusCode() *int32
	SetBody(v *GetProgressResponseBody) *GetProgressResponse
	GetBody() *GetProgressResponseBody
}

type GetProgressResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetProgressResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetProgressResponse) String() string {
	return dara.Prettify(s)
}

func (s GetProgressResponse) GoString() string {
	return s.String()
}

func (s *GetProgressResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetProgressResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetProgressResponse) GetBody() *GetProgressResponseBody {
	return s.Body
}

func (s *GetProgressResponse) SetHeaders(v map[string]*string) *GetProgressResponse {
	s.Headers = v
	return s
}

func (s *GetProgressResponse) SetStatusCode(v int32) *GetProgressResponse {
	s.StatusCode = &v
	return s
}

func (s *GetProgressResponse) SetBody(v *GetProgressResponseBody) *GetProgressResponse {
	s.Body = v
	return s
}

func (s *GetProgressResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
