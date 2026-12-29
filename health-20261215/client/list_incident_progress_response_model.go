// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentProgressResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListIncidentProgressResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListIncidentProgressResponse
	GetStatusCode() *int32
	SetBody(v *ListIncidentProgressResponseBody) *ListIncidentProgressResponse
	GetBody() *ListIncidentProgressResponseBody
}

type ListIncidentProgressResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListIncidentProgressResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListIncidentProgressResponse) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentProgressResponse) GoString() string {
	return s.String()
}

func (s *ListIncidentProgressResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListIncidentProgressResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListIncidentProgressResponse) GetBody() *ListIncidentProgressResponseBody {
	return s.Body
}

func (s *ListIncidentProgressResponse) SetHeaders(v map[string]*string) *ListIncidentProgressResponse {
	s.Headers = v
	return s
}

func (s *ListIncidentProgressResponse) SetStatusCode(v int32) *ListIncidentProgressResponse {
	s.StatusCode = &v
	return s
}

func (s *ListIncidentProgressResponse) SetBody(v *ListIncidentProgressResponseBody) *ListIncidentProgressResponse {
	s.Body = v
	return s
}

func (s *ListIncidentProgressResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
