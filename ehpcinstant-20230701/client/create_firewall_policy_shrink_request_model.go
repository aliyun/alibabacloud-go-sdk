// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFirewallPolicyShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateFirewallPolicyShrinkRequest
	GetDescription() *string
	SetFirewallRulesShrink(v string) *CreateFirewallPolicyShrinkRequest
	GetFirewallRulesShrink() *string
	SetName(v string) *CreateFirewallPolicyShrinkRequest
	GetName() *string
}

type CreateFirewallPolicyShrinkRequest struct {
	// The description of the firewall policy.
	//
	// example:
	//
	// firewall1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The array of firewall rules.
	FirewallRulesShrink *string `json:"FirewallRules,omitempty" xml:"FirewallRules,omitempty"`
	// The firewall Policy Name.
	//
	// example:
	//
	// firewall1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateFirewallPolicyShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFirewallPolicyShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateFirewallPolicyShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateFirewallPolicyShrinkRequest) GetFirewallRulesShrink() *string {
	return s.FirewallRulesShrink
}

func (s *CreateFirewallPolicyShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateFirewallPolicyShrinkRequest) SetDescription(v string) *CreateFirewallPolicyShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateFirewallPolicyShrinkRequest) SetFirewallRulesShrink(v string) *CreateFirewallPolicyShrinkRequest {
	s.FirewallRulesShrink = &v
	return s
}

func (s *CreateFirewallPolicyShrinkRequest) SetName(v string) *CreateFirewallPolicyShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateFirewallPolicyShrinkRequest) Validate() error {
	return dara.Validate(s)
}
