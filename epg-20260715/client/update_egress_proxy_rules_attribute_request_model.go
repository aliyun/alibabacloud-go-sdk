// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEgressProxyRulesAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateEgressProxyRulesAttributeRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateEgressProxyRulesAttributeRequest
	GetDryRun() *bool
	SetEgressProxyRuleGroupId(v string) *UpdateEgressProxyRulesAttributeRequest
	GetEgressProxyRuleGroupId() *string
	SetEgressProxyRules(v []*UpdateEgressProxyRulesAttributeRequestEgressProxyRules) *UpdateEgressProxyRulesAttributeRequest
	GetEgressProxyRules() []*UpdateEgressProxyRulesAttributeRequestEgressProxyRules
}

type UpdateEgressProxyRulesAttributeRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The ClientToken parameter can contain only ASCII characters.
	//
	// > Note If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request is different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform only a dry run on the request. Valid values:
	//
	// - **true**: performs a dry run and does not update the rules. The system checks whether required parameters are specified, the request format is valid, and the service limits are met. If the request fails the dry run, an error message is returned. If the request passes the dry run, the DryRunOperation error code is returned.
	//
	// - **false*	- (default): performs a normal request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the egress rule group.
	//
	// This parameter is required.
	//
	// example:
	//
	// eprg-gw80bb6a95380edb****
	EgressProxyRuleGroupId *string `json:"EgressProxyRuleGroupId,omitempty" xml:"EgressProxyRuleGroupId,omitempty"`
	// The list of egress proxy rules.
	//
	// This parameter is required.
	EgressProxyRules []*UpdateEgressProxyRulesAttributeRequestEgressProxyRules `json:"EgressProxyRules,omitempty" xml:"EgressProxyRules,omitempty" type:"Repeated"`
}

func (s UpdateEgressProxyRulesAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyRulesAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyRulesAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateEgressProxyRulesAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateEgressProxyRulesAttributeRequest) GetEgressProxyRuleGroupId() *string {
	return s.EgressProxyRuleGroupId
}

func (s *UpdateEgressProxyRulesAttributeRequest) GetEgressProxyRules() []*UpdateEgressProxyRulesAttributeRequestEgressProxyRules {
	return s.EgressProxyRules
}

