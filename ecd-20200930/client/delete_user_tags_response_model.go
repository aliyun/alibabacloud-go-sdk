// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserTagsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteUserTagsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteUserTagsResponse
	GetStatusCode() *int32
	SetBody(v *DeleteUserTagsResponseBody) *DeleteUserTagsResponse
	GetBody() *DeleteUserTagsResponseBody
}

type DeleteUserTagsResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteUserTagsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteUserTagsResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserTagsResponse) GoString() string {
	return s.String()
}

func (s *DeleteUserTagsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteUserTagsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteUserTagsResponse) GetBody() *DeleteUserTagsResponseBody {
	return s.Body
}

func (s *DeleteUserTagsResponse) SetHeaders(v map[string]*string) *DeleteUserTagsResponse {
	s.Headers = v
	return s
}

func (s *DeleteUserTagsResponse) SetStatusCode(v int32) *DeleteUserTagsResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteUserTagsResponse) SetBody(v *DeleteUserTagsResponseBody) *DeleteUserTagsResponse {
	s.Body = v
	return s
}

func (s *DeleteUserTagsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
