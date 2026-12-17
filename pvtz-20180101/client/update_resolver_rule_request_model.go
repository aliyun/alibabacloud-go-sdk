// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateResolverRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndpointId(v string) *UpdateResolverRuleRequest
	GetEndpointId() *string
	SetForwardIp(v []*UpdateResolverRuleRequestForwardIp) *UpdateResolverRuleRequest
	GetForwardIp() []*UpdateResolverRuleRequestForwardIp
	SetLang(v string) *UpdateResolverRuleRequest
	GetLang() *string
	SetName(v string) *UpdateResolverRuleRequest
	GetName() *string
	SetPriorityForwardConfigs(v []*UpdateResolverRuleRequestPriorityForwardConfigs) *UpdateResolverRuleRequest
	GetPriorityForwardConfigs() []*UpdateResolverRuleRequestPriorityForwardConfigs
	SetRuleId(v string) *UpdateResolverRuleRequest
	GetRuleId() *string
}

type UpdateResolverRuleRequest struct {
	// The ID of the endpoint.
	//
	// example:
	//
	// hr****
	EndpointId *string `json:"EndpointId,omitempty" xml:"EndpointId,omitempty"`
	// The list of IP addresses and ports of external DNS servers. These are the IP addresses and ports of the destination servers to which DNS query traffic is forwarded. You can specify up to six destination servers. Both private and public IP addresses are supported.
	//
	// >If the specified external DNS server uses a public IP address and the ECS instances in the VPC of your outbound endpoint are not assigned public IP addresses, activate NAT Gateway and create and manage SNAT entries for the VPC NAT gateway.
	ForwardIp []*UpdateResolverRuleRequestForwardIp `json:"ForwardIp,omitempty" xml:"ForwardIp,omitempty" type:"Repeated"`
	// The language of the response. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// Default value: en.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The name of the forwarding rule.
	//
	// example:
	//
	// ForwardingRule-test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of priority forwarding configurations.
	PriorityForwardConfigs []*UpdateResolverRuleRequestPriorityForwardConfigs `json:"PriorityForwardConfigs,omitempty" xml:"PriorityForwardConfigs,omitempty" type:"Repeated"`
	// The ID of the forwarding rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// hr****
	RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s UpdateResolverRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateResolverRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateResolverRuleRequest) GetEndpointId() *string {
	return s.EndpointId
}

func (s *UpdateResolverRuleRequest) GetForwardIp() []*UpdateResolverRuleRequestForwardIp {
	return s.ForwardIp
}

func (s *UpdateResolverRuleRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateResolverRuleRequest) GetName() *string {
	return s.Name
}

func (s *UpdateResolverRuleRequest) GetPriorityForwardConfigs() []*UpdateResolverRuleRequestPriorityForwardConfigs {
	return s.PriorityForwardConfigs
}

func (s *UpdateResolverRuleRequest) GetRuleId() *string {
	return s.RuleId
}

func (s *UpdateResolverRuleRequest) SetEndpointId(v string) *UpdateResolverRuleRequest {
	s.EndpointId = &v
	return s
}

func (s *UpdateResolverRuleRequest) SetForwardIp(v []*UpdateResolverRuleRequestForwardIp) *UpdateResolverRuleRequest {
	s.ForwardIp = v
	return s
}

func (s *UpdateResolverRuleRequest) SetLang(v string) *UpdateResolverRuleRequest {
	s.Lang = &v
	return s
}

func (s *UpdateResolverRuleRequest) SetName(v string) *UpdateResolverRuleRequest {
	s.Name = &v
	return s
}

func (s *UpdateResolverRuleRequest) SetPriorityForwardConfigs(v []*UpdateResolverRuleRequestPriorityForwardConfigs) *UpdateResolverRuleRequest {
	s.PriorityForwardConfigs = v
	return s
}

func (s *UpdateResolverRuleRequest) SetRuleId(v string) *UpdateResolverRuleRequest {
	s.RuleId = &v
	return s
}

