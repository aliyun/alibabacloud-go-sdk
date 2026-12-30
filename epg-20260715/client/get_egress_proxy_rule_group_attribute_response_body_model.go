// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEgressProxyRuleGroupAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *GetEgressProxyRuleGroupAttributeResponseBody
	GetCreateTime() *string
	SetDescription(v string) *GetEgressProxyRuleGroupAttributeResponseBody
	GetDescription() *string
	SetEgressProxyIpPoolId(v string) *GetEgressProxyRuleGroupAttributeResponseBody
	GetEgressProxyIpPoolId() *string
	SetEgressProxyRuleGroupId(v string) *GetEgressProxyRuleGroupAttributeResponseBody
	GetEgressProxyRuleGroupId() *string
	SetEgressProxyRuleGroupName(v string) *GetEgressProxyRuleGroupAttributeResponseBody
	GetEgressProxyRuleGroupName() *string
	SetEgressProxyRules(v *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) *GetEgressProxyRuleGroupAttributeResponseBody
	GetEgressProxyRules() *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules
	SetForwardPolicy(v *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) *GetEgressProxyRuleGroupAttributeResponseBody
	GetForwardPolicy() *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy
	SetRequestId(v string) *GetEgressProxyRuleGroupAttributeResponseBody
	GetRequestId() *string
	SetResourceGroupId(v string) *GetEgressProxyRuleGroupAttributeResponseBody
	GetResourceGroupId() *string
	SetStatus(v string) *GetEgressProxyRuleGroupAttributeResponseBody
	GetStatus() *string
	SetTags(v []*GetEgressProxyRuleGroupAttributeResponseBodyTags) *GetEgressProxyRuleGroupAttributeResponseBody
	GetTags() []*GetEgressProxyRuleGroupAttributeResponseBodyTags
}

