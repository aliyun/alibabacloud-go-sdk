// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFirewallPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateFirewallPolicyRequest
	GetDescription() *string
	SetFirewallPolicyId(v string) *UpdateFirewallPolicyRequest
	GetFirewallPolicyId() *string
	SetFirewallRules(v []*UpdateFirewallPolicyRequestFirewallRules) *UpdateFirewallPolicyRequest
	GetFirewallRules() []*UpdateFirewallPolicyRequestFirewallRules
	SetName(v string) *UpdateFirewallPolicyRequest
	GetName() *string
}

type UpdateFirewallPolicyRequest struct {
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
	FirewallRules []*UpdateFirewallPolicyRequestFirewallRules `json:"FirewallRules,omitempty" xml:"FirewallRules,omitempty" type:"Repeated"`
	// The firewall policy name.
	//
	// example:
	//
	// firewall1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s UpdateFirewallPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFirewallPolicyRequest) GoString() string {
	return s.String()
}

func (s *UpdateFirewallPolicyRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateFirewallPolicyRequest) GetFirewallPolicyId() *string {
	return s.FirewallPolicyId
}

func (s *UpdateFirewallPolicyRequest) GetFirewallRules() []*UpdateFirewallPolicyRequestFirewallRules {
	return s.FirewallRules
}

func (s *UpdateFirewallPolicyRequest) GetName() *string {
	return s.Name
}

func (s *UpdateFirewallPolicyRequest) SetDescription(v string) *UpdateFirewallPolicyRequest {
	s.Description = &v
	return s
}

func (s *UpdateFirewallPolicyRequest) SetFirewallPolicyId(v string) *UpdateFirewallPolicyRequest {
	s.FirewallPolicyId = &v
	return s
}

func (s *UpdateFirewallPolicyRequest) SetFirewallRules(v []*UpdateFirewallPolicyRequestFirewallRules) *UpdateFirewallPolicyRequest {
	s.FirewallRules = v
	return s
}

func (s *UpdateFirewallPolicyRequest) SetName(v string) *UpdateFirewallPolicyRequest {
	s.Name = &v
	return s
}

func (s *UpdateFirewallPolicyRequest) Validate() error {
	if s.FirewallRules != nil {
		for _, item := range s.FirewallRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateFirewallPolicyRequestFirewallRules struct {
	// The description of the rule.
	//
	// example:
	//
	// Rule1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The network or transport layer protocol.
	//
	// example:
	//
	// TCP
	IpProtocol *string `json:"IpProtocol,omitempty" xml:"IpProtocol,omitempty"`
	// The port range.
	//
	// example:
	//
	// 22/22
	PortRange *string `json:"PortRange,omitempty" xml:"PortRange,omitempty"`
	// The source CIDR block.
	//
	// example:
	//
	// 10.0.0.0/8
	SourceCidrIp *string `json:"SourceCidrIp,omitempty" xml:"SourceCidrIp,omitempty"`
}

func (s UpdateFirewallPolicyRequestFirewallRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateFirewallPolicyRequestFirewallRules) GoString() string {
	return s.String()
}

func (s *UpdateFirewallPolicyRequestFirewallRules) GetDescription() *string {
	return s.Description
}

func (s *UpdateFirewallPolicyRequestFirewallRules) GetIpProtocol() *string {
	return s.IpProtocol
}

func (s *UpdateFirewallPolicyRequestFirewallRules) GetPortRange() *string {
	return s.PortRange
}

func (s *UpdateFirewallPolicyRequestFirewallRules) GetSourceCidrIp() *string {
	return s.SourceCidrIp
}

func (s *UpdateFirewallPolicyRequestFirewallRules) SetDescription(v string) *UpdateFirewallPolicyRequestFirewallRules {
	s.Description = &v
	return s
}

func (s *UpdateFirewallPolicyRequestFirewallRules) SetIpProtocol(v string) *UpdateFirewallPolicyRequestFirewallRules {
	s.IpProtocol = &v
	return s
}

func (s *UpdateFirewallPolicyRequestFirewallRules) SetPortRange(v string) *UpdateFirewallPolicyRequestFirewallRules {
	s.PortRange = &v
	return s
}

func (s *UpdateFirewallPolicyRequestFirewallRules) SetSourceCidrIp(v string) *UpdateFirewallPolicyRequestFirewallRules {
	s.SourceCidrIp = &v
	return s
}

func (s *UpdateFirewallPolicyRequestFirewallRules) Validate() error {
	return dara.Validate(s)
}
