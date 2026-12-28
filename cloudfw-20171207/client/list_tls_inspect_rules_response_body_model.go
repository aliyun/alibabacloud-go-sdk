// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTlsInspectRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ListTlsInspectRulesResponseBody
	GetRequestId() *string
	SetTlsInspectRules(v []*ListTlsInspectRulesResponseBodyTlsInspectRules) *ListTlsInspectRulesResponseBody
	GetTlsInspectRules() []*ListTlsInspectRulesResponseBodyTlsInspectRules
	SetTotalCount(v int64) *ListTlsInspectRulesResponseBody
	GetTotalCount() *int64
}

type ListTlsInspectRulesResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 850A84D6-0DE4-4797-A1E8-******EEB1
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of TLS inspection rules.
	TlsInspectRules []*ListTlsInspectRulesResponseBodyTlsInspectRules `json:"TlsInspectRules,omitempty" xml:"TlsInspectRules,omitempty" type:"Repeated"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListTlsInspectRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTlsInspectRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListTlsInspectRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTlsInspectRulesResponseBody) GetTlsInspectRules() []*ListTlsInspectRulesResponseBodyTlsInspectRules {
	return s.TlsInspectRules
}

func (s *ListTlsInspectRulesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListTlsInspectRulesResponseBody) SetRequestId(v string) *ListTlsInspectRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTlsInspectRulesResponseBody) SetTlsInspectRules(v []*ListTlsInspectRulesResponseBodyTlsInspectRules) *ListTlsInspectRulesResponseBody {
	s.TlsInspectRules = v
	return s
}

func (s *ListTlsInspectRulesResponseBody) SetTotalCount(v int64) *ListTlsInspectRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListTlsInspectRulesResponseBody) Validate() error {
	if s.TlsInspectRules != nil {
		for _, item := range s.TlsInspectRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTlsInspectRulesResponseBodyTlsInspectRules struct {
	// The AliUid of the Cloud Firewall account.
	//
	// example:
	//
	// 1575311******
	AliUid *int64 `json:"AliUid,omitempty" xml:"AliUid,omitempty"`
	// The list of firewall instances associated with the policy.
	AssociationFirewalls []*ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls `json:"AssociationFirewalls,omitempty" xml:"AssociationFirewalls,omitempty" type:"Repeated"`
	// The ID of the CA certificate.
	//
	// example:
	//
	// 4734D988-2312-117D-8856-5*****CAB9
	CaCertId *string `json:"CaCertId,omitempty" xml:"CaCertId,omitempty"`
	// The server certificate verification mode of the policy. Valid values: enable (enables verification) and disable (disables verification).
	//
	// example:
	//
	// enable
	CertVerifyMode *string `json:"CertVerifyMode,omitempty" xml:"CertVerifyMode,omitempty"`
	// The matching mode for the custom domain name list. Valid values: exclusion (excludes the domain names in the list and performs TLS offloading only for the remaining domain names) and inclusion (performs TLS offloading only for the domain names in the list). An empty list does not exclude any custom domain names in exclusion mode, and does not offload any domain names in inclusion mode.
	//
	// example:
	//
	// exclusion
	DomainMatchMode *string `json:"DomainMatchMode,omitempty" xml:"DomainMatchMode,omitempty"`
	// The list of custom domain names configured for the policy. The domain names are included or excluded based on DomainMatchMode. A maximum of 1,000 domain names can be configured. An empty list indicates that no custom domain names are configured.
	Domains []*string `json:"Domains,omitempty" xml:"Domains,omitempty" type:"Repeated"`
	// The handling method of the policy for TLS connections that use Encrypted Client Hello (ECH). Valid values:
	//
	// - **block**: Blocks the connection.
	//
	// - **bypass**: Allows the connection and skips TLS inspection.
	//
	// When InspectMode is set to offload, only block is supported.
	//
	// example:
	//
	// block
	EchAction *string `json:"EchAction,omitempty" xml:"EchAction,omitempty"`
	// Specifies whether to add built-in domain names to the TLS offloading exclusion list. Valid values:
	//
	// - **true**: Excludes built-in domain names.
	//
	// - **false**: Does not automatically exclude built-in domain names.
	//
	// This parameter takes effect only when DomainMatchMode is set to exclusion.
	ExcludeBuiltInDomains *bool `json:"ExcludeBuiltInDomains,omitempty" xml:"ExcludeBuiltInDomains,omitempty"`
	// The bypass validity period after a TLS handshake failure, in seconds. Valid values: 0 to 3153600000. When HandshakeFailPolicy is set to businessFirst, this value must be greater than 0.
	//
	// example:
	//
	// 3600
	HandshakeFailBypassTtl *int64 `json:"HandshakeFailBypassTtl,omitempty" xml:"HandshakeFailBypassTtl,omitempty"`
	// The handling method for TLS handshake failures of the policy. Valid values: securityFirst (prioritizes security and disconnects the session) and businessFirst (prioritizes business and skips TLS offloading for subsequent requests within the bypass validity period).
	//
	// example:
	//
	// businessFirst
	HandshakeFailPolicy *string `json:"HandshakeFailPolicy,omitempty" xml:"HandshakeFailPolicy,omitempty"`
	// The TLS inspection mode. Valid values:
	//
	// - **offload**: TLS offload decryption inspection.
	//
	// - **certOnly**: Certificate inspection only. Service traffic is not decrypted.
	//
	// example:
	//
	// offload
	InspectMode *string `json:"InspectMode,omitempty" xml:"InspectMode,omitempty"`
	// The timestamp when the policy was modified.
	//
	// example:
	//
	// 17550***59
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The firewall product to which the TLS inspection policy belongs. Valid values: cfw (Cloud Firewall) and afw (Agent Firewall).
	//
	// example:
	//
	// cfw
	Product *string `json:"Product,omitempty" xml:"Product,omitempty"`
	// The verification mode for the consistency between the SNI and the server certificate of the policy. Valid values: disable (disables verification), enable (returns the SAN information in the certificate to the client when inconsistent), and strict (disconnects the session when inconsistent). The strict mode requires CertVerifyMode to be set to enable.
	//
	// example:
	//
	// strict
	SniVerifyMode *string `json:"SniVerifyMode,omitempty" xml:"SniVerifyMode,omitempty"`
	// The list of source IP addresses for all TLS inspection scopes under the current policy.
	Source []*string `json:"Source,omitempty" xml:"Source,omitempty" type:"Repeated"`
	// The number of TLS inspection policy specifications consumed by the current policy. This value is the sum of the specifications consumed by each scope in the policy. The number of specifications consumed by a single scope = Number of source addresses (IP addresses) × Number of destination addresses (CIDR blocks) × Number of source port ranges × Number of destination port ranges.
	//
	// example:
	//
	// 1
	SpreadCnt *int64 `json:"SpreadCnt,omitempty" xml:"SpreadCnt,omitempty"`
	// The description of the TLS inspection policy.
	//
	// example:
	//
	// Description1
	TlsInspectRuleDescription *string `json:"TlsInspectRuleDescription,omitempty" xml:"TlsInspectRuleDescription,omitempty"`
	// The ID of the TLS inspection policy.
	//
	// example:
	//
	// tir-ed0db721f9******b262
	TlsInspectRuleId *string `json:"TlsInspectRuleId,omitempty" xml:"TlsInspectRuleId,omitempty"`
	// The Policy Name of the TLS inspection policy.
	//
	// example:
	//
	// Name1
	TlsInspectRuleName *string `json:"TlsInspectRuleName,omitempty" xml:"TlsInspectRuleName,omitempty"`
	// The status of the policy. Valid values:
	//
	// - **enabled**: Enabled.
	//
	// - **disabled**: Disabled.
	//
	// example:
	//
	// enabled
	TlsInspectRuleStatus *string `json:"TlsInspectRuleStatus,omitempty" xml:"TlsInspectRuleStatus,omitempty"`
}

func (s ListTlsInspectRulesResponseBodyTlsInspectRules) String() string {
	return dara.Prettify(s)
}

func (s ListTlsInspectRulesResponseBodyTlsInspectRules) GoString() string {
	return s.String()
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetAliUid() *int64 {
	return s.AliUid
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetAssociationFirewalls() []*ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls {
	return s.AssociationFirewalls
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetCaCertId() *string {
	return s.CaCertId
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetCertVerifyMode() *string {
	return s.CertVerifyMode
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetDomainMatchMode() *string {
	return s.DomainMatchMode
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetDomains() []*string {
	return s.Domains
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetEchAction() *string {
	return s.EchAction
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetExcludeBuiltInDomains() *bool {
	return s.ExcludeBuiltInDomains
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetHandshakeFailBypassTtl() *int64 {
	return s.HandshakeFailBypassTtl
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetHandshakeFailPolicy() *string {
	return s.HandshakeFailPolicy
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetInspectMode() *string {
	return s.InspectMode
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetProduct() *string {
	return s.Product
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetSniVerifyMode() *string {
	return s.SniVerifyMode
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetSource() []*string {
	return s.Source
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetSpreadCnt() *int64 {
	return s.SpreadCnt
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetTlsInspectRuleDescription() *string {
	return s.TlsInspectRuleDescription
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetTlsInspectRuleId() *string {
	return s.TlsInspectRuleId
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetTlsInspectRuleName() *string {
	return s.TlsInspectRuleName
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) GetTlsInspectRuleStatus() *string {
	return s.TlsInspectRuleStatus
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetAliUid(v int64) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.AliUid = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetAssociationFirewalls(v []*ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.AssociationFirewalls = v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetCaCertId(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.CaCertId = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetCertVerifyMode(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.CertVerifyMode = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetDomainMatchMode(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.DomainMatchMode = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetDomains(v []*string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.Domains = v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetEchAction(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.EchAction = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetExcludeBuiltInDomains(v bool) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.ExcludeBuiltInDomains = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetHandshakeFailBypassTtl(v int64) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.HandshakeFailBypassTtl = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetHandshakeFailPolicy(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.HandshakeFailPolicy = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetInspectMode(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.InspectMode = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetModifyTime(v int64) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.ModifyTime = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetProduct(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.Product = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetSniVerifyMode(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.SniVerifyMode = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetSource(v []*string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.Source = v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetSpreadCnt(v int64) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.SpreadCnt = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetTlsInspectRuleDescription(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.TlsInspectRuleDescription = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetTlsInspectRuleId(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.TlsInspectRuleId = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetTlsInspectRuleName(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.TlsInspectRuleName = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) SetTlsInspectRuleStatus(v string) *ListTlsInspectRulesResponseBodyTlsInspectRules {
	s.TlsInspectRuleStatus = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRules) Validate() error {
	if s.AssociationFirewalls != nil {
		for _, item := range s.AssociationFirewalls {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls struct {
	// The ID of the asset. The asset ID is empty for the Internet Border firewall.
	//
	// example:
	//
	// Empty
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The type of the Cloud Firewall. Valid values:
	//
	// - **internet**: the Internet Border firewall.
	//
	// example:
	//
	// internet
	FirewallType *string `json:"FirewallType,omitempty" xml:"FirewallType,omitempty"`
}

func (s ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls) String() string {
	return dara.Prettify(s)
}

func (s ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls) GoString() string {
	return s.String()
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls) GetAssetId() *string {
	return s.AssetId
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls) GetFirewallType() *string {
	return s.FirewallType
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls) SetAssetId(v string) *ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls {
	s.AssetId = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls) SetFirewallType(v string) *ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls {
	s.FirewallType = &v
	return s
}

func (s *ListTlsInspectRulesResponseBodyTlsInspectRulesAssociationFirewalls) Validate() error {
	return dara.Validate(s)
}