type GetEgressProxyRuleGroupAttributeResponseBody struct {
	// The time when the egress rule group was created. The time is displayed in UTC in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2025-10-16T15:34:56Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the egress proxy rule group. The description must be 2 to 256 characters in length, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.), and underscores (_).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the egress IP pool associated with the egress proxy rule group.
	//
	// example:
	//
	// eppool-gw80d96a96ca0b00****
	EgressProxyIpPoolId *string `json:"EgressProxyIpPoolId,omitempty" xml:"EgressProxyIpPoolId,omitempty"`
	// The ID of the egress proxy rule group.
	//
	// example:
	//
	// eprg-uf60966a9633667c****
	EgressProxyRuleGroupId *string `json:"EgressProxyRuleGroupId,omitempty" xml:"EgressProxyRuleGroupId,omitempty"`
	// The name of the egress proxy rule group. The name must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyRuleGroupName *string `json:"EgressProxyRuleGroupName,omitempty" xml:"EgressProxyRuleGroupName,omitempty"`
	// The list of egress proxy rules. The rules are grouped by effective phase and sorted by priority in ascending order within the same phase.
	EgressProxyRules *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules `json:"EgressProxyRules,omitempty" xml:"EgressProxyRules,omitempty" type:"Struct"`
	// The forwarding policy. This field is not returned when the forwarding mode is Direct and no upstream proxy is associated.
	ForwardPolicy *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy `json:"ForwardPolicy,omitempty" xml:"ForwardPolicy,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 01A05AB5-5BED-56ED-8EE9-304FBC2F8537
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzvr2nr****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The status of the egress rule group. Valid values:
	//
	// - **Provisioning**: creating
	//
	// - **Available**: available
	//
	// - **Configuring**: changing specifications
	//
	// - **Attaching**: attaching
	//
	// - **Detaching**: detaching
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tags of the egress rule group.
	Tags []*GetEgressProxyRuleGroupAttributeResponseBodyTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetEgressProxyIpPoolId() *string {
	return s.EgressProxyIpPoolId
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetEgressProxyRuleGroupId() *string {
	return s.EgressProxyRuleGroupId
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetEgressProxyRuleGroupName() *string {
	return s.EgressProxyRuleGroupName
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetEgressProxyRules() *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules {
	return s.EgressProxyRules
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetForwardPolicy() *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy {
	return s.ForwardPolicy
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) GetTags() []*GetEgressProxyRuleGroupAttributeResponseBodyTags {
	return s.Tags
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetCreateTime(v string) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetDescription(v string) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.Description = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetEgressProxyIpPoolId(v string) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.EgressProxyIpPoolId = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetEgressProxyRuleGroupId(v string) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.EgressProxyRuleGroupId = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetEgressProxyRuleGroupName(v string) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.EgressProxyRuleGroupName = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetEgressProxyRules(v *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.EgressProxyRules = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetForwardPolicy(v *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.ForwardPolicy = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetRequestId(v string) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetResourceGroupId(v string) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.ResourceGroupId = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetStatus(v string) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.Status = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) SetTags(v []*GetEgressProxyRuleGroupAttributeResponseBodyTags) *GetEgressProxyRuleGroupAttributeResponseBody {
	s.Tags = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBody) Validate() error {
	if s.EgressProxyRules != nil {
		if err := s.EgressProxyRules.Validate(); err != nil {
			return err
		}
	}
	if s.ForwardPolicy != nil {
		if err := s.ForwardPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules struct {
	// The list of rules for the PostResponse stage (after the response is returned).
	PostResponse []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse `json:"PostResponse,omitempty" xml:"PostResponse,omitempty" type:"Repeated"`
	// The list of rules in the PreDns phase (before DNS resolution).
	PreDns []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns `json:"PreDns,omitempty" xml:"PreDns,omitempty" type:"Repeated"`
	// The list of rules in the PreRequest phase (before request forwarding).
	PreRequest []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest `json:"PreRequest,omitempty" xml:"PreRequest,omitempty" type:"Repeated"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) GetPostResponse() []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse {
	return s.PostResponse
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) GetPreDns() []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns {
	return s.PreDns
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) GetPreRequest() []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest {
	return s.PreRequest
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) SetPostResponse(v []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules {
	s.PostResponse = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) SetPreDns(v []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules {
	s.PreDns = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) SetPreRequest(v []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules {
	s.PreRequest = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRules) Validate() error {
	if s.PostResponse != nil {
		for _, item := range s.PostResponse {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PreDns != nil {
		for _, item := range s.PreDns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PreRequest != nil {
		for _, item := range s.PreRequest {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse struct {
	// The action to perform on the matched traffic after the rule is hit. Valid values:
	//
	// - **Allow**: allows the traffic that matches the rule to pass through.
	//
	// - **Deny**: denies the traffic that matches the rule.
	//
	// example:
	//
	// Allow
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// The list of matching conditions for the rule. Each condition consists of a condition key (ConditionKey), an operator (ConditionOperator), and condition values (ConditionValues). The combination of a condition key and an operator must be unique within the same rule.
	Conditions []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions `json:"Conditions,omitempty" xml:"Conditions,omitempty" type:"Repeated"`
	// The time when the egress proxy rule was created. The time is displayed in UTC in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2026-01-15T11:58:34Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the egress proxy rule. The description must be 2 to 256 characters in length, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.), and underscores (_).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the egress proxy rule.
	//
	// example:
	//
	// epr-gw80bb6a91dbb775****
	EgressProxyRuleId *string `json:"EgressProxyRuleId,omitempty" xml:"EgressProxyRuleId,omitempty"`
	// The name of the egress proxy rule. The name must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyRuleName *string `json:"EgressProxyRuleName,omitempty" xml:"EgressProxyRuleName,omitempty"`
	// The priority of the egress proxy rule within its phase. Valid values: 1 to 1000. A smaller value indicates a higher priority. Rule priorities must be unique within the same phase of a rule group.
	//
	// example:
	//
	// 3
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) GetAction() *string {
	return s.Action
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) GetConditions() []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions {
	return s.Conditions
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) GetDescription() *string {
	return s.Description
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) GetEgressProxyRuleId() *string {
	return s.EgressProxyRuleId
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) GetEgressProxyRuleName() *string {
	return s.EgressProxyRuleName
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) GetPriority() *int32 {
	return s.Priority
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) SetAction(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse {
	s.Action = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) SetConditions(v []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse {
	s.Conditions = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) SetCreateTime(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse {
	s.CreateTime = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) SetDescription(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse {
	s.Description = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) SetEgressProxyRuleId(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse {
	s.EgressProxyRuleId = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) SetEgressProxyRuleName(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse {
	s.EgressProxyRuleName = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) SetPriority(v int32) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse {
	s.Priority = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponse) Validate() error {
	if s.Conditions != nil {
		for _, item := range s.Conditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions struct {
	// The key of the matching condition. The value must match the effective phase of the rule and be used with the corresponding category of operator (ConditionOperator). Valid values:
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
	// example:
	//
	// request:DestinationDomain
	ConditionKey *string `json:"ConditionKey,omitempty" xml:"ConditionKey,omitempty"`
	// The operator of the matching condition. Must be used with a condition key (ConditionKey). Valid values:
	//
	// - **StringEquals**: exact string equality.
	//
	// - **StringNotEquals**: string inequality.
	//
	// - **StringEqualsIgnoreCase**: case-insensitive exact string equality.
	//
	// - **StringNotEqualsIgnoreCase**: case-insensitive string inequality.
	//
	// - **StringPrefixMatch**: string prefix match.
	//
	// - **StringPrefixMatchIgnoreCase**: case-insensitive string prefix match.
	//
	// - **StringPrefixNotMatch**: string prefix mismatch.
	//
	// - **StringPrefixNotMatchIgnoreCase**: case-insensitive string prefix mismatch.
	//
	// - **StringSuffixMatch**: string suffix match.
	//
	// - **StringSuffixMatchIgnoreCase**: case-insensitive string suffix match.
	//
	// - **StringSuffixNotMatch**: string suffix mismatch.
	//
	// - **StringSuffixNotMatchIgnoreCase**: case-insensitive string suffix mismatch.
	//
	// - **StringRegexMatch**: string regular expression match.
	//
	// - **StringRegexNotMatch**: string regular expression mismatch.
	//
	// - **StringWildcardMatch**: string wildcard match.
	//
	// - **StringWildcardMatchIgnoreCase**: case-insensitive string wildcard match.
	//
	// - **StringWildcardNotMatch**: string wildcard mismatch.
	//
	// - **StringWildcardNotMatchIgnoreCase**: case-insensitive string wildcard mismatch.
	//
	// - **IpAddress**: the source IP address belongs to the specified IP address or CIDR block.
	//
	// - **NotIpAddress**: the source IP address does not belong to the specified IP address or CIDR block.
	//
	// example:
	//
	// StringEquals
	ConditionOperator *string `json:"ConditionOperator,omitempty" xml:"ConditionOperator,omitempty"`
	// The list of condition values.
	ConditionValues []*string `json:"ConditionValues,omitempty" xml:"ConditionValues,omitempty" type:"Repeated"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) GetConditionKey() *string {
	return s.ConditionKey
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) GetConditionOperator() *string {
	return s.ConditionOperator
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) GetConditionValues() []*string {
	return s.ConditionValues
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) SetConditionKey(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions {
	s.ConditionKey = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) SetConditionOperator(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions {
	s.ConditionOperator = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) SetConditionValues(v []*string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions {
	s.ConditionValues = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPostResponseConditions) Validate() error {
	return dara.Validate(s)
}

type GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns struct {
	// The action to perform on the matched traffic after the rule is hit. Valid values:
	//
	// - **Allow**: allows the traffic that matches the rule to pass through.
	//
	// - **Deny**: denies the traffic that matches the rule.
	//
	// example:
	//
	// Allow
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// The list of matching conditions for the rule. Each condition consists of a condition key (ConditionKey), an operator (ConditionOperator), and condition values (ConditionValues). The combination of a condition key and an operator must be unique within the same rule.
	Conditions []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions `json:"Conditions,omitempty" xml:"Conditions,omitempty" type:"Repeated"`
	// The time when the egress proxy rule was created. The time is displayed in UTC in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2024-08-19T03:34:29Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the egress proxy rule. The description must be 2 to 256 characters in length, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.), and underscores (_).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the egress proxy rule.
	//
	// example:
	//
	// epr-gw80bb6a91dbb775****
	EgressProxyRuleId *string `json:"EgressProxyRuleId,omitempty" xml:"EgressProxyRuleId,omitempty"`
	// The name of the egress proxy rule. The name must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyRuleName *string `json:"EgressProxyRuleName,omitempty" xml:"EgressProxyRuleName,omitempty"`
	// The priority of the egress proxy rule within its phase. Valid values: 1 to 1000. A smaller value indicates a higher priority. Rule priorities must be unique within the same phase of a rule group.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) GetAction() *string {
	return s.Action
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) GetConditions() []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions {
	return s.Conditions
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) GetDescription() *string {
	return s.Description
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) GetEgressProxyRuleId() *string {
	return s.EgressProxyRuleId
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) GetEgressProxyRuleName() *string {
	return s.EgressProxyRuleName
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) GetPriority() *int32 {
	return s.Priority
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) SetAction(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns {
	s.Action = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) SetConditions(v []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns {
	s.Conditions = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) SetCreateTime(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns {
	s.CreateTime = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) SetDescription(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns {
	s.Description = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) SetEgressProxyRuleId(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns {
	s.EgressProxyRuleId = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) SetEgressProxyRuleName(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns {
	s.EgressProxyRuleName = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) SetPriority(v int32) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns {
	s.Priority = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDns) Validate() error {
	if s.Conditions != nil {
		for _, item := range s.Conditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions struct {
	// The key of the matching condition. The value must match the effective phase of the rule and be used with the corresponding category of operator (ConditionOperator). Valid values:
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
	// example:
	//
	// request:DestinationDomain
	ConditionKey *string `json:"ConditionKey,omitempty" xml:"ConditionKey,omitempty"`
	// The operator of the matching condition. Must be used with a condition key (ConditionKey). Valid values:
	//
	// - **StringEquals**: exact string equality.
	//
	// - **StringNotEquals**: string inequality.
	//
	// - **StringEqualsIgnoreCase**: case-insensitive exact string equality.
	//
	// - **StringNotEqualsIgnoreCase**: case-insensitive string inequality.
	//
	// - **StringPrefixMatch**: string prefix match.
	//
	// - **StringPrefixMatchIgnoreCase**: case-insensitive string prefix match.
	//
	// - **StringPrefixNotMatch**: string prefix mismatch.
	//
	// - **StringPrefixNotMatchIgnoreCase**: case-insensitive string prefix mismatch.
	//
	// - **StringSuffixMatch**: string suffix match.
	//
	// - **StringSuffixMatchIgnoreCase**: case-insensitive string suffix match.
	//
	// - **StringSuffixNotMatch**: string suffix mismatch.
	//
	// - **StringSuffixNotMatchIgnoreCase**: case-insensitive string suffix mismatch.
	//
	// - **StringRegexMatch**: string regular expression match.
	//
	// - **StringRegexNotMatch**: string regular expression mismatch.
	//
	// - **StringWildcardMatch**: string wildcard match.
	//
	// - **StringWildcardMatchIgnoreCase**: case-insensitive string wildcard match.
	//
	// - **StringWildcardNotMatch**: string wildcard mismatch.
	//
	// - **StringWildcardNotMatchIgnoreCase**: case-insensitive string wildcard mismatch.
	//
	// - **IpAddress**: the source IP address belongs to the specified IP address or CIDR block.
	//
	// - **NotIpAddress**: the source IP address does not belong to the specified IP address or CIDR block.
	//
	// example:
	//
	// StringEquals
	ConditionOperator *string `json:"ConditionOperator,omitempty" xml:"ConditionOperator,omitempty"`
	// The list of condition values.
	ConditionValues []*string `json:"ConditionValues,omitempty" xml:"ConditionValues,omitempty" type:"Repeated"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) GetConditionKey() *string {
	return s.ConditionKey
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) GetConditionOperator() *string {
	return s.ConditionOperator
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) GetConditionValues() []*string {
	return s.ConditionValues
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) SetConditionKey(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions {
	s.ConditionKey = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) SetConditionOperator(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions {
	s.ConditionOperator = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) SetConditionValues(v []*string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions {
	s.ConditionValues = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreDnsConditions) Validate() error {
	return dara.Validate(s)
}

type GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest struct {
	// The action to perform on the matched traffic after the rule is hit. Valid values:
	//
	// - **Allow**: allows the traffic that matches the rule to pass through.
	//
	// - **Deny**: denies the traffic that matches the rule.
	//
	// example:
	//
	// Allow
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// The list of matching conditions for the rule. Each condition consists of a condition key (ConditionKey), an operator (ConditionOperator), and condition values (ConditionValues). The combination of a condition key and an operator must be unique within the same rule.
	Conditions []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions `json:"Conditions,omitempty" xml:"Conditions,omitempty" type:"Repeated"`
	// The time when the egress proxy rule was created. The time is displayed in UTC in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2024-12-20T15:58:33Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the egress proxy rule. The description must be 2 to 256 characters in length, and can contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.), and underscores (_).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the egress proxy rule.
	//
	// example:
	//
	// epr-gw80bb6a91dbb775****
	EgressProxyRuleId *string `json:"EgressProxyRuleId,omitempty" xml:"EgressProxyRuleId,omitempty"`
	// The name of the egress proxy rule. The name must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyRuleName *string `json:"EgressProxyRuleName,omitempty" xml:"EgressProxyRuleName,omitempty"`
	// The priority of the egress proxy rule within its phase. Valid values: 1 to 1000. A smaller value indicates a higher priority. Rule priorities must be unique within the same phase of a rule group.
	//
	// example:
	//
	// 2
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) GetAction() *string {
	return s.Action
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) GetConditions() []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions {
	return s.Conditions
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) GetDescription() *string {
	return s.Description
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) GetEgressProxyRuleId() *string {
	return s.EgressProxyRuleId
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) GetEgressProxyRuleName() *string {
	return s.EgressProxyRuleName
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) GetPriority() *int32 {
	return s.Priority
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) SetAction(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest {
	s.Action = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) SetConditions(v []*GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest {
	s.Conditions = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) SetCreateTime(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest {
	s.CreateTime = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) SetDescription(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest {
	s.Description = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) SetEgressProxyRuleId(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest {
	s.EgressProxyRuleId = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) SetEgressProxyRuleName(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest {
	s.EgressProxyRuleName = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) SetPriority(v int32) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest {
	s.Priority = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequest) Validate() error {
	if s.Conditions != nil {
		for _, item := range s.Conditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions struct {
	// The key of the matching condition. The value must match the effective phase of the rule and be used with the corresponding category of operator (ConditionOperator). Valid values:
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
	// example:
	//
	// request:DestinationDomain
	ConditionKey *string `json:"ConditionKey,omitempty" xml:"ConditionKey,omitempty"`
	// The operator of the matching condition. Must be used with a condition key (ConditionKey). Valid values:
	//
	// - **StringEquals**: exact string equality.
	//
	// - **StringNotEquals**: string inequality.
	//
	// - **StringEqualsIgnoreCase**: case-insensitive exact string equality.
	//
	// - **StringNotEqualsIgnoreCase**: case-insensitive string inequality.
	//
	// - **StringPrefixMatch**: string prefix match.
	//
	// - **StringPrefixMatchIgnoreCase**: case-insensitive string prefix match.
	//
	// - **StringPrefixNotMatch**: string prefix mismatch.
	//
	// - **StringPrefixNotMatchIgnoreCase**: case-insensitive string prefix mismatch.
	//
	// - **StringSuffixMatch**: string suffix match.
	//
	// - **StringSuffixMatchIgnoreCase**: case-insensitive string suffix match.
	//
	// - **StringSuffixNotMatch**: string suffix mismatch.
	//
	// - **StringSuffixNotMatchIgnoreCase**: case-insensitive string suffix mismatch.
	//
	// - **StringRegexMatch**: string regular expression match.
	//
	// - **StringRegexNotMatch**: string regular expression mismatch.
	//
	// - **StringWildcardMatch**: string wildcard match.
	//
	// - **StringWildcardMatchIgnoreCase**: case-insensitive string wildcard match.
	//
	// - **StringWildcardNotMatch**: string wildcard mismatch.
	//
	// - **StringWildcardNotMatchIgnoreCase**: case-insensitive string wildcard mismatch.
	//
	// - **IpAddress**: the source IP address belongs to the specified IP address or CIDR block.
	//
	// - **NotIpAddress**: the source IP address does not belong to the specified IP address or CIDR block.
	//
	// example:
	//
	// StringEquals
	ConditionOperator *string `json:"ConditionOperator,omitempty" xml:"ConditionOperator,omitempty"`
	// The list of condition values.
	ConditionValues []*string `json:"ConditionValues,omitempty" xml:"ConditionValues,omitempty" type:"Repeated"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) GetConditionKey() *string {
	return s.ConditionKey
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) GetConditionOperator() *string {
	return s.ConditionOperator
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) GetConditionValues() []*string {
	return s.ConditionValues
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) SetConditionKey(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions {
	s.ConditionKey = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) SetConditionOperator(v string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions {
	s.ConditionOperator = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) SetConditionValues(v []*string) *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions {
	s.ConditionValues = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyEgressProxyRulesPreRequestConditions) Validate() error {
	return dara.Validate(s)
}

type GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy struct {
	// The forwarding mode. Valid values:
	//
	// - Direct: direct forwarding
	//
	// - UpstreamProxy: forwarding through an upstream proxy
	//
	// example:
	//
	// Direct
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The list of associated upstream proxies.
	UpstreamProxies []*GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies `json:"UpstreamProxies,omitempty" xml:"UpstreamProxies,omitempty" type:"Repeated"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) GetMode() *string {
	return s.Mode
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) GetUpstreamProxies() []*GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies {
	return s.UpstreamProxies
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) SetMode(v string) *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy {
	s.Mode = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) SetUpstreamProxies(v []*GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies) *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy {
	s.UpstreamProxies = v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicy) Validate() error {
	if s.UpstreamProxies != nil {
		for _, item := range s.UpstreamProxies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies struct {
	// The ID of the upstream proxy.
	//
	// example:
	//
	// epus-bp1ab2cd3ef4gh****
	EgressProxyUpstreamId *string `json:"EgressProxyUpstreamId,omitempty" xml:"EgressProxyUpstreamId,omitempty"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies) GetEgressProxyUpstreamId() *string {
	return s.EgressProxyUpstreamId
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies) SetEgressProxyUpstreamId(v string) *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies {
	s.EgressProxyUpstreamId = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyForwardPolicyUpstreamProxies) Validate() error {
	return dara.Validate(s)
}

type GetEgressProxyRuleGroupAttributeResponseBodyTags struct {
	// The tag key. The key can be up to 128 characters in length and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// example:
	//
	// testKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The value can be up to 256 characters in length and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// testValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyTags) String() string {
	return dara.Prettify(s)
}

func (s GetEgressProxyRuleGroupAttributeResponseBodyTags) GoString() string {
	return s.String()
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyTags) GetKey() *string {
	return s.Key
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyTags) GetValue() *string {
	return s.Value
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyTags) SetKey(v string) *GetEgressProxyRuleGroupAttributeResponseBodyTags {
	s.Key = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyTags) SetValue(v string) *GetEgressProxyRuleGroupAttributeResponseBodyTags {
	s.Value = &v
	return s
}

func (s *GetEgressProxyRuleGroupAttributeResponseBodyTags) Validate() error {
	return dara.Validate(s)
}
