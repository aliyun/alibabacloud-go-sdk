// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstanceSpecInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeInstanceSpecInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeInstanceSpecInfoResponse
	GetStatusCode() *int32
	SetBody(v *DescribeInstanceSpecInfoResponseBody) *DescribeInstanceSpecInfoResponse
	GetBody() *DescribeInstanceSpecInfoResponseBody
}

type DescribeInstanceSpecInfoResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeInstanceSpecInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeInstanceSpecInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstanceSpecInfoResponse) GoString() string {
	return s.String()
}

func (s *DescribeInstanceSpecInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeInstanceSpecInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeInstanceSpecInfoResponse) GetBody() *DescribeInstanceSpecInfoResponseBody {
	return s.Body
}

func (s *DescribeInstanceSpecInfoResponse) SetHeaders(v map[string]*string) *DescribeInstanceSpecInfoResponse {
	s.Headers = v
	return s
}

func (s *DescribeInstanceSpecInfoResponse) SetStatusCode(v int32) *DescribeInstanceSpecInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeInstanceSpecInfoResponse) SetBody(v *DescribeInstanceSpecInfoResponseBody) *DescribeInstanceSpecInfoResponse {
	s.Body = v
	return s
}

func (s *DescribeInstanceSpecInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
