// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSchedulingPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSchedulingPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSchedulingPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSchedulingPolicyResponseBody) *DescribeSchedulingPolicyResponse
	GetBody() *DescribeSchedulingPolicyResponseBody
}

type DescribeSchedulingPolicyResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSchedulingPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSchedulingPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSchedulingPolicyResponse) GoString() string {
	return s.String()
}

func (s *DescribeSchedulingPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSchedulingPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSchedulingPolicyResponse) GetBody() *DescribeSchedulingPolicyResponseBody {
	return s.Body
}

func (s *DescribeSchedulingPolicyResponse) SetHeaders(v map[string]*string) *DescribeSchedulingPolicyResponse {
	s.Headers = v
	return s
}

func (s *DescribeSchedulingPolicyResponse) SetStatusCode(v int32) *DescribeSchedulingPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSchedulingPolicyResponse) SetBody(v *DescribeSchedulingPolicyResponseBody) *DescribeSchedulingPolicyResponse {
	s.Body = v
	return s
}

func (s *DescribeSchedulingPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
