// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAuthorizedJobSchedulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAuthorizedJobSchedulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAuthorizedJobSchedulesResponse
	GetStatusCode() *int32
	SetBody(v *ListAuthorizedJobSchedulesResponseBody) *ListAuthorizedJobSchedulesResponse
	GetBody() *ListAuthorizedJobSchedulesResponseBody
}

type ListAuthorizedJobSchedulesResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAuthorizedJobSchedulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAuthorizedJobSchedulesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAuthorizedJobSchedulesResponse) GoString() string {
	return s.String()
}

func (s *ListAuthorizedJobSchedulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAuthorizedJobSchedulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAuthorizedJobSchedulesResponse) GetBody() *ListAuthorizedJobSchedulesResponseBody {
	return s.Body
}

func (s *ListAuthorizedJobSchedulesResponse) SetHeaders(v map[string]*string) *ListAuthorizedJobSchedulesResponse {
	s.Headers = v
	return s
}

func (s *ListAuthorizedJobSchedulesResponse) SetStatusCode(v int32) *ListAuthorizedJobSchedulesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponse) SetBody(v *ListAuthorizedJobSchedulesResponseBody) *ListAuthorizedJobSchedulesResponse {
	s.Body = v
	return s
}

func (s *ListAuthorizedJobSchedulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
