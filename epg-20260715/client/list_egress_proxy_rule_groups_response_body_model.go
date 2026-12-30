// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEgressProxyRuleGroupsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEgressProxyRuleGroups(v []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) *ListEgressProxyRuleGroupsResponseBody
	GetEgressProxyRuleGroups() []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups
	SetMaxResults(v int32) *ListEgressProxyRuleGroupsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEgressProxyRuleGroupsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEgressProxyRuleGroupsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListEgressProxyRuleGroupsResponseBody
	GetTotalCount() *int32
}

type ListEgressProxyRuleGroupsResponseBody struct {
	// The list of egress proxy rule groups.
	EgressProxyRuleGroups []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups `json:"EgressProxyRuleGroups,omitempty" xml:"EgressProxyRuleGroups,omitempty" type:"Repeated"`
	// The maximum number of entries returned for this request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. Valid values:
	//
	// - If NextToken is empty, no next query is required.
	//
	// - If NextToken has a value, the value is the token used to start the next query.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 01A05AB5-5BED-56ED-8EE9-304FBC2F8537
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of egress proxy rule groups that meet the query conditions.
	//
	// example:
	//
	// 3
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListEgressProxyRuleGroupsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyRuleGroupsResponseBody) GoString() string {
	return s.String()
}

func (s *ListEgressProxyRuleGroupsResponseBody) GetEgressProxyRuleGroups() []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	return s.EgressProxyRuleGroups
}

func (s *ListEgressProxyRuleGroupsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEgressProxyRuleGroupsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEgressProxyRuleGroupsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEgressProxyRuleGroupsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListEgressProxyRuleGroupsResponseBody) SetEgressProxyRuleGroups(v []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) *ListEgressProxyRuleGroupsResponseBody {
	s.EgressProxyRuleGroups = v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBody) SetMaxResults(v int32) *ListEgressProxyRuleGroupsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBody) SetNextToken(v string) *ListEgressProxyRuleGroupsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBody) SetRequestId(v string) *ListEgressProxyRuleGroupsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBody) SetTotalCount(v int32) *ListEgressProxyRuleGroupsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBody) Validate() error {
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

type ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups struct {
	// The time when the egress proxy rule group was created. The time is displayed in UTC in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2026-08-06T03:18:12Z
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
	// eppool-2ze06f6a9a2067ae****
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
	// The forwarding policy. This field is not returned when the forwarding mode is Direct and no upstream proxy is associated.
	ForwardPolicy *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy `json:"ForwardPolicy,omitempty" xml:"ForwardPolicy,omitempty" type:"Struct"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmwj4y6s7***
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The status of the egress proxy rule group. Valid values:
	//
	// - **Provisioning**: being created
	//
	// - **Available**: available
	//
	// - **Configuring**: being modified
	//
	// - **Attaching**: being associated
	//
	// - **Detaching**: being disassociated
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of tags.
	Tags []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GoString() string {
	return s.String()
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetDescription() *string {
	return s.Description
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetEgressProxyIpPoolId() *string {
	return s.EgressProxyIpPoolId
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetEgressProxyRuleGroupId() *string {
	return s.EgressProxyRuleGroupId
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetEgressProxyRuleGroupName() *string {
	return s.EgressProxyRuleGroupName
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetForwardPolicy() *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy {
	return s.ForwardPolicy
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetStatus() *string {
	return s.Status
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) GetTags() []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags {
	return s.Tags
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetCreateTime(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.CreateTime = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetDescription(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.Description = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetEgressProxyIpPoolId(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.EgressProxyIpPoolId = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetEgressProxyRuleGroupId(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.EgressProxyRuleGroupId = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetEgressProxyRuleGroupName(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.EgressProxyRuleGroupName = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetForwardPolicy(v *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.ForwardPolicy = v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetResourceGroupId(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.ResourceGroupId = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetStatus(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.Status = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) SetTags(v []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups {
	s.Tags = v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroups) Validate() error {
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

type ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy struct {
	// The forwarding mode. Valid values: Direct (direct forwarding) and UpstreamProxy (forwarding through an upstream proxy).
	//
	// example:
	//
	// Direct
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The list of associated upstream proxies.
	UpstreamProxies []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies `json:"UpstreamProxies,omitempty" xml:"UpstreamProxies,omitempty" type:"Repeated"`
}

func (s ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy) GoString() string {
	return s.String()
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy) GetMode() *string {
	return s.Mode
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy) GetUpstreamProxies() []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies {
	return s.UpstreamProxies
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy) SetMode(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy {
	s.Mode = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy) SetUpstreamProxies(v []*ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy {
	s.UpstreamProxies = v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicy) Validate() error {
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

type ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies struct {
	// The ID of the upstream proxy.
	//
	// example:
	//
	// epus-bp1ab2cd3ef4gh****
	EgressProxyUpstreamId *string `json:"EgressProxyUpstreamId,omitempty" xml:"EgressProxyUpstreamId,omitempty"`
}

func (s ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies) GoString() string {
	return s.String()
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies) GetEgressProxyUpstreamId() *string {
	return s.EgressProxyUpstreamId
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies) SetEgressProxyUpstreamId(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies {
	s.EgressProxyUpstreamId = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsForwardPolicyUpstreamProxies) Validate() error {
	return dara.Validate(s)
}

type ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags struct {
	// The tag key. The key can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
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

func (s ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags) GoString() string {
	return s.String()
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags) GetKey() *string {
	return s.Key
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags) GetValue() *string {
	return s.Value
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags) SetKey(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags {
	s.Key = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags) SetValue(v string) *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags {
	s.Value = &v
	return s
}

func (s *ListEgressProxyRuleGroupsResponseBodyEgressProxyRuleGroupsTags) Validate() error {
	return dara.Validate(s)
}
