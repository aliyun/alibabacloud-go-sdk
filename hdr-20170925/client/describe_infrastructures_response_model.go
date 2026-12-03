// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInfrastructuresResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeInfrastructuresResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeInfrastructuresResponse
	GetStatusCode() *int32
	SetBody(v *DescribeInfrastructuresResponseBody) *DescribeInfrastructuresResponse
	GetBody() *DescribeInfrastructuresResponseBody
}

type DescribeInfrastructuresResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeInfrastructuresResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeInfrastructuresResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeInfrastructuresResponse) GoString() string {
	return s.String()
}

func (s *DescribeInfrastructuresResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeInfrastructuresResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeInfrastructuresResponse) GetBody() *DescribeInfrastructuresResponseBody {
	return s.Body
}

func (s *DescribeInfrastructuresResponse) SetHeaders(v map[string]*string) *DescribeInfrastructuresResponse {
	s.Headers = v
	return s
}

func (s *DescribeInfrastructuresResponse) SetStatusCode(v int32) *DescribeInfrastructuresResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeInfrastructuresResponse) SetBody(v *DescribeInfrastructuresResponseBody) *DescribeInfrastructuresResponse {
	s.Body = v
	return s
}

func (s *DescribeInfrastructuresResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
