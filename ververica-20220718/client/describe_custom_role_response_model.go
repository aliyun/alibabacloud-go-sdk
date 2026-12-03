// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomRoleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeCustomRoleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeCustomRoleResponse
	GetStatusCode() *int32
	SetBody(v *DescribeCustomRoleResponseBody) *DescribeCustomRoleResponse
	GetBody() *DescribeCustomRoleResponseBody
}

type DescribeCustomRoleResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeCustomRoleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeCustomRoleResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomRoleResponse) GoString() string {
	return s.String()
}

func (s *DescribeCustomRoleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeCustomRoleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeCustomRoleResponse) GetBody() *DescribeCustomRoleResponseBody {
	return s.Body
}

func (s *DescribeCustomRoleResponse) SetHeaders(v map[string]*string) *DescribeCustomRoleResponse {
	s.Headers = v
	return s
}

func (s *DescribeCustomRoleResponse) SetStatusCode(v int32) *DescribeCustomRoleResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeCustomRoleResponse) SetBody(v *DescribeCustomRoleResponseBody) *DescribeCustomRoleResponse {
	s.Body = v
	return s
}

func (s *DescribeCustomRoleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
