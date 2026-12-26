// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLogAutoScalePolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeLogAutoScalePolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeLogAutoScalePolicyResponse
	GetStatusCode() *int32
	SetBody(v *DescribeLogAutoScalePolicyResponseBody) *DescribeLogAutoScalePolicyResponse
	GetBody() *DescribeLogAutoScalePolicyResponseBody
}

type DescribeLogAutoScalePolicyResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeLogAutoScalePolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeLogAutoScalePolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeLogAutoScalePolicyResponse) GoString() string {
	return s.String()
}

func (s *DescribeLogAutoScalePolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeLogAutoScalePolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeLogAutoScalePolicyResponse) GetBody() *DescribeLogAutoScalePolicyResponseBody {
	return s.Body
}

func (s *DescribeLogAutoScalePolicyResponse) SetHeaders(v map[string]*string) *DescribeLogAutoScalePolicyResponse {
	s.Headers = v
	return s
}

func (s *DescribeLogAutoScalePolicyResponse) SetStatusCode(v int32) *DescribeLogAutoScalePolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeLogAutoScalePolicyResponse) SetBody(v *DescribeLogAutoScalePolicyResponseBody) *DescribeLogAutoScalePolicyResponse {
	s.Body = v
	return s
}

func (s *DescribeLogAutoScalePolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
