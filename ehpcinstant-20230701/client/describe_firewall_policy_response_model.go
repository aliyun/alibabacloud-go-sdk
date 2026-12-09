// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFirewallPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeFirewallPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeFirewallPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DescribeFirewallPolicyResponseBody) *DescribeFirewallPolicyResponse
	GetBody() *DescribeFirewallPolicyResponseBody
}

type DescribeFirewallPolicyResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeFirewallPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeFirewallPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeFirewallPolicyResponse) GoString() string {
	return s.String()
}

func (s *DescribeFirewallPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeFirewallPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeFirewallPolicyResponse) GetBody() *DescribeFirewallPolicyResponseBody {
	return s.Body
}

func (s *DescribeFirewallPolicyResponse) SetHeaders(v map[string]*string) *DescribeFirewallPolicyResponse {
	s.Headers = v
	return s
}

func (s *DescribeFirewallPolicyResponse) SetStatusCode(v int32) *DescribeFirewallPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeFirewallPolicyResponse) SetBody(v *DescribeFirewallPolicyResponseBody) *DescribeFirewallPolicyResponse {
	s.Body = v
	return s
}

func (s *DescribeFirewallPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
