// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionGroupsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeProtectionGroupsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeProtectionGroupsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeProtectionGroupsResponseBody) *DescribeProtectionGroupsResponse
	GetBody() *DescribeProtectionGroupsResponseBody
}

type DescribeProtectionGroupsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeProtectionGroupsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeProtectionGroupsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionGroupsResponse) GoString() string {
	return s.String()
}

func (s *DescribeProtectionGroupsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeProtectionGroupsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeProtectionGroupsResponse) GetBody() *DescribeProtectionGroupsResponseBody {
	return s.Body
}

func (s *DescribeProtectionGroupsResponse) SetHeaders(v map[string]*string) *DescribeProtectionGroupsResponse {
	s.Headers = v
	return s
}

func (s *DescribeProtectionGroupsResponse) SetStatusCode(v int32) *DescribeProtectionGroupsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeProtectionGroupsResponse) SetBody(v *DescribeProtectionGroupsResponseBody) *DescribeProtectionGroupsResponse {
	s.Body = v
	return s
}

func (s *DescribeProtectionGroupsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
