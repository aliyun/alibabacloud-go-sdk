// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFirewallPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFirewallPolicyId(v string) *DescribeFirewallPolicyRequest
	GetFirewallPolicyId() *string
}

type DescribeFirewallPolicyRequest struct {
	// The ID of the firewall policy.
	//
	// example:
	//
	// fw-xxx
	FirewallPolicyId *string `json:"FirewallPolicyId,omitempty" xml:"FirewallPolicyId,omitempty"`
}

func (s DescribeFirewallPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeFirewallPolicyRequest) GoString() string {
	return s.String()
}

func (s *DescribeFirewallPolicyRequest) GetFirewallPolicyId() *string {
	return s.FirewallPolicyId
}

func (s *DescribeFirewallPolicyRequest) SetFirewallPolicyId(v string) *DescribeFirewallPolicyRequest {
	s.FirewallPolicyId = &v
	return s
}

func (s *DescribeFirewallPolicyRequest) Validate() error {
	return dara.Validate(s)
}
