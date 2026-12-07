// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBindAccountLessLoginUserResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListBindAccountLessLoginUserResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListBindAccountLessLoginUserResponse
	GetStatusCode() *int32
	SetBody(v *ListBindAccountLessLoginUserResponseBody) *ListBindAccountLessLoginUserResponse
	GetBody() *ListBindAccountLessLoginUserResponseBody
}

type ListBindAccountLessLoginUserResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListBindAccountLessLoginUserResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListBindAccountLessLoginUserResponse) String() string {
	return dara.Prettify(s)
}

func (s ListBindAccountLessLoginUserResponse) GoString() string {
	return s.String()
}

func (s *ListBindAccountLessLoginUserResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListBindAccountLessLoginUserResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListBindAccountLessLoginUserResponse) GetBody() *ListBindAccountLessLoginUserResponseBody {
	return s.Body
}

func (s *ListBindAccountLessLoginUserResponse) SetHeaders(v map[string]*string) *ListBindAccountLessLoginUserResponse {
	s.Headers = v
	return s
}

func (s *ListBindAccountLessLoginUserResponse) SetStatusCode(v int32) *ListBindAccountLessLoginUserResponse {
	s.StatusCode = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponse) SetBody(v *ListBindAccountLessLoginUserResponseBody) *ListBindAccountLessLoginUserResponse {
	s.Body = v
	return s
}

func (s *ListBindAccountLessLoginUserResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