func (s *UpdateResolverRuleRequest) Validate() error {
	if s.ForwardIp != nil {
		for _, item := range s.ForwardIp {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PriorityForwardConfigs != nil {
		for _, item := range s.PriorityForwardConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateResolverRuleRequestForwardIp struct {
	// The destination IP address for forwarding.
	//
	// > IP addresses in the following ranges are reserved for the system and cannot be configured as IP addresses of the external DNS system:
	//
	//  100.100.2.136-100.100.2.138
	//
	//  100.100.2.116-100.100.2.118
	//
	// example:
	//
	// 172.16.XX.XX
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The port number of the destination IP address for forwarding.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
}

func (s UpdateResolverRuleRequestForwardIp) String() string {
	return dara.Prettify(s)
}

func (s UpdateResolverRuleRequestForwardIp) GoString() string {
	return s.String()
}

func (s *UpdateResolverRuleRequestForwardIp) GetIp() *string {
	return s.Ip
}

func (s *UpdateResolverRuleRequestForwardIp) GetPort() *int32 {
	return s.Port
}

func (s *UpdateResolverRuleRequestForwardIp) SetIp(v string) *UpdateResolverRuleRequestForwardIp {
	s.Ip = &v
	return s
}

func (s *UpdateResolverRuleRequestForwardIp) SetPort(v int32) *UpdateResolverRuleRequestForwardIp {
	s.Port = &v
	return s
}

func (s *UpdateResolverRuleRequestForwardIp) Validate() error {
	return dara.Validate(s)
}

type UpdateResolverRuleRequestPriorityForwardConfigs struct {
	// The list of DNS over HTTPS (DoH) service addresses provided by Alibaba Cloud DNS.
	AlidnsServiceAddresses []*string `json:"AlidnsServiceAddresses,omitempty" xml:"AlidnsServiceAddresses,omitempty" type:"Repeated"`
	// The list of custom DoH service addresses.
	CustomAddresses []*string `json:"CustomAddresses,omitempty" xml:"CustomAddresses,omitempty" type:"Repeated"`
	// The enabling status of the priority forwarding configuration. Valid values:
	//
	// - enable: Enabled.
	//
	// - disable: Disabled.
	//
	// example:
	//
	// enable
	EnableStatus *string `json:"EnableStatus,omitempty" xml:"EnableStatus,omitempty"`
	// The priority of the priority forwarding configuration.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The protocol used for priority forwarding.
	//
	// example:
	//
	// doh
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
}

func (s UpdateResolverRuleRequestPriorityForwardConfigs) String() string {
	return dara.Prettify(s)
}

func (s UpdateResolverRuleRequestPriorityForwardConfigs) GoString() string {
	return s.String()
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) GetAlidnsServiceAddresses() []*string {
	return s.AlidnsServiceAddresses
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) GetCustomAddresses() []*string {
	return s.CustomAddresses
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) GetEnableStatus() *string {
	return s.EnableStatus
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) GetPriority() *int32 {
	return s.Priority
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) SetAlidnsServiceAddresses(v []*string) *UpdateResolverRuleRequestPriorityForwardConfigs {
	s.AlidnsServiceAddresses = v
	return s
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) SetCustomAddresses(v []*string) *UpdateResolverRuleRequestPriorityForwardConfigs {
	s.CustomAddresses = v
	return s
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) SetEnableStatus(v string) *UpdateResolverRuleRequestPriorityForwardConfigs {
	s.EnableStatus = &v
	return s
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) SetPriority(v int32) *UpdateResolverRuleRequestPriorityForwardConfigs {
	s.Priority = &v
	return s
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) SetProtocol(v string) *UpdateResolverRuleRequestPriorityForwardConfigs {
	s.Protocol = &v
	return s
}

func (s *UpdateResolverRuleRequestPriorityForwardConfigs) Validate() error {
	return dara.Validate(s)
}
