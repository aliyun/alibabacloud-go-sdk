// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFirewallPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFirewallPolicyId(v string) *DeleteFirewallPolicyRequest
	GetFirewallPolicyId() *string
}

type DeleteFirewallPolicyRequest struct {
	// The ID of the firewall policy.
	//
	// example:
	//
	// fw-xxx
	FirewallPolicyId *string `json:"FirewallPolicyId,omitempty" xml:"FirewallPolicyId,omitempty"`
}

func (s DeleteFirewallPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteFirewallPolicyRequest) GoString() string {
	return s.String()
}

func (s *DeleteFirewallPolicyRequest) GetFirewallPolicyId() *string {
	return s.FirewallPolicyId
}

func (s *DeleteFirewallPolicyRequest) SetFirewallPolicyId(v string) *DeleteFirewallPolicyRequest {
	s.FirewallPolicyId = &v
	return s
}

func (s *DeleteFirewallPolicyRequest) Validate() error {
	return dara.Validate(s)
}
