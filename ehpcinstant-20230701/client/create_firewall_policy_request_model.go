// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFirewallPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateFirewallPolicyRequest
	GetDescription() *string
	SetFirewallRules(v []*CreateFirewallPolicyRequestFirewallRules) *CreateFirewallPolicyRequest
	GetFirewallRules() []*CreateFirewallPolicyRequestFirewallRules
	SetName(v string) *CreateFirewallPolicyRequest
	GetName() *string
}

type CreateFirewallPolicyRequest struct {
	// The description of the firewall policy.
	//
	// example:
	//
	// firewall1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The array of firewall rules.
	FirewallRules []*CreateFirewallPolicyRequestFirewallRules `json:"FirewallRules,omitempty" xml:"FirewallRules,omitempty" type:"Repeated"`
	// The firewall Policy Name.
	//
	// example:
	//
	// firewall1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateFirewallPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFirewallPolicyRequest) GoString() string {
	return s.String()
}

func (s *CreateFirewallPolicyRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateFirewallPolicyRequest) GetFirewallRules() []*CreateFirewallPolicyRequestFirewallRules {
	return s.FirewallRules
}

func (s *CreateFirewallPolicyRequest) GetName() *string {
	return s.Name
}

func (s *CreateFirewallPolicyRequest) SetDescription(v string) *CreateFirewallPolicyRequest {
	s.Description = &v
	return s
}

func (s *CreateFirewallPolicyRequest) SetFirewallRules(v []*CreateFirewallPolicyRequestFirewallRules) *CreateFirewallPolicyRequest {
	s.FirewallRules = v
	return s
}

func (s *CreateFirewallPolicyRequest) SetName(v string) *CreateFirewallPolicyRequest {
	s.Name = &v
	return s
}

func (s *CreateFirewallPolicyRequest) Validate() error {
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

type CreateFirewallPolicyRequestFirewallRules struct {
	// The description of the rule.
	//
	// example:
	//
	// Rule1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The network layer or transport layer protocol.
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

func (s CreateFirewallPolicyRequestFirewallRules) String() string {
	return dara.Prettify(s)
}

func (s CreateFirewallPolicyRequestFirewallRules) GoString() string {
	return s.String()
}

func (s *CreateFirewallPolicyRequestFirewallRules) GetDescription() *string {
	return s.Description
}

func (s *CreateFirewallPolicyRequestFirewallRules) GetIpProtocol() *string {
	return s.IpProtocol
}

func (s *CreateFirewallPolicyRequestFirewallRules) GetPortRange() *string {
	return s.PortRange
}

func (s *CreateFirewallPolicyRequestFirewallRules) GetSourceCidrIp() *string {
	return s.SourceCidrIp
}

func (s *CreateFirewallPolicyRequestFirewallRules) SetDescription(v string) *CreateFirewallPolicyRequestFirewallRules {
	s.Description = &v
	return s
}

func (s *CreateFirewallPolicyRequestFirewallRules) SetIpProtocol(v string) *CreateFirewallPolicyRequestFirewallRules {
	s.IpProtocol = &v
	return s
}

func (s *CreateFirewallPolicyRequestFirewallRules) SetPortRange(v string) *CreateFirewallPolicyRequestFirewallRules {
	s.PortRange = &v
	return s
}

func (s *CreateFirewallPolicyRequestFirewallRules) SetSourceCidrIp(v string) *CreateFirewallPolicyRequestFirewallRules {
	s.SourceCidrIp = &v
	return s
}

func (s *CreateFirewallPolicyRequestFirewallRules) Validate() error {
	return dara.Validate(s)
}
