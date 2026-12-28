// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTlsInspectRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCaCertId(v string) *CreateTlsInspectRuleRequest
	GetCaCertId() *string
	SetCertVerifyMode(v string) *CreateTlsInspectRuleRequest
	GetCertVerifyMode() *string
	SetDomainMatchMode(v string) *CreateTlsInspectRuleRequest
	GetDomainMatchMode() *string
	SetDomains(v []*string) *CreateTlsInspectRuleRequest
	GetDomains() []*string
	SetEchAction(v string) *CreateTlsInspectRuleRequest
	GetEchAction() *string
	SetExcludeBuiltInDomains(v bool) *CreateTlsInspectRuleRequest
	GetExcludeBuiltInDomains() *bool
	SetHandshakeFailBypassTtl(v string) *CreateTlsInspectRuleRequest
	GetHandshakeFailBypassTtl() *string
	SetHandshakeFailPolicy(v string) *CreateTlsInspectRuleRequest
	GetHandshakeFailPolicy() *string
	SetInspectMode(v string) *CreateTlsInspectRuleRequest
	GetInspectMode() *string
	SetSniVerifyMode(v string) *CreateTlsInspectRuleRequest
	GetSniVerifyMode() *string
	SetTlsInspectRuleDescription(v string) *CreateTlsInspectRuleRequest
	GetTlsInspectRuleDescription() *string
	SetTlsInspectRuleName(v string) *CreateTlsInspectRuleRequest
	GetTlsInspectRuleName() *string
}

type CreateTlsInspectRuleRequest struct {
	// The ID of the CA certificate.
	//
	// > You can call the ListTlsInspectCACertificates operation to query existing PCA certificates. If you do not have a PCA certificate, you can purchase one from Certificate Management Service.
	//
	// example:
	//
	// C3E91391-16CD-1BFC-A133-******D429
	CaCertId *string `json:"CaCertId,omitempty" xml:"CaCertId,omitempty"`
	// The verification mode for the server certificate. Valid values: enable (enables verification) and disable (disables verification). Default value: disable. If SniVerifyMode is set to strict, this parameter must be set to enable.
	//
	// example:
	//
	// enable
	CertVerifyMode *string `json:"CertVerifyMode,omitempty" xml:"CertVerifyMode,omitempty"`
	// The matching mode for Domains. Valid values: exclusion (excludes the domain names in the list and performs TLS offloading only for the remaining domain names) and inclusion (performs TLS offloading only for the domain names in the list). Default value: exclusion. An empty list does not exclude any custom domain names in exclusion mode and does not offload any domain names in inclusion mode. Built-in excluded domain names are controlled by ExcludeBuiltInDomains.
	//
	// example:
	//
	// exclusion
	DomainMatchMode *string `json:"DomainMatchMode,omitempty" xml:"DomainMatchMode,omitempty"`
	// The list of custom domain names for TLS inspection. The domain names are included or excluded based on DomainMatchMode. Default value: an empty list. You can specify up to 1,000 domain names. Exact duplicates are not allowed. Regular domain names, wildcard domain names prefixed with *., and a single 	- to match all domain names are supported.
	Domains []*string `json:"Domains,omitempty" xml:"Domains,omitempty" type:"Repeated"`
	// The action that the policy takes on TLS connections that use Encrypted Client Hello (ECH). Valid values:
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
	// Specifies whether to add built-in domain names to the TLS offloading exclusion list. Valid values: true (excludes built-in domain names) and false (does not automatically exclude built-in domain names). Default value: true. This parameter takes effect only when DomainMatchMode is set to exclusion.
	ExcludeBuiltInDomains *bool `json:"ExcludeBuiltInDomains,omitempty" xml:"ExcludeBuiltInDomains,omitempty"`
	// The bypass validity period after a TLS handshake failure. Unit: seconds. Valid values: 0 to 3153600000. Default value: 0. If HandshakeFailPolicy is set to businessFirst, this value must be greater than 0.
	//
	// example:
	//
	// 3600
	HandshakeFailBypassTtl *string `json:"HandshakeFailBypassTtl,omitempty" xml:"HandshakeFailBypassTtl,omitempty"`
	// The processing policy after a TLS handshake failure. Valid values: securityFirst (prioritizes security and disconnects the session) and businessFirst (prioritizes business and does not perform TLS offloading for subsequent requests within the bypass validity period). Default value: securityFirst. If this parameter is set to businessFirst, HandshakeFailBypassTtl must be greater than 0.
	//
	// example:
	//
	// businessFirst
	HandshakeFailPolicy *string `json:"HandshakeFailPolicy,omitempty" xml:"HandshakeFailPolicy,omitempty"`
	// The TLS inspection pattern. Valid values:
	//
	// - **offload**: TLS uninstall and decryption inspection (default).
	//
	// - **certOnly**: Inspects only certificates without decrypting service traffic.
	//
	// example:
	//
	// offload
	InspectMode *string `json:"InspectMode,omitempty" xml:"InspectMode,omitempty"`
	// The consistency verification mode between the SNI and the server certificate. Valid values: disable (disables verification), enable (returns the SAN information in the certificate to the client when they are inconsistent), and strict (disconnects the session when they are inconsistent). Default value: disable. If this parameter is set to strict, CertVerifyMode must be set to enable.
	//
	// example:
	//
	// strict
	SniVerifyMode *string `json:"SniVerifyMode,omitempty" xml:"SniVerifyMode,omitempty"`
	// The description of the policy. The description can be up to 256 bytes in length.
	//
	// example:
	//
	// Description1
	TlsInspectRuleDescription *string `json:"TlsInspectRuleDescription,omitempty" xml:"TlsInspectRuleDescription,omitempty"`
	// Policy Name of the policy. Policy Name can be up to 256 bytes in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Policy1
	TlsInspectRuleName *string `json:"TlsInspectRuleName,omitempty" xml:"TlsInspectRuleName,omitempty"`
}

