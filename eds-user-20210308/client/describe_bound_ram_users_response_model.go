// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBoundRamUsersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeBoundRamUsersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeBoundRamUsersResponse
	GetStatusCode() *int32
	SetBody(v *DescribeBoundRamUsersResponseBody) *DescribeBoundRamUsersResponse
	GetBody() *DescribeBoundRamUsersResponseBody
}

type DescribeBoundRamUsersResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeBoundRamUsersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeBoundRamUsersResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeBoundRamUsersResponse) GoString() string {
	return s.String()
}

func (s *DescribeBoundRamUsersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeBoundRamUsersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeBoundRamUsersResponse) GetBody() *DescribeBoundRamUsersResponseBody {
	return s.Body
}

func (s *DescribeBoundRamUsersResponse) SetHeaders(v map[string]*string) *DescribeBoundRamUsersResponse {
	s.Headers = v
	return s
}

func (s *DescribeBoundRamUsersResponse) SetStatusCode(v int32) *DescribeBoundRamUsersResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeBoundRamUsersResponse) SetBody(v *DescribeBoundRamUsersResponseBody) *DescribeBoundRamUsersResponse {
	s.Body = v
	return s
}

func (s *DescribeBoundRamUsersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
