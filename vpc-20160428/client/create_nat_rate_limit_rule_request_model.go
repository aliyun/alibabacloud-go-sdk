// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNatRateLimitRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBandwidthLimit(v string) *CreateNatRateLimitRuleRequest
	GetBandwidthLimit() *string
	SetClientToken(v string) *CreateNatRateLimitRuleRequest
	GetClientToken() *string
	SetDryRun(v string) *CreateNatRateLimitRuleRequest
	GetDryRun() *string
	SetMatchType(v string) *CreateNatRateLimitRuleRequest
	GetMatchType() *string
	SetNatGatewayId(v string) *CreateNatRateLimitRuleRequest
	GetNatGatewayId() *string
	SetRegionId(v string) *CreateNatRateLimitRuleRequest
	GetRegionId() *string
	SetRuleDescription(v string) *CreateNatRateLimitRuleRequest
	GetRuleDescription() *string
	SetRuleName(v string) *CreateNatRateLimitRuleRequest
	GetRuleName() *string
	SetSourceCIDRs(v []*string) *CreateNatRateLimitRuleRequest
	GetSourceCIDRs() []*string
	SetTunnelIndex(v string) *CreateNatRateLimitRuleRequest
	GetTunnelIndex() *string
}

type CreateNatRateLimitRuleRequest struct {
	// The bandwidth limit. Unit: Mbit/s.
	//
	// example:
	//
	// 500
	BandwidthLimit *string `json:"BandwidthLimit,omitempty" xml:"BandwidthLimit,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that the value is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - **true**: The system performs a dry run on the request without creating the rate limiting rule. The system checks whether the required parameters are specified, and validates the request format and limits. If the request fails the dry run, the corresponding error code is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	//
	// - **false*	- (default): The system sends a normal request. If the request passes the dry run, the rate limiting rule is created.
	//
	// example:
	//
	// false
	DryRun *string `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The source matching type for rate limiting. Valid values:
	//
	// CIDR: CIDR block matching. This is the default value.
	//
	// TUNNEL: tunnel matching. If you set the value to TUNNEL, a corresponding SNAT rule of the TUNNEL type must exist.
	//
	// example:
	//
	// CIDR
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The ID of the NAT gateway to which the rate limiting rule belongs.
	//
	// example:
	//
	// ngw-****
	NatGatewayId *string `json:"NatGatewayId,omitempty" xml:"NatGatewayId,omitempty"`
	// The region ID of the NAT gateway.
	//
	// You can call the DescribeRegions operation to query the region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The description of the rate limiting rule.
	//
	// example:
	//
	// test rule description
	RuleDescription *string `json:"RuleDescription,omitempty" xml:"RuleDescription,omitempty"`
	// The name of the rate limiting rule.
	//
	// example:
	//
	// test-rule
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The list of source CIDR blocks to be rate-limited.
	SourceCIDRs []*string `json:"SourceCIDRs,omitempty" xml:"SourceCIDRs,omitempty" type:"Repeated"`
	// The tunnel index. If MatchType is set to TUNNEL, a corresponding SNAT rule must exist.
	//
	// example:
	//
	// 1
	TunnelIndex *string `json:"TunnelIndex,omitempty" xml:"TunnelIndex,omitempty"`
}

func (s CreateNatRateLimitRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNatRateLimitRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateNatRateLimitRuleRequest) GetBandwidthLimit() *string {
	return s.BandwidthLimit
}

func (s *CreateNatRateLimitRuleRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateNatRateLimitRuleRequest) GetDryRun() *string {
	return s.DryRun
}

func (s *CreateNatRateLimitRuleRequest) GetMatchType() *string {
	return s.MatchType
}

func (s *CreateNatRateLimitRuleRequest) GetNatGatewayId() *string {
	return s.NatGatewayId
}

func (s *CreateNatRateLimitRuleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateNatRateLimitRuleRequest) GetRuleDescription() *string {
	return s.RuleDescription
}

func (s *CreateNatRateLimitRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *CreateNatRateLimitRuleRequest) GetSourceCIDRs() []*string {
	return s.SourceCIDRs
}

func (s *CreateNatRateLimitRuleRequest) GetTunnelIndex() *string {
	return s.TunnelIndex
}

func (s *CreateNatRateLimitRuleRequest) SetBandwidthLimit(v string) *CreateNatRateLimitRuleRequest {
	s.BandwidthLimit = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetClientToken(v string) *CreateNatRateLimitRuleRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetDryRun(v string) *CreateNatRateLimitRuleRequest {
	s.DryRun = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetMatchType(v string) *CreateNatRateLimitRuleRequest {
	s.MatchType = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetNatGatewayId(v string) *CreateNatRateLimitRuleRequest {
	s.NatGatewayId = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetRegionId(v string) *CreateNatRateLimitRuleRequest {
	s.RegionId = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetRuleDescription(v string) *CreateNatRateLimitRuleRequest {
	s.RuleDescription = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetRuleName(v string) *CreateNatRateLimitRuleRequest {
	s.RuleName = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetSourceCIDRs(v []*string) *CreateNatRateLimitRuleRequest {
	s.SourceCIDRs = v
	return s
}

func (s *CreateNatRateLimitRuleRequest) SetTunnelIndex(v string) *CreateNatRateLimitRuleRequest {
	s.TunnelIndex = &v
	return s
}

func (s *CreateNatRateLimitRuleRequest) Validate() error {
	return dara.Validate(s)
}
