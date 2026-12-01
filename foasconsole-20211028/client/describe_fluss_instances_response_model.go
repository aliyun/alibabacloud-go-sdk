// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFlussInstancesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeFlussInstancesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeFlussInstancesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeFlussInstancesResponseBody) *DescribeFlussInstancesResponse
	GetBody() *DescribeFlussInstancesResponseBody
}

type DescribeFlussInstancesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeFlussInstancesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeFlussInstancesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeFlussInstancesResponse) GoString() string {
	return s.String()
}

func (s *DescribeFlussInstancesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeFlussInstancesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeFlussInstancesResponse) GetBody() *DescribeFlussInstancesResponseBody {
	return s.Body
}

func (s *DescribeFlussInstancesResponse) SetHeaders(v map[string]*string) *DescribeFlussInstancesResponse {
	s.Headers = v
	return s
}

func (s *DescribeFlussInstancesResponse) SetStatusCode(v int32) *DescribeFlussInstancesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeFlussInstancesResponse) SetBody(v *DescribeFlussInstancesResponseBody) *DescribeFlussInstancesResponse {
	s.Body = v
	return s
}

func (s *DescribeFlussInstancesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
