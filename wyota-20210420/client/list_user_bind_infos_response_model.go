// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserBindInfosResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListUserBindInfosResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListUserBindInfosResponse
	GetStatusCode() *int32
	SetBody(v *ListUserBindInfosResponseBody) *ListUserBindInfosResponse
	GetBody() *ListUserBindInfosResponseBody
}

type ListUserBindInfosResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListUserBindInfosResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListUserBindInfosResponse) String() string {
	return dara.Prettify(s)
}

func (s ListUserBindInfosResponse) GoString() string {
	return s.String()
}

func (s *ListUserBindInfosResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListUserBindInfosResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListUserBindInfosResponse) GetBody() *ListUserBindInfosResponseBody {
	return s.Body
}

func (s *ListUserBindInfosResponse) SetHeaders(v map[string]*string) *ListUserBindInfosResponse {
	s.Headers = v
	return s
}

func (s *ListUserBindInfosResponse) SetStatusCode(v int32) *ListUserBindInfosResponse {
	s.StatusCode = &v
	return s
}

func (s *ListUserBindInfosResponse) SetBody(v *ListUserBindInfosResponseBody) *ListUserBindInfosResponse {
	s.Body = v
	return s
}

func (s *ListUserBindInfosResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