func (s CreateTlsInspectRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateTlsInspectRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateTlsInspectRuleRequest) GetCaCertId() *string {
	return s.CaCertId
}

func (s *CreateTlsInspectRuleRequest) GetCertVerifyMode() *string {
	return s.CertVerifyMode
}

func (s *CreateTlsInspectRuleRequest) GetDomainMatchMode() *string {
	return s.DomainMatchMode
}

func (s *CreateTlsInspectRuleRequest) GetDomains() []*string {
	return s.Domains
}

func (s *CreateTlsInspectRuleRequest) GetEchAction() *string {
	return s.EchAction
}

func (s *CreateTlsInspectRuleRequest) GetExcludeBuiltInDomains() *bool {
	return s.ExcludeBuiltInDomains
}

func (s *CreateTlsInspectRuleRequest) GetHandshakeFailBypassTtl() *string {
	return s.HandshakeFailBypassTtl
}

func (s *CreateTlsInspectRuleRequest) GetHandshakeFailPolicy() *string {
	return s.HandshakeFailPolicy
}

func (s *CreateTlsInspectRuleRequest) GetInspectMode() *string {
	return s.InspectMode
}

func (s *CreateTlsInspectRuleRequest) GetSniVerifyMode() *string {
	return s.SniVerifyMode
}

func (s *CreateTlsInspectRuleRequest) GetTlsInspectRuleDescription() *string {
	return s.TlsInspectRuleDescription
}

func (s *CreateTlsInspectRuleRequest) GetTlsInspectRuleName() *string {
	return s.TlsInspectRuleName
}

func (s *CreateTlsInspectRuleRequest) SetCaCertId(v string) *CreateTlsInspectRuleRequest {
	s.CaCertId = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetCertVerifyMode(v string) *CreateTlsInspectRuleRequest {
	s.CertVerifyMode = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetDomainMatchMode(v string) *CreateTlsInspectRuleRequest {
	s.DomainMatchMode = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetDomains(v []*string) *CreateTlsInspectRuleRequest {
	s.Domains = v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetEchAction(v string) *CreateTlsInspectRuleRequest {
	s.EchAction = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetExcludeBuiltInDomains(v bool) *CreateTlsInspectRuleRequest {
	s.ExcludeBuiltInDomains = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetHandshakeFailBypassTtl(v string) *CreateTlsInspectRuleRequest {
	s.HandshakeFailBypassTtl = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetHandshakeFailPolicy(v string) *CreateTlsInspectRuleRequest {
	s.HandshakeFailPolicy = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetInspectMode(v string) *CreateTlsInspectRuleRequest {
	s.InspectMode = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetSniVerifyMode(v string) *CreateTlsInspectRuleRequest {
	s.SniVerifyMode = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetTlsInspectRuleDescription(v string) *CreateTlsInspectRuleRequest {
	s.TlsInspectRuleDescription = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) SetTlsInspectRuleName(v string) *CreateTlsInspectRuleRequest {
	s.TlsInspectRuleName = &v
	return s
}

func (s *CreateTlsInspectRuleRequest) Validate() error {
	return dara.Validate(s)
}