func (s *UpdateEgressProxyRulesAttributeRequest) SetClientToken(v string) *UpdateEgressProxyRulesAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequest) SetDryRun(v bool) *UpdateEgressProxyRulesAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequest) SetEgressProxyRuleGroupId(v string) *UpdateEgressProxyRulesAttributeRequest {
	s.EgressProxyRuleGroupId = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequest) SetEgressProxyRules(v []*UpdateEgressProxyRulesAttributeRequestEgressProxyRules) *UpdateEgressProxyRulesAttributeRequest {
	s.EgressProxyRules = v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequest) Validate() error {
	if s.EgressProxyRules != nil {
		for _, item := range s.EgressProxyRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateEgressProxyRulesAttributeRequestEgressProxyRules struct {
	// The action to perform on the matched traffic after the rule is hit. Valid values:
	//
	// - **Allow**: allows the traffic that matches the rule.
	//
	// - **Deny**: blocks the traffic that matches the rule.
	//
	// example:
	//
	// Allow
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// The list of match conditions added to the rule. Each condition consists of a condition key (ConditionKey), an operator (ConditionOperator), and condition values (ConditionValues).
	AddConditions []*UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions `json:"AddConditions,omitempty" xml:"AddConditions,omitempty" type:"Repeated"`
	// The description of the egress proxy rule.
	//
	// The description must be 2 to 256 characters in length. It can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.), and underscores (_).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the egress proxy rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// epr-gw80bb6a91dbb775****
	EgressProxyRuleId *string `json:"EgressProxyRuleId,omitempty" xml:"EgressProxyRuleId,omitempty"`
	// The name of the egress proxy rule. The name must be 2 to 128 characters in length. It must start with a letter or a Chinese character and can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyRuleName *string `json:"EgressProxyRuleName,omitempty" xml:"EgressProxyRuleName,omitempty"`
	// The priority of the egress proxy rule within its phase. Valid values: 1 to 1000. A smaller value indicates a higher priority. Rule priorities must be unique within the same phase of a rule group.
	//
	// example:
	//
	// 10
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The list of match conditions removed from the rule. Each condition consists of a condition key (ConditionKey), an operator (ConditionOperator), and condition values (ConditionValues).
	RemoveConditions []*UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions `json:"RemoveConditions,omitempty" xml:"RemoveConditions,omitempty" type:"Repeated"`
}

func (s UpdateEgressProxyRulesAttributeRequestEgressProxyRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyRulesAttributeRequestEgressProxyRules) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) GetAction() *string {
	return s.Action
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) GetAddConditions() []*UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions {
	return s.AddConditions
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) GetDescription() *string {
	return s.Description
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) GetEgressProxyRuleId() *string {
	return s.EgressProxyRuleId
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) GetEgressProxyRuleName() *string {
	return s.EgressProxyRuleName
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) GetPriority() *int32 {
	return s.Priority
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) GetRemoveConditions() []*UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions {
	return s.RemoveConditions
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) SetAction(v string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRules {
	s.Action = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) SetAddConditions(v []*UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) *UpdateEgressProxyRulesAttributeRequestEgressProxyRules {
	s.AddConditions = v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) SetDescription(v string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRules {
	s.Description = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) SetEgressProxyRuleId(v string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRules {
	s.EgressProxyRuleId = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) SetEgressProxyRuleName(v string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRules {
	s.EgressProxyRuleName = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) SetPriority(v int32) *UpdateEgressProxyRulesAttributeRequestEgressProxyRules {
	s.Priority = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) SetRemoveConditions(v []*UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) *UpdateEgressProxyRulesAttributeRequestEgressProxyRules {
	s.RemoveConditions = v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRules) Validate() error {
	if s.AddConditions != nil {
		for _, item := range s.AddConditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RemoveConditions != nil {
		for _, item := range s.RemoveConditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions struct {
	// The key of the match condition. The value must match the effective phase of the rule and be used with the corresponding category of operator. Valid values:
	//
	// - **request:SourceIp**: the source IP address of the request. Used with IP address operators. Supported in the PreDns and PreRequest phases.
	//
	// - **request:DestinationDomain**: the destination domain name of the request. Used with string operators. Supported in the PreDns and PreRequest phases.
	//
	// - **request:Http:Uri**: the URI of the HTTP request. Used with string operators. Supported in the PreRequest phase.
	//
	// - **request:Http:Method**: the HTTP request method. Used with string operators. Supported in the PreRequest phase.
	//
	// - **request:Http:UserAgent**: the User-Agent of the HTTP request. Used with string operators. Supported in the PreRequest phase.
	//
	// - **request:Http:ContentType**: the Content-Type of the HTTP request. Used with string operators. Supported in the PreRequest phase.
	//
	// - **request:Http:Header**: the HTTP request header. Used with string operators. Supported in the PreRequest phase. When used, append the header name to the key in the format of request:Http:Header/<HeaderName>.
	//
	// - **request:Protocol**: the request protocol. Used with string operators. Supported in the PreRequest phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// request:DestinationDomain
	ConditionKey *string `json:"ConditionKey,omitempty" xml:"ConditionKey,omitempty"`
	// The operator of the match condition. Must be used with a condition key. Valid values:
	//
	// - **StringEquals**: exact string match.
	//
	// - **StringNotEquals**: string not equal.
	//
	// - **StringEqualsIgnoreCase**: case-insensitive exact string match.
	//
	// - **StringNotEqualsIgnoreCase**: case-insensitive string not equal.
	//
	// - **StringPrefixMatch**: string prefix match.
	//
	// - **StringPrefixMatchIgnoreCase**: case-insensitive string prefix match.
	//
	// - **StringPrefixNotMatch**: string prefix not match.
	//
	// - **StringPrefixNotMatchIgnoreCase**: case-insensitive string prefix not match.
	//
	// - **StringSuffixMatch**: string suffix match.
	//
	// - **StringSuffixMatchIgnoreCase**: case-insensitive string suffix match.
	//
	// - **StringSuffixNotMatch**: string suffix not match.
	//
	// - **StringSuffixNotMatchIgnoreCase**: case-insensitive string suffix not match.
	//
	// - **StringRegexMatch**: string regular expression match.
	//
	// - **StringRegexNotMatch**: string regular expression not match.
	//
	// - **StringWildcardMatch**: string wildcard match.
	//
	// - **StringWildcardMatchIgnoreCase**: case-insensitive string wildcard match.
	//
	// - **StringWildcardNotMatch**: string wildcard not match.
	//
	// - **StringWildcardNotMatchIgnoreCase**: case-insensitive string wildcard not match.
	//
	// - **IpAddress**: the source IP address belongs to the specified IP address or CIDR block.
	//
	// - **NotIpAddress**: the source IP address does not belong to the specified IP address or CIDR block.
	//
	// This parameter is required.
	//
	// example:
	//
	// StringEquals
	ConditionOperator *string `json:"ConditionOperator,omitempty" xml:"ConditionOperator,omitempty"`
	// The list of condition values.
	//
	// This parameter is required.
	ConditionValues []*string `json:"ConditionValues,omitempty" xml:"ConditionValues,omitempty" type:"Repeated"`
}

func (s UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) GetConditionKey() *string {
	return s.ConditionKey
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) GetConditionOperator() *string {
	return s.ConditionOperator
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) GetConditionValues() []*string {
	return s.ConditionValues
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) SetConditionKey(v string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions {
	s.ConditionKey = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) SetConditionOperator(v string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions {
	s.ConditionOperator = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) SetConditionValues(v []*string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions {
	s.ConditionValues = v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesAddConditions) Validate() error {
	return dara.Validate(s)
}

type UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions struct {
	// The key of the match condition. The value must match the effective phase of the rule and be used with the corresponding category of operator. Valid values:
	//
	// - **request:SourceIp**: the source IP address of the request. Used with IP address operators. Supported in the PreDns and PreRequest phases.
	//
	// - **request:DestinationDomain**: the destination domain name of the request. Used with string operators. Supported in the PreDns and PreRequest phases.
	//
	// - **request:Http:Uri**: the URI of the HTTP request. Used with string operators. Supported in the PreRequest phase.
	//
	// - **request:Http:Method**: the HTTP request method. Used with string operators. Supported in the PreRequest phase.
	//
	// - **request:Http:UserAgent**: the User-Agent of the HTTP request. Used with string operators. Supported in the PreRequest phase.
	//
	// - **request:Http:ContentType**: the Content-Type of the HTTP request. Used with string operators. Supported in the PreRequest phase.
	//
	// - **request:Http:Header**: the HTTP request header. Used with string operators. Supported in the PreRequest phase. When used, append the header name to the key in the format of request:Http:Header/<HeaderName>.
	//
	// - **request:Protocol**: the request protocol. Used with string operators. Supported in the PreRequest phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// request:DestinationDomain
	ConditionKey *string `json:"ConditionKey,omitempty" xml:"ConditionKey,omitempty"`
	// The operator of the match condition. Must be used with a condition key. Valid values:
	//
	// - **StringEquals**: exact string match.
	//
	// - **StringNotEquals**: string not equal.
	//
	// - **StringEqualsIgnoreCase**: case-insensitive exact string match.
	//
	// - **StringNotEqualsIgnoreCase**: case-insensitive string not equal.
	//
	// - **StringPrefixMatch**: string prefix match.
	//
	// - **StringPrefixMatchIgnoreCase**: case-insensitive string prefix match.
	//
	// - **StringPrefixNotMatch**: string prefix not match.
	//
	// - **StringPrefixNotMatchIgnoreCase**: case-insensitive string prefix not match.
	//
	// - **StringSuffixMatch**: string suffix match.
	//
	// - **StringSuffixMatchIgnoreCase**: case-insensitive string suffix match.
	//
	// - **StringSuffixNotMatch**: string suffix not match.
	//
	// - **StringSuffixNotMatchIgnoreCase**: case-insensitive string suffix not match.
	//
	// - **StringRegexMatch**: string regular expression match.
	//
	// - **StringRegexNotMatch**: string regular expression not match.
	//
	// - **StringWildcardMatch**: string wildcard match.
	//
	// - **StringWildcardMatchIgnoreCase**: case-insensitive string wildcard match.
	//
	// - **StringWildcardNotMatch**: string wildcard not match.
	//
	// - **StringWildcardNotMatchIgnoreCase**: case-insensitive string wildcard not match.
	//
	// - **IpAddress**: the source IP address belongs to the specified IP address or CIDR block.
	//
	// - **NotIpAddress**: the source IP address does not belong to the specified IP address or CIDR block.
	//
	// This parameter is required.
	//
	// example:
	//
	// StringEquals
	ConditionOperator *string `json:"ConditionOperator,omitempty" xml:"ConditionOperator,omitempty"`
	// The list of condition values.
	//
	// This parameter is required.
	ConditionValues []*string `json:"ConditionValues,omitempty" xml:"ConditionValues,omitempty" type:"Repeated"`
}

func (s UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) GetConditionKey() *string {
	return s.ConditionKey
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) GetConditionOperator() *string {
	return s.ConditionOperator
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) GetConditionValues() []*string {
	return s.ConditionValues
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) SetConditionKey(v string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions {
	s.ConditionKey = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) SetConditionOperator(v string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions {
	s.ConditionOperator = &v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) SetConditionValues(v []*string) *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions {
	s.ConditionValues = v
	return s
}

func (s *UpdateEgressProxyRulesAttributeRequestEgressProxyRulesRemoveConditions) Validate() error {
	return dara.Validate(s)
}
