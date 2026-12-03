// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNatRateLimitRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ListNatRateLimitRulesRequest
	GetClientToken() *string
	SetMaxResults(v int32) *ListNatRateLimitRulesRequest
	GetMaxResults() *int32
	SetNatGatewayId(v string) *ListNatRateLimitRulesRequest
	GetNatGatewayId() *string
	SetNextToken(v string) *ListNatRateLimitRulesRequest
	GetNextToken() *string
	SetOwnerId(v int64) *ListNatRateLimitRulesRequest
	GetOwnerId() *int64
	SetRegionId(v string) *ListNatRateLimitRulesRequest
	GetRegionId() *string
	SetRuleIds(v []*string) *ListNatRateLimitRulesRequest
	GetRuleIds() []*string
	SetRuleName(v string) *ListNatRateLimitRulesRequest
	GetRuleName() *string
	SetSourceCIDR(v string) *ListNatRateLimitRulesRequest
	GetSourceCIDR() *string
}

type ListNatRateLimitRulesRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, but you must make sure that the token is unique among different requests. The token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request may be different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3FF3898
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The number of entries to return on each page. Valid values: **1*	- to **100**. Default value: **20**.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The ID of the NAT gateway.
	//
	// example:
	//
	// ngw-bp1uewa15k4iy5770****
	NatGatewayId *string `json:"NatGatewayId,omitempty" xml:"NatGatewayId,omitempty"`
	// The token that is used for the next query. Valid values:
	//
	// - If this is your first query or no next query is to be sent, ignore this parameter.
	//
	// - If a next query is to be sent, set the value to the **NextToken*	- value returned from the last API call.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a4883
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	OwnerId   *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID of the NAT gateway.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to query the most recent region list.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The IDs of the rate limiting rules to be queried.
	RuleIds []*string `json:"RuleIds,omitempty" xml:"RuleIds,omitempty" type:"Repeated"`
	// The name of the rate limiting rule.
	//
	// example:
	//
	// test-rule
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The source IP address range of the rate limiting rule to be queried.
	//
	// example:
	//
	// 10.1.1.0/24
	SourceCIDR *string `json:"SourceCIDR,omitempty" xml:"SourceCIDR,omitempty"`
}

func (s ListNatRateLimitRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListNatRateLimitRulesRequest) GoString() string {
	return s.String()
}

func (s *ListNatRateLimitRulesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ListNatRateLimitRulesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListNatRateLimitRulesRequest) GetNatGatewayId() *string {
	return s.NatGatewayId
}

func (s *ListNatRateLimitRulesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListNatRateLimitRulesRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ListNatRateLimitRulesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListNatRateLimitRulesRequest) GetRuleIds() []*string {
	return s.RuleIds
}

func (s *ListNatRateLimitRulesRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *ListNatRateLimitRulesRequest) GetSourceCIDR() *string {
	return s.SourceCIDR
}

func (s *ListNatRateLimitRulesRequest) SetClientToken(v string) *ListNatRateLimitRulesRequest {
	s.ClientToken = &v
	return s
}

func (s *ListNatRateLimitRulesRequest) SetMaxResults(v int32) *ListNatRateLimitRulesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListNatRateLimitRulesRequest) SetNatGatewayId(v string) *ListNatRateLimitRulesRequest {
	s.NatGatewayId = &v
	return s
}

func (s *ListNatRateLimitRulesRequest) SetNextToken(v string) *ListNatRateLimitRulesRequest {
	s.NextToken = &v
	return s
}

func (s *ListNatRateLimitRulesRequest) SetOwnerId(v int64) *ListNatRateLimitRulesRequest {
	s.OwnerId = &v
	return s
}

func (s *ListNatRateLimitRulesRequest) SetRegionId(v string) *ListNatRateLimitRulesRequest {
	s.RegionId = &v
	return s
}

func (s *ListNatRateLimitRulesRequest) SetRuleIds(v []*string) *ListNatRateLimitRulesRequest {
	s.RuleIds = v
	return s
}

func (s *ListNatRateLimitRulesRequest) SetRuleName(v string) *ListNatRateLimitRulesRequest {
	s.RuleName = &v
	return s
}

func (s *ListNatRateLimitRulesRequest) SetSourceCIDR(v string) *ListNatRateLimitRulesRequest {
	s.SourceCIDR = &v
	return s
}

func (s *ListNatRateLimitRulesRequest) Validate() error {
	return dara.Validate(s)
}
