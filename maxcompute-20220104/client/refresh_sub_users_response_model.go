// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshSubUsersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RefreshSubUsersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RefreshSubUsersResponse
	GetStatusCode() *int32
	SetBody(v *RefreshSubUsersResponseBody) *RefreshSubUsersResponse
	GetBody() *RefreshSubUsersResponseBody
}

type RefreshSubUsersResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RefreshSubUsersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RefreshSubUsersResponse) String() string {
	return dara.Prettify(s)
}

func (s RefreshSubUsersResponse) GoString() string {
	return s.String()
}

func (s *RefreshSubUsersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RefreshSubUsersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RefreshSubUsersResponse) GetBody() *RefreshSubUsersResponseBody {
	return s.Body
}

func (s *RefreshSubUsersResponse) SetHeaders(v map[string]*string) *RefreshSubUsersResponse {
	s.Headers = v
	return s
}

func (s *RefreshSubUsersResponse) SetStatusCode(v int32) *RefreshSubUsersResponse {
	s.StatusCode = &v
	return s
}

func (s *RefreshSubUsersResponse) SetBody(v *RefreshSubUsersResponseBody) *RefreshSubUsersResponse {
	s.Body = v
	return s
}

func (s *RefreshSubUsersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
