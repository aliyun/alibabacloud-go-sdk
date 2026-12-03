// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserTagsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateUserTagsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateUserTagsResponse
	GetStatusCode() *int32
	SetBody(v *CreateUserTagsResponseBody) *CreateUserTagsResponse
	GetBody() *CreateUserTagsResponseBody
}

type CreateUserTagsResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateUserTagsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateUserTagsResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateUserTagsResponse) GoString() string {
	return s.String()
}

func (s *CreateUserTagsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateUserTagsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateUserTagsResponse) GetBody() *CreateUserTagsResponseBody {
	return s.Body
}

func (s *CreateUserTagsResponse) SetHeaders(v map[string]*string) *CreateUserTagsResponse {
	s.Headers = v
	return s
}

func (s *CreateUserTagsResponse) SetStatusCode(v int32) *CreateUserTagsResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateUserTagsResponse) SetBody(v *CreateUserTagsResponseBody) *CreateUserTagsResponse {
	s.Body = v
	return s
}

func (s *CreateUserTagsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
