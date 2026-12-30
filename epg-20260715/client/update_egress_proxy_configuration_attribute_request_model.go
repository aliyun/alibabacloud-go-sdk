// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEgressProxyConfigurationAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateEgressProxyConfigurationAttributeRequest
	GetClientToken() *string
	SetDefaultRulePhaseActions(v *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) *UpdateEgressProxyConfigurationAttributeRequest
	GetDefaultRulePhaseActions() *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions
	SetDescription(v string) *UpdateEgressProxyConfigurationAttributeRequest
	GetDescription() *string
	SetDryRun(v bool) *UpdateEgressProxyConfigurationAttributeRequest
	GetDryRun() *bool
	SetEgressProxyConfigurationId(v string) *UpdateEgressProxyConfigurationAttributeRequest
	GetEgressProxyConfigurationId() *string
	SetEgressProxyConfigurationName(v string) *UpdateEgressProxyConfigurationAttributeRequest
	GetEgressProxyConfigurationName() *string
	SetEgressProxyRuleGroups(v []*UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) *UpdateEgressProxyConfigurationAttributeRequest
	GetEgressProxyRuleGroups() []*UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups
}

type UpdateEgressProxyConfigurationAttributeRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > Note If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request is different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The default actions to be executed in each effective phase (PreDns, PreRequest, and PostResponse) when traffic does not hit any rules.
	DefaultRulePhaseActions *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions `json:"DefaultRulePhaseActions,omitempty" xml:"DefaultRulePhaseActions,omitempty" type:"Struct"`
	// The description of the egress proxy configuration. The description must be 2 to 256 characters in length, and can contain letters, digits, hyphens (-), forward slashes (/), periods (.), and underscores (_).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - **true**: performs a dry run and does not update the configuration. The system checks whether required parameters are specified, the request format, and service limits. If the request fails the dry run, an error is returned. If the request passes the dry run, the DryRunOperation error code is returned.
	//
	// - **false*	- (default): performs a dry run and sends the request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the egress proxy configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// epc-gw80d16a969933e7****
	EgressProxyConfigurationId *string `json:"EgressProxyConfigurationId,omitempty" xml:"EgressProxyConfigurationId,omitempty"`
	// The name of the egress proxy configuration. The name must be 2 to 128 characters in length, start with a letter or a Chinese character, and can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyConfigurationName *string `json:"EgressProxyConfigurationName,omitempty" xml:"EgressProxyConfigurationName,omitempty"`
	// The list of referenced egress proxy rule groups.
	EgressProxyRuleGroups []*UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups `json:"EgressProxyRuleGroups,omitempty" xml:"EgressProxyRuleGroups,omitempty" type:"Repeated"`
}

func (s UpdateEgressProxyConfigurationAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyConfigurationAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) GetDefaultRulePhaseActions() *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions {
	return s.DefaultRulePhaseActions
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) GetEgressProxyConfigurationId() *string {
	return s.EgressProxyConfigurationId
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) GetEgressProxyConfigurationName() *string {
	return s.EgressProxyConfigurationName
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) GetEgressProxyRuleGroups() []*UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups {
	return s.EgressProxyRuleGroups
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) SetClientToken(v string) *UpdateEgressProxyConfigurationAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) SetDefaultRulePhaseActions(v *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) *UpdateEgressProxyConfigurationAttributeRequest {
	s.DefaultRulePhaseActions = v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) SetDescription(v string) *UpdateEgressProxyConfigurationAttributeRequest {
	s.Description = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) SetDryRun(v bool) *UpdateEgressProxyConfigurationAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) SetEgressProxyConfigurationId(v string) *UpdateEgressProxyConfigurationAttributeRequest {
	s.EgressProxyConfigurationId = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) SetEgressProxyConfigurationName(v string) *UpdateEgressProxyConfigurationAttributeRequest {
	s.EgressProxyConfigurationName = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) SetEgressProxyRuleGroups(v []*UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) *UpdateEgressProxyConfigurationAttributeRequest {
	s.EgressProxyRuleGroups = v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequest) Validate() error {
	if s.DefaultRulePhaseActions != nil {
		if err := s.DefaultRulePhaseActions.Validate(); err != nil {
			return err
		}
	}
	if s.EgressProxyRuleGroups != nil {
		for _, item := range s.EgressProxyRuleGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions struct {
	// The default action to be executed in the PostResponse phase (after the response is returned) when traffic does not hit any rules. This phase supports only the Allow value (default), which allows the traffic.
	//
	// This parameter is required.
	//
	// example:
	//
	// Allow
	PostResponse *string `json:"PostResponse,omitempty" xml:"PostResponse,omitempty"`
	// The default action to be executed in the PreDns phase (before DNS resolution) when traffic does not hit any rules. Valid values:
	//
	// - **Allow**: allows the traffic.
	//
	// - **Deny**: denies the traffic.
	//
	// This parameter is required.
	//
	// example:
	//
	// Allow
	PreDns *string `json:"PreDns,omitempty" xml:"PreDns,omitempty"`
	// The default action to be executed in the PreRequest phase (before request forwarding) when traffic does not hit any rules. Valid values:
	//
	// - **Allow**: allows the traffic.
	//
	// - **Deny**: denies the traffic.
	//
	// This parameter is required.
	//
	// example:
	//
	// Allow
	PreRequest *string `json:"PreRequest,omitempty" xml:"PreRequest,omitempty"`
}

func (s UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) GetPostResponse() *string {
	return s.PostResponse
}

func (s *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) GetPreDns() *string {
	return s.PreDns
}

func (s *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) GetPreRequest() *string {
	return s.PreRequest
}

func (s *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) SetPostResponse(v string) *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions {
	s.PostResponse = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) SetPreDns(v string) *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions {
	s.PreDns = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) SetPreRequest(v string) *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions {
	s.PreRequest = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequestDefaultRulePhaseActions) Validate() error {
	return dara.Validate(s)
}

type UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups struct {
	// The ID of the egress proxy rule group.
	//
	// This parameter is required.
	//
	// example:
	//
	// eprg-gw80bb6a95380edb****
	EgressProxyRuleGroupId *string `json:"EgressProxyRuleGroupId,omitempty" xml:"EgressProxyRuleGroupId,omitempty"`
	// The priority of the egress proxy rule group in the egress proxy configuration. Valid values: 1 to 1000. A smaller value indicates a higher priority.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
}

func (s UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) GetEgressProxyRuleGroupId() *string {
	return s.EgressProxyRuleGroupId
}

func (s *UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) GetPriority() *int32 {
	return s.Priority
}

func (s *UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) SetEgressProxyRuleGroupId(v string) *UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups {
	s.EgressProxyRuleGroupId = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) SetPriority(v int32) *UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups {
	s.Priority = &v
	return s
}

func (s *UpdateEgressProxyConfigurationAttributeRequestEgressProxyRuleGroups) Validate() error {
	return dara.Validate(s)
}
