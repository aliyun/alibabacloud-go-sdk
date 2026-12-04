// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoMvByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoMvByProjectResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoMvByProjectResponseBody) *ListAutoMvByProjectResponse
	GetBody() *ListAutoMvByProjectResponseBody
}

type ListAutoMvByProjectResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoMvByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoMvByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvByProjectResponse) GoString() string {
	return s.String()
}

func (s *ListAutoMvByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoMvByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoMvByProjectResponse) GetBody() *ListAutoMvByProjectResponseBody {
	return s.Body
}

func (s *ListAutoMvByProjectResponse) SetHeaders(v map[string]*string) *ListAutoMvByProjectResponse {
	s.Headers = v
	return s
}

func (s *ListAutoMvByProjectResponse) SetStatusCode(v int32) *ListAutoMvByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoMvByProjectResponse) SetBody(v *ListAutoMvByProjectResponseBody) *ListAutoMvByProjectResponse {
	s.Body = v
	return s
}

func (s *ListAutoMvByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
