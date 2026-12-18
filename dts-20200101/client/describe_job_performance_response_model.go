// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeJobPerformanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeJobPerformanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeJobPerformanceResponse
	GetStatusCode() *int32
	SetBody(v *DescribeJobPerformanceResponseBody) *DescribeJobPerformanceResponse
	GetBody() *DescribeJobPerformanceResponseBody
}

type DescribeJobPerformanceResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeJobPerformanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeJobPerformanceResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeJobPerformanceResponse) GoString() string {
	return s.String()
}

func (s *DescribeJobPerformanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeJobPerformanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeJobPerformanceResponse) GetBody() *DescribeJobPerformanceResponseBody {
	return s.Body
}

func (s *DescribeJobPerformanceResponse) SetHeaders(v map[string]*string) *DescribeJobPerformanceResponse {
	s.Headers = v
	return s
}

func (s *DescribeJobPerformanceResponse) SetStatusCode(v int32) *DescribeJobPerformanceResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeJobPerformanceResponse) SetBody(v *DescribeJobPerformanceResponseBody) *DescribeJobPerformanceResponse {
	s.Body = v
	return s
}

func (s *DescribeJobPerformanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
