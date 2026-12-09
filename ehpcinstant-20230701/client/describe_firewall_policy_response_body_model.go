// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFirewallPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *DescribeFirewallPolicyResponseBody
	GetCreateTime() *string
	SetDescription(v string) *DescribeFirewallPolicyResponseBody
	GetDescription() *string
	SetFirewallPolicyId(v string) *DescribeFirewallPolicyResponseBody
	GetFirewallPolicyId() *string
	SetFirewallRules(v []*DescribeFirewallPolicyResponseBodyFirewallRules) *DescribeFirewallPolicyResponseBody
	GetFirewallRules() []*DescribeFirewallPolicyResponseBodyFirewallRules
	SetName(v string) *DescribeFirewallPolicyResponseBody
	GetName() *string
	SetRequestId(v string) *DescribeFirewallPolicyResponseBody
	GetRequestId() *string
	SetStatus(v string) *DescribeFirewallPolicyResponseBody
	GetStatus() *string
	SetUpdateTime(v string) *DescribeFirewallPolicyResponseBody
	GetUpdateTime() *string
}

type DescribeFirewallPolicyResponseBody struct {
	// The time when the firewall policy was created.
	//
	// example:
	//
	// 2026-11-25 16:25:31
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the firewall policy.
	//
	// example:
	//
	// firewall1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the firewall policy.
	//
	// example:
	//
	// fw-xxx
	FirewallPolicyId *string `json:"FirewallPolicyId,omitempty" xml:"FirewallPolicyId,omitempty"`
	// The firewall rules.
	FirewallRules []*DescribeFirewallPolicyResponseBodyFirewallRules `json:"FirewallRules,omitempty" xml:"FirewallRules,omitempty" type:"Repeated"`
	// The firewall policy name.
	//
	// example:
	//
	// firewall1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the firewall policy.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The time when the firewall policy was updated.
	//
	// example:
	//
	// 2026-11-25 16:25:31
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s DescribeFirewallPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeFirewallPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeFirewallPolicyResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeFirewallPolicyResponseBody) GetDescription() *string {
	return s.Description
}

func (s *DescribeFirewallPolicyResponseBody) GetFirewallPolicyId() *string {
	return s.FirewallPolicyId
}

func (s *DescribeFirewallPolicyResponseBody) GetFirewallRules() []*DescribeFirewallPolicyResponseBodyFirewallRules {
	return s.FirewallRules
}

func (s *DescribeFirewallPolicyResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeFirewallPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeFirewallPolicyResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeFirewallPolicyResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *DescribeFirewallPolicyResponseBody) SetCreateTime(v string) *DescribeFirewallPolicyResponseBody {
	s.CreateTime = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBody) SetDescription(v string) *DescribeFirewallPolicyResponseBody {
	s.Description = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBody) SetFirewallPolicyId(v string) *DescribeFirewallPolicyResponseBody {
	s.FirewallPolicyId = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBody) SetFirewallRules(v []*DescribeFirewallPolicyResponseBodyFirewallRules) *DescribeFirewallPolicyResponseBody {
	s.FirewallRules = v
	return s
}

func (s *DescribeFirewallPolicyResponseBody) SetName(v string) *DescribeFirewallPolicyResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBody) SetRequestId(v string) *DescribeFirewallPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBody) SetStatus(v string) *DescribeFirewallPolicyResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBody) SetUpdateTime(v string) *DescribeFirewallPolicyResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBody) Validate() error {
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

type DescribeFirewallPolicyResponseBodyFirewallRules struct {
	// The description of the rule.
	//
	// example:
	//
	// rule1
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

func (s DescribeFirewallPolicyResponseBodyFirewallRules) String() string {
	return dara.Prettify(s)
}

func (s DescribeFirewallPolicyResponseBodyFirewallRules) GoString() string {
	return s.String()
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) GetDescription() *string {
	return s.Description
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) GetIpProtocol() *string {
	return s.IpProtocol
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) GetPortRange() *string {
	return s.PortRange
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) GetSourceCidrIp() *string {
	return s.SourceCidrIp
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) SetDescription(v string) *DescribeFirewallPolicyResponseBodyFirewallRules {
	s.Description = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) SetIpProtocol(v string) *DescribeFirewallPolicyResponseBodyFirewallRules {
	s.IpProtocol = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) SetPortRange(v string) *DescribeFirewallPolicyResponseBodyFirewallRules {
	s.PortRange = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) SetSourceCidrIp(v string) *DescribeFirewallPolicyResponseBodyFirewallRules {
	s.SourceCidrIp = &v
	return s
}

func (s *DescribeFirewallPolicyResponseBodyFirewallRules) Validate() error {
	return dara.Validate(s)
}
