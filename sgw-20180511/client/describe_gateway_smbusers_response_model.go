// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBUsersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewaySMBUsersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewaySMBUsersResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewaySMBUsersResponseBody) *DescribeGatewaySMBUsersResponse
	GetBody() *DescribeGatewaySMBUsersResponseBody
}

type DescribeGatewaySMBUsersResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewaySMBUsersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewaySMBUsersResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBUsersResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBUsersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewaySMBUsersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewaySMBUsersResponse) GetBody() *DescribeGatewaySMBUsersResponseBody {
	return s.Body
}

func (s *DescribeGatewaySMBUsersResponse) SetHeaders(v map[string]*string) *DescribeGatewaySMBUsersResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewaySMBUsersResponse) SetStatusCode(v int32) *DescribeGatewaySMBUsersResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponse) SetBody(v *DescribeGatewaySMBUsersResponseBody) *DescribeGatewaySMBUsersResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewaySMBUsersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
