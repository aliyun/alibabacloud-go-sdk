// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTlsInspectRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCaCertId(v string) *UpdateTlsInspectRuleRequest
	GetCaCertId() *string
	SetCertVerifyMode(v string) *UpdateTlsInspectRuleRequest
	GetCertVerifyMode() *string
	SetClearDomains(v bool) *UpdateTlsInspectRuleRequest
	GetClearDomains() *bool
	SetDomainMatchMode(v string) *UpdateTlsInspectRuleRequest
	GetDomainMatchMode() *string
	SetDomains(v []*string) *UpdateTlsInspectRuleRequest
	GetDomains() []*string
	SetEchAction(v string) *UpdateTlsInspectRuleRequest
	GetEchAction() *string
	SetExcludeBuiltInDomains(v bool) *UpdateTlsInspectRuleRequest
	GetExcludeBuiltInDomains() *bool
	SetHandshakeFailBypassTtl(v string) *UpdateTlsInspectRuleRequest
	GetHandshakeFailBypassTtl() *string
	SetHandshakeFailPolicy(v string) *UpdateTlsInspectRuleRequest
	GetHandshakeFailPolicy() *string
	SetInspectMode(v string) *UpdateTlsInspectRuleRequest
	GetInspectMode() *string
	SetSniVerifyMode(v string) *UpdateTlsInspectRuleRequest
	GetSniVerifyMode() *string
	SetTlsInspectRuleDescription(v string) *UpdateTlsInspectRuleRequest
	GetTlsInspectRuleDescription() *string
	SetTlsInspectRuleId(v string) *UpdateTlsInspectRuleRequest
	GetTlsInspectRuleId() *string
	SetTlsInspectRuleName(v string) *UpdateTlsInspectRuleRequest
	GetTlsInspectRuleName() *string
	SetTlsInspectRuleStatus(v string) *UpdateTlsInspectRuleRequest
	GetTlsInspectRuleStatus() *string
}

