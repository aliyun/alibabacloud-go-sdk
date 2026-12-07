// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUsersBasicInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeUsersBasicInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeUsersBasicInfoResponse
	GetStatusCode() *int32
	SetBody(v *DescribeUsersBasicInfoResponseBody) *DescribeUsersBasicInfoResponse
	GetBody() *DescribeUsersBasicInfoResponseBody
}

type DescribeUsersBasicInfoResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeUsersBasicInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeUsersBasicInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeUsersBasicInfoResponse) GoString() string {
	return s.String()
}

func (s *DescribeUsersBasicInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeUsersBasicInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeUsersBasicInfoResponse) GetBody() *DescribeUsersBasicInfoResponseBody {
	return s.Body
}

func (s *DescribeUsersBasicInfoResponse) SetHeaders(v map[string]*string) *DescribeUsersBasicInfoResponse {
	s.Headers = v
	return s
}

func (s *DescribeUsersBasicInfoResponse) SetStatusCode(v int32) *DescribeUsersBasicInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeUsersBasicInfoResponse) SetBody(v *DescribeUsersBasicInfoResponseBody) *DescribeUsersBasicInfoResponse {
	s.Body = v
	return s
}

func (s *DescribeUsersBasicInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
