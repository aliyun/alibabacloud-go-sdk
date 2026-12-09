// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFirewallPolicyShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateFirewallPolicyShrinkRequest
	GetDescription() *string
	SetFirewallPolicyId(v string) *UpdateFirewallPolicyShrinkRequest
	GetFirewallPolicyId() *string
	SetFirewallRulesShrink(v string) *UpdateFirewallPolicyShrinkRequest
	GetFirewallRulesShrink() *string
	SetName(v string) *UpdateFirewallPolicyShrinkRequest
	GetName() *string
}

type UpdateFirewallPolicyShrinkRequest struct {
	// The description of the firewall policy.
	//
	// example:
	//
	// firewall1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The firewall policy ID.
	//
	// example:
	//
	// fw-xxx
	FirewallPolicyId *string `json:"FirewallPolicyId,omitempty" xml:"FirewallPolicyId,omitempty"`
	// The array of firewall policy rules.
	FirewallRulesShrink *string `json:"FirewallRules,omitempty" xml:"FirewallRules,omitempty"`
	// The firewall policy name.
	//
	// example:
	//
	// firewall1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s UpdateFirewallPolicyShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFirewallPolicyShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateFirewallPolicyShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateFirewallPolicyShrinkRequest) GetFirewallPolicyId() *string {
	return s.FirewallPolicyId
}

func (s *UpdateFirewallPolicyShrinkRequest) GetFirewallRulesShrink() *string {
	return s.FirewallRulesShrink
}

func (s *UpdateFirewallPolicyShrinkRequest) GetName() *string {
	return s.Name
}

func (s *UpdateFirewallPolicyShrinkRequest) SetDescription(v string) *UpdateFirewallPolicyShrinkRequest {
	s.Description = &v
	return s
}

func (s *UpdateFirewallPolicyShrinkRequest) SetFirewallPolicyId(v string) *UpdateFirewallPolicyShrinkRequest {
	s.FirewallPolicyId = &v
	return s
}

func (s *UpdateFirewallPolicyShrinkRequest) SetFirewallRulesShrink(v string) *UpdateFirewallPolicyShrinkRequest {
	s.FirewallRulesShrink = &v
	return s
}

func (s *UpdateFirewallPolicyShrinkRequest) SetName(v string) *UpdateFirewallPolicyShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdateFirewallPolicyShrinkRequest) Validate() error {
	return dara.Validate(s)
}
