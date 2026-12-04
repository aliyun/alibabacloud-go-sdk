// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterInfoByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoClusterInfoByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoClusterInfoByProjectResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoClusterInfoByProjectResponseBody) *ListAutoClusterInfoByProjectResponse
	GetBody() *ListAutoClusterInfoByProjectResponseBody
}

type ListAutoClusterInfoByProjectResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoClusterInfoByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoClusterInfoByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoByProjectResponse) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoClusterInfoByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoClusterInfoByProjectResponse) GetBody() *ListAutoClusterInfoByProjectResponseBody {
	return s.Body
}

func (s *ListAutoClusterInfoByProjectResponse) SetHeaders(v map[string]*string) *ListAutoClusterInfoByProjectResponse {
	s.Headers = v
	return s
}

func (s *ListAutoClusterInfoByProjectResponse) SetStatusCode(v int32) *ListAutoClusterInfoByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponse) SetBody(v *ListAutoClusterInfoByProjectResponseBody) *ListAutoClusterInfoByProjectResponse {
	s.Body = v
	return s
}

func (s *ListAutoClusterInfoByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
