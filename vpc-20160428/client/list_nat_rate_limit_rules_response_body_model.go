// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNatRateLimitRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListNatRateLimitRulesResponseBody
	GetMaxResults() *int32
	SetNatGatewayId(v string) *ListNatRateLimitRulesResponseBody
	GetNatGatewayId() *string
	SetNextToken(v string) *ListNatRateLimitRulesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListNatRateLimitRulesResponseBody
	GetRequestId() *string
	SetRuleInfos(v []*ListNatRateLimitRulesResponseBodyRuleInfos) *ListNatRateLimitRulesResponseBody
	GetRuleInfos() []*ListNatRateLimitRulesResponseBodyRuleInfos
	SetTotalCount(v int32) *ListNatRateLimitRulesResponseBody
	GetTotalCount() *int32
}

type ListNatRateLimitRulesResponseBody struct {
	// The maximum number of entries returned.
	//
	// example:
	//
	// 1
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The instance ID of the NAT gateway.
	//
	// example:
	//
	// ngw-bp1b0lic8uz4r6vf2****
	NatGatewayId *string `json:"NatGatewayId,omitempty" xml:"NatGatewayId,omitempty"`
	// The token that is used for the next query. Valid values:
	//
	// - If **NextToken*	- is empty, no next query is to be sent.
	//
	// - If **NextToken*	- is returned, the value indicates the token that is used for the next query.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 2315DEB7-5E92-423A-91F7-4C1EC9AD97C3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of rate limiting rules.
	RuleInfos []*ListNatRateLimitRulesResponseBodyRuleInfos `json:"RuleInfos,omitempty" xml:"RuleInfos,omitempty" type:"Repeated"`
	// The total number of rate limiting rules returned.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListNatRateLimitRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListNatRateLimitRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListNatRateLimitRulesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListNatRateLimitRulesResponseBody) GetNatGatewayId() *string {
	return s.NatGatewayId
}

func (s *ListNatRateLimitRulesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListNatRateLimitRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListNatRateLimitRulesResponseBody) GetRuleInfos() []*ListNatRateLimitRulesResponseBodyRuleInfos {
	return s.RuleInfos
}

func (s *ListNatRateLimitRulesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListNatRateLimitRulesResponseBody) SetMaxResults(v int32) *ListNatRateLimitRulesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBody) SetNatGatewayId(v string) *ListNatRateLimitRulesResponseBody {
	s.NatGatewayId = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBody) SetNextToken(v string) *ListNatRateLimitRulesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBody) SetRequestId(v string) *ListNatRateLimitRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBody) SetRuleInfos(v []*ListNatRateLimitRulesResponseBodyRuleInfos) *ListNatRateLimitRulesResponseBody {
	s.RuleInfos = v
	return s
}

func (s *ListNatRateLimitRulesResponseBody) SetTotalCount(v int32) *ListNatRateLimitRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBody) Validate() error {
	if s.RuleInfos != nil {
		for _, item := range s.RuleInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListNatRateLimitRulesResponseBodyRuleInfos struct {
	// The bandwidth limit. Unit: Mbit/s.
	//
	// example:
	//
	// 100
	BandwidthLimit *string `json:"BandwidthLimit,omitempty" xml:"BandwidthLimit,omitempty"`
	// The source match type of the rate limiting rule. Valid values:
	//
	// - **CIDR**: CIDR block match (default value).
	//
	// - **TUNNEL**: Tunnel match. If this value is specified, a corresponding SNAT rule of the TUNNEL type must exist.
	//
	// example:
	//
	// CIDR
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The description of the rate limiting rule.
	//
	// example:
	//
	// test
	RuleDescription *string `json:"RuleDescription,omitempty" xml:"RuleDescription,omitempty"`
	// The ID of the rate limiting rule.
	//
	// example:
	//
	// limit-rule-****
	RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The name of the rate limiting rule.
	//
	// example:
	//
	// test-rule
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The source CIDR blocks of the rate limiting rule.
	SourceCIDRs []*string `json:"SourceCIDRs,omitempty" xml:"SourceCIDRs,omitempty" type:"Repeated"`
	// The status of the rate limiting rule. Valid values:
	//
	// - **Created**: Available.
	//
	// - **Deleting**: Being deleted.
	//
	// - **Modifying**: Being modified.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tunnel index. If MatchType is set to TUNNEL, a corresponding SNAT rule must exist.
	//
	// example:
	//
	// 1
	TunnelIndex *string `json:"TunnelIndex,omitempty" xml:"TunnelIndex,omitempty"`
}

func (s ListNatRateLimitRulesResponseBodyRuleInfos) String() string {
	return dara.Prettify(s)
}

func (s ListNatRateLimitRulesResponseBodyRuleInfos) GoString() string {
	return s.String()
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) GetBandwidthLimit() *string {
	return s.BandwidthLimit
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) GetMatchType() *string {
	return s.MatchType
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) GetRuleDescription() *string {
	return s.RuleDescription
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) GetRuleId() *string {
	return s.RuleId
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) GetRuleName() *string {
	return s.RuleName
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) GetSourceCIDRs() []*string {
	return s.SourceCIDRs
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) GetStatus() *string {
	return s.Status
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) GetTunnelIndex() *string {
	return s.TunnelIndex
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) SetBandwidthLimit(v string) *ListNatRateLimitRulesResponseBodyRuleInfos {
	s.BandwidthLimit = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) SetMatchType(v string) *ListNatRateLimitRulesResponseBodyRuleInfos {
	s.MatchType = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) SetRuleDescription(v string) *ListNatRateLimitRulesResponseBodyRuleInfos {
	s.RuleDescription = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) SetRuleId(v string) *ListNatRateLimitRulesResponseBodyRuleInfos {
	s.RuleId = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) SetRuleName(v string) *ListNatRateLimitRulesResponseBodyRuleInfos {
	s.RuleName = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) SetSourceCIDRs(v []*string) *ListNatRateLimitRulesResponseBodyRuleInfos {
	s.SourceCIDRs = v
	return s
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) SetStatus(v string) *ListNatRateLimitRulesResponseBodyRuleInfos {
	s.Status = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) SetTunnelIndex(v string) *ListNatRateLimitRulesResponseBodyRuleInfos {
	s.TunnelIndex = &v
	return s
}

func (s *ListNatRateLimitRulesResponseBodyRuleInfos) Validate() error {
	return dara.Validate(s)
}