type UpdateTlsInspectRuleRequest struct {
	// The ID of the CA certificate.
	//
	// > You can call the ListTlsInspectCACertificates operation to query existing CA certificates.
	//
	// example:
	//
	// C3E91391-16CD-1BFC-A133-******D429
	CaCertId *string `json:"CaCertId,omitempty" xml:"CaCertId,omitempty"`
	// The server certificate verification mode. Valid values: enable (enables verification) and disable (disables verification). If this parameter is not specified, the original value is retained. If an empty string is explicitly passed, the value is reset to disable. If SniVerifyMode is set to strict, this parameter must be set to enable.
	//
	// example:
	//
	// enable
	CertVerifyMode *string `json:"CertVerifyMode,omitempty" xml:"CertVerifyMode,omitempty"`
	// Specifies whether to clear the custom domain name list. Valid values: true (clears the list) and false (does not actively clear the list, and updates the list based on the Domains parameter). Default value: false. If this parameter is set to true, a non-empty Domains list must not be passed at the same time. This parameter does not modify DomainMatchMode or the built-in domain name exclusion settings.
	ClearDomains *bool `json:"ClearDomains,omitempty" xml:"ClearDomains,omitempty"`
	// The matching mode for Domains. Valid values: exclusion (excludes the domain names in the list and performs TLS offloading only for the remaining domain names) and inclusion (performs TLS offloading only for the domain names in the list). If this parameter is not specified, the original value is retained. If an empty string is explicitly passed, the value is reset to exclusion. An empty list does not exclude any custom domain names in exclusion mode, and does not offload any domain names in inclusion mode.
	//
	// example:
	//
	// exclusion
	DomainMatchMode *string `json:"DomainMatchMode,omitempty" xml:"DomainMatchMode,omitempty"`
	// The list of custom domain names for TLS inspection. The domain names are included or excluded based on DomainMatchMode. If this parameter is not specified, the original list is retained. If an empty list is passed, the list is cleared. A maximum of 1,000 domain names are supported, and exact duplicates are not allowed. If ClearDomains is set to true, a non-empty list must not be passed.
	Domains []*string `json:"Domains,omitempty" xml:"Domains,omitempty" type:"Repeated"`
	// The processing method of the policy for TLS connections that use Encrypted Client Hello (ECH). Valid values:
	//
	// - **block**: Blocks the connection (default).
	//
	// - **bypass**: Allows the connection and skips TLS inspection.
	//
	// When InspectMode is set to offload, the only valid value is block.
	//
	// example:
	//
	// block
	EchAction *string `json:"EchAction,omitempty" xml:"EchAction,omitempty"`
	// Specifies whether to add built-in domain names to the TLS offloading exclusion list. Valid values: true (excludes built-in domain names) and false (does not automatically exclude built-in domain names). If this parameter is not specified, the original value is retained. This parameter takes effect only when DomainMatchMode is set to exclusion.
	ExcludeBuiltInDomains *bool `json:"ExcludeBuiltInDomains,omitempty" xml:"ExcludeBuiltInDomains,omitempty"`
	// The bypass validity period after a TLS handshake failure, in seconds. Valid values: 0 to 3153600000. If this parameter is not specified, the original value is retained. If an empty string is explicitly passed, the value is processed as 0. If HandshakeFailPolicy is set to businessFirst, this value must be greater than 0.
	//
	// example:
	//
	// 3600
	HandshakeFailBypassTtl *string `json:"HandshakeFailBypassTtl,omitempty" xml:"HandshakeFailBypassTtl,omitempty"`
	// The processing policy after a TLS handshake failure. Valid values: securityFirst (prioritizes security and disconnects the session) and businessFirst (prioritizes business and does not perform TLS offloading for subsequent requests within the bypass validity period). If this parameter is not specified, the original value is retained. If an empty string is explicitly passed, the value is reset to securityFirst. If this parameter is set to businessFirst, HandshakeFailBypassTtl must be greater than 0.
	//
	// example:
	//
	// businessFirst
	HandshakeFailPolicy *string `json:"HandshakeFailPolicy,omitempty" xml:"HandshakeFailPolicy,omitempty"`
	// The TLS inspection pattern. Valid values:
	//
	// - **offload**: TLS uninstall and decryption inspection (default).
	//
	// - **certOnly**: Inspects only the certificate and does not decrypt service traffic.
	//
	// example:
	//
	// offload
	InspectMode *string `json:"InspectMode,omitempty" xml:"InspectMode,omitempty"`
	// The consistency verification mode between the Server Name Indication (SNI) and the server certificate. Valid values: disable (disables verification), enable (returns the Subject Alternative Name (SAN) information in the certificate to the client if they are inconsistent), and strict (disconnects the session if they are inconsistent). If this parameter is not specified, the original value is retained. If an empty string is explicitly passed, the value is reset to disable. If this parameter is set to strict, CertVerifyMode must be set to enable.
	//
	// example:
	//
	// strict
	SniVerifyMode *string `json:"SniVerifyMode,omitempty" xml:"SniVerifyMode,omitempty"`
	// The description of the policy. The maximum length is 256 bytes.
	//
	// example:
	//
	// Description1
	TlsInspectRuleDescription *string `json:"TlsInspectRuleDescription,omitempty" xml:"TlsInspectRuleDescription,omitempty"`
	// The ID of the TLS inspection policy.
	//
	// > You can call the ListTlsInspectRules operation to query TLS inspection policies.
	//
	// This parameter is required.
	//
	// example:
	//
	// tir-ed0db721f*****ab262
	TlsInspectRuleId *string `json:"TlsInspectRuleId,omitempty" xml:"TlsInspectRuleId,omitempty"`
	// The Policy Name. The maximum length is 256 bytes.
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

func (s UpdateTlsInspectRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTlsInspectRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateTlsInspectRuleRequest) GetCaCertId() *string {
	return s.CaCertId
}

func (s *UpdateTlsInspectRuleRequest) GetCertVerifyMode() *string {
	return s.CertVerifyMode
}

func (s *UpdateTlsInspectRuleRequest) GetClearDomains() *bool {
	return s.ClearDomains
}

func (s *UpdateTlsInspectRuleRequest) GetDomainMatchMode() *string {
	return s.DomainMatchMode
}

func (s *UpdateTlsInspectRuleRequest) GetDomains() []*string {
	return s.Domains
}

func (s *UpdateTlsInspectRuleRequest) GetEchAction() *string {
	return s.EchAction
}

func (s *UpdateTlsInspectRuleRequest) GetExcludeBuiltInDomains() *bool {
	return s.ExcludeBuiltInDomains
}

func (s *UpdateTlsInspectRuleRequest) GetHandshakeFailBypassTtl() *string {
	return s.HandshakeFailBypassTtl
}

func (s *UpdateTlsInspectRuleRequest) GetHandshakeFailPolicy() *string {
	return s.HandshakeFailPolicy
}

func (s *UpdateTlsInspectRuleRequest) GetInspectMode() *string {
	return s.InspectMode
}

func (s *UpdateTlsInspectRuleRequest) GetSniVerifyMode() *string {
	return s.SniVerifyMode
}

func (s *UpdateTlsInspectRuleRequest) GetTlsInspectRuleDescription() *string {
	return s.TlsInspectRuleDescription
}

func (s *UpdateTlsInspectRuleRequest) GetTlsInspectRuleId() *string {
	return s.TlsInspectRuleId
}

func (s *UpdateTlsInspectRuleRequest) GetTlsInspectRuleName() *string {
	return s.TlsInspectRuleName
}

func (s *UpdateTlsInspectRuleRequest) GetTlsInspectRuleStatus() *string {
	return s.TlsInspectRuleStatus
}

func (s *UpdateTlsInspectRuleRequest) SetCaCertId(v string) *UpdateTlsInspectRuleRequest {
	s.CaCertId = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetCertVerifyMode(v string) *UpdateTlsInspectRuleRequest {
	s.CertVerifyMode = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetClearDomains(v bool) *UpdateTlsInspectRuleRequest {
	s.ClearDomains = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetDomainMatchMode(v string) *UpdateTlsInspectRuleRequest {
	s.DomainMatchMode = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetDomains(v []*string) *UpdateTlsInspectRuleRequest {
	s.Domains = v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetEchAction(v string) *UpdateTlsInspectRuleRequest {
	s.EchAction = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetExcludeBuiltInDomains(v bool) *UpdateTlsInspectRuleRequest {
	s.ExcludeBuiltInDomains = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetHandshakeFailBypassTtl(v string) *UpdateTlsInspectRuleRequest {
	s.HandshakeFailBypassTtl = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetHandshakeFailPolicy(v string) *UpdateTlsInspectRuleRequest {
	s.HandshakeFailPolicy = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetInspectMode(v string) *UpdateTlsInspectRuleRequest {
	s.InspectMode = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetSniVerifyMode(v string) *UpdateTlsInspectRuleRequest {
	s.SniVerifyMode = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetTlsInspectRuleDescription(v string) *UpdateTlsInspectRuleRequest {
	s.TlsInspectRuleDescription = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetTlsInspectRuleId(v string) *UpdateTlsInspectRuleRequest {
	s.TlsInspectRuleId = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetTlsInspectRuleName(v string) *UpdateTlsInspectRuleRequest {
	s.TlsInspectRuleName = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) SetTlsInspectRuleStatus(v string) *UpdateTlsInspectRuleRequest {
	s.TlsInspectRuleStatus = &v
	return s
}

func (s *UpdateTlsInspectRuleRequest) Validate() error {
	return dara.Validate(s)
}
