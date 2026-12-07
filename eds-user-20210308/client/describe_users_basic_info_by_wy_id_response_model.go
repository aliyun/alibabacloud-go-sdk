// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUsersBasicInfoByWyIdResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeUsersBasicInfoByWyIdResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeUsersBasicInfoByWyIdResponse
	GetStatusCode() *int32
	SetBody(v *DescribeUsersBasicInfoByWyIdResponseBody) *DescribeUsersBasicInfoByWyIdResponse
	GetBody() *DescribeUsersBasicInfoByWyIdResponseBody
}

type DescribeUsersBasicInfoByWyIdResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeUsersBasicInfoByWyIdResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeUsersBasicInfoByWyIdResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeUsersBasicInfoByWyIdResponse) GoString() string {
	return s.String()
}

func (s *DescribeUsersBasicInfoByWyIdResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeUsersBasicInfoByWyIdResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeUsersBasicInfoByWyIdResponse) GetBody() *DescribeUsersBasicInfoByWyIdResponseBody {
	return s.Body
}

func (s *DescribeUsersBasicInfoByWyIdResponse) SetHeaders(v map[string]*string) *DescribeUsersBasicInfoByWyIdResponse {
	s.Headers = v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponse) SetStatusCode(v int32) *DescribeUsersBasicInfoByWyIdResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponse) SetBody(v *DescribeUsersBasicInfoByWyIdResponseBody) *DescribeUsersBasicInfoByWyIdResponse {
	s.Body = v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
