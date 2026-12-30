// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEgressProxyRuleGroupAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateEgressProxyRuleGroupAttributeRequest
	GetClientToken() *string
	SetDescription(v string) *UpdateEgressProxyRuleGroupAttributeRequest
	GetDescription() *string
	SetDryRun(v bool) *UpdateEgressProxyRuleGroupAttributeRequest
	GetDryRun() *bool
	SetEgressProxyIpPoolId(v string) *UpdateEgressProxyRuleGroupAttributeRequest
	GetEgressProxyIpPoolId() *string
	SetEgressProxyRuleGroupId(v string) *UpdateEgressProxyRuleGroupAttributeRequest
	GetEgressProxyRuleGroupId() *string
	SetEgressProxyRuleGroupName(v string) *UpdateEgressProxyRuleGroupAttributeRequest
	GetEgressProxyRuleGroupName() *string
	SetForwardPolicy(v *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) *UpdateEgressProxyRuleGroupAttributeRequest
	GetForwardPolicy() *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy
}

type UpdateEgressProxyRuleGroupAttributeRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value. Make sure that the value is unique across different requests. The ClientToken parameter can contain only ASCII characters.
	//
	// > Note If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request is different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the egress rule group. The description must be 2 to 256 characters in length and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.), and underscores (_).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to perform only a dry run on the request. Valid values:
	//
	// - **true**: sends a check request and does not update the rule group. The system checks whether the required parameters are specified, the request format is valid, and the service limits are met. If the request fails the check, the system returns an error. If the request passes the check, the system returns the DryRunOperation error code.
	//
	// - **false*	- (default): sends a regular request. If the request passes the check, the system returns an HTTP 2xx status code and performs the operation.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the egress IP pool associated with the egress rule group. After you specify this parameter, the egress IP pool is associated with the egress rule group.
	//
	// example:
	//
	// eppool-gw80d96a96ca0b00****
	EgressProxyIpPoolId *string `json:"EgressProxyIpPoolId,omitempty" xml:"EgressProxyIpPoolId,omitempty"`
	// The ID of the egress rule group to be updated.
	//
	// This parameter is required.
	//
	// example:
	//
	// eprg-uf60966a9633667c****
	EgressProxyRuleGroupId *string `json:"EgressProxyRuleGroupId,omitempty" xml:"EgressProxyRuleGroupId,omitempty"`
	// The name of the egress proxy rule group. The name must be 2 to 128 characters in length and must start with a letter or a Chinese character. It can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyRuleGroupName *string `json:"EgressProxyRuleGroupName,omitempty" xml:"EgressProxyRuleGroupName,omitempty"`
	// The forwarding rule.
	ForwardPolicy *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy `json:"ForwardPolicy,omitempty" xml:"ForwardPolicy,omitempty" type:"Struct"`
}

func (s UpdateEgressProxyRuleGroupAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyRuleGroupAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) GetEgressProxyIpPoolId() *string {
	return s.EgressProxyIpPoolId
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) GetEgressProxyRuleGroupId() *string {
	return s.EgressProxyRuleGroupId
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) GetEgressProxyRuleGroupName() *string {
	return s.EgressProxyRuleGroupName
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) GetForwardPolicy() *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy {
	return s.ForwardPolicy
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) SetClientToken(v string) *UpdateEgressProxyRuleGroupAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) SetDescription(v string) *UpdateEgressProxyRuleGroupAttributeRequest {
	s.Description = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) SetDryRun(v bool) *UpdateEgressProxyRuleGroupAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) SetEgressProxyIpPoolId(v string) *UpdateEgressProxyRuleGroupAttributeRequest {
	s.EgressProxyIpPoolId = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) SetEgressProxyRuleGroupId(v string) *UpdateEgressProxyRuleGroupAttributeRequest {
	s.EgressProxyRuleGroupId = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) SetEgressProxyRuleGroupName(v string) *UpdateEgressProxyRuleGroupAttributeRequest {
	s.EgressProxyRuleGroupName = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) SetForwardPolicy(v *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) *UpdateEgressProxyRuleGroupAttributeRequest {
	s.ForwardPolicy = v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequest) Validate() error {
	if s.ForwardPolicy != nil {
		if err := s.ForwardPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy struct {
	// The list of upstream proxies to be added.
	AddUpstreamProxies []*UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies `json:"AddUpstreamProxies,omitempty" xml:"AddUpstreamProxies,omitempty" type:"Repeated"`
	// Required when ForwardPolicy is specified. Direct indicates direct forwarding and clears all upstream proxy associations. UpstreamProxy indicates forwarding through an upstream proxy. You must specify AddUpstreamProxies or RemoveUpstreamProxies, and at least one upstream proxy must be retained after the update.
	//
	// example:
	//
	// Direct
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The list of upstream proxies to be disassociated.
	RemoveUpstreamProxies []*UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies `json:"RemoveUpstreamProxies,omitempty" xml:"RemoveUpstreamProxies,omitempty" type:"Repeated"`
}

func (s UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) GetAddUpstreamProxies() []*UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies {
	return s.AddUpstreamProxies
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) GetMode() *string {
	return s.Mode
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) GetRemoveUpstreamProxies() []*UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies {
	return s.RemoveUpstreamProxies
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) SetAddUpstreamProxies(v []*UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies) *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy {
	s.AddUpstreamProxies = v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) SetMode(v string) *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy {
	s.Mode = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) SetRemoveUpstreamProxies(v []*UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies) *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy {
	s.RemoveUpstreamProxies = v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicy) Validate() error {
	if s.AddUpstreamProxies != nil {
		for _, item := range s.AddUpstreamProxies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RemoveUpstreamProxies != nil {
		for _, item := range s.RemoveUpstreamProxies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies struct {
	// The ID of the upstream proxy. This ID is required for each list item when AddUpstreamProxies is specified.
	//
	// example:
	//
	// epus-bp1ab2cd3ef4gh****
	EgressProxyUpstreamId *string `json:"EgressProxyUpstreamId,omitempty" xml:"EgressProxyUpstreamId,omitempty"`
}

func (s UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies) GetEgressProxyUpstreamId() *string {
	return s.EgressProxyUpstreamId
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies) SetEgressProxyUpstreamId(v string) *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies {
	s.EgressProxyUpstreamId = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyAddUpstreamProxies) Validate() error {
	return dara.Validate(s)
}

type UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies struct {
	// The ID of the upstream proxy. This ID is required for each list item when RemoveUpstreamProxies is specified.
	//
	// example:
	//
	// epus-bp1ab2cd3ef4gh****
	EgressProxyUpstreamId *string `json:"EgressProxyUpstreamId,omitempty" xml:"EgressProxyUpstreamId,omitempty"`
}

func (s UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies) GetEgressProxyUpstreamId() *string {
	return s.EgressProxyUpstreamId
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies) SetEgressProxyUpstreamId(v string) *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies {
	s.EgressProxyUpstreamId = &v
	return s
}

func (s *UpdateEgressProxyRuleGroupAttributeRequestForwardPolicyRemoveUpstreamProxies) Validate() error {
	return dara.Validate(s)
}
