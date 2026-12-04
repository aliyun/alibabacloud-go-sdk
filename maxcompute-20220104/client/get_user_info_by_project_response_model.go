// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserInfoByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetUserInfoByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetUserInfoByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetUserInfoByProjectResponseBody) *GetUserInfoByProjectResponse
	GetBody() *GetUserInfoByProjectResponseBody
}

type GetUserInfoByProjectResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetUserInfoByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetUserInfoByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetUserInfoByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetUserInfoByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetUserInfoByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetUserInfoByProjectResponse) GetBody() *GetUserInfoByProjectResponseBody {
	return s.Body
}

func (s *GetUserInfoByProjectResponse) SetHeaders(v map[string]*string) *GetUserInfoByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetUserInfoByProjectResponse) SetStatusCode(v int32) *GetUserInfoByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetUserInfoByProjectResponse) SetBody(v *GetUserInfoByProjectResponseBody) *GetUserInfoByProjectResponse {
	s.Body = v
	return s
}

func (s *GetUserInfoByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
