// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUsersInfoByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListUsersInfoByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListUsersInfoByProjectResponse
	GetStatusCode() *int32
	SetBody(v *ListUsersInfoByProjectResponseBody) *ListUsersInfoByProjectResponse
	GetBody() *ListUsersInfoByProjectResponseBody
}

type ListUsersInfoByProjectResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListUsersInfoByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListUsersInfoByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s ListUsersInfoByProjectResponse) GoString() string {
	return s.String()
}

func (s *ListUsersInfoByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListUsersInfoByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListUsersInfoByProjectResponse) GetBody() *ListUsersInfoByProjectResponseBody {
	return s.Body
}

func (s *ListUsersInfoByProjectResponse) SetHeaders(v map[string]*string) *ListUsersInfoByProjectResponse {
	s.Headers = v
	return s
}

func (s *ListUsersInfoByProjectResponse) SetStatusCode(v int32) *ListUsersInfoByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *ListUsersInfoByProjectResponse) SetBody(v *ListUsersInfoByProjectResponseBody) *ListUsersInfoByProjectResponse {
	s.Body = v
	return s
}

func (s *ListUsersInfoByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
