// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateListenerAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCaCertificates(v []*UpdateListenerAttributeRequestCaCertificates) *UpdateListenerAttributeRequest
	GetCaCertificates() []*UpdateListenerAttributeRequestCaCertificates
	SetCaEnabled(v bool) *UpdateListenerAttributeRequest
	GetCaEnabled() *bool
	SetCertificates(v []*UpdateListenerAttributeRequestCertificates) *UpdateListenerAttributeRequest
	GetCertificates() []*UpdateListenerAttributeRequestCertificates
	SetClientToken(v string) *UpdateListenerAttributeRequest
	GetClientToken() *string
	SetConnectTimeout(v int32) *UpdateListenerAttributeRequest
	GetConnectTimeout() *int32
	SetDefaultActions(v []*UpdateListenerAttributeRequestDefaultActions) *UpdateListenerAttributeRequest
	GetDefaultActions() []*UpdateListenerAttributeRequestDefaultActions
	SetDryRun(v bool) *UpdateListenerAttributeRequest
	GetDryRun() *bool
	SetGzipEnabled(v bool) *UpdateListenerAttributeRequest
	GetGzipEnabled() *bool
	SetHttp2Enabled(v bool) *UpdateListenerAttributeRequest
	GetHttp2Enabled() *bool
	SetIdleTimeout(v int32) *UpdateListenerAttributeRequest
	GetIdleTimeout() *int32
	SetListenerDescription(v string) *UpdateListenerAttributeRequest
	GetListenerDescription() *string
	SetListenerId(v string) *UpdateListenerAttributeRequest
	GetListenerId() *string
	SetQuicConfig(v *UpdateListenerAttributeRequestQuicConfig) *UpdateListenerAttributeRequest
	GetQuicConfig() *UpdateListenerAttributeRequestQuicConfig
	SetRequestTimeout(v int32) *UpdateListenerAttributeRequest
	GetRequestTimeout() *int32
	SetSecurityPolicyId(v string) *UpdateListenerAttributeRequest
	GetSecurityPolicyId() *string
	SetXForwardedForConfig(v *UpdateListenerAttributeRequestXForwardedForConfig) *UpdateListenerAttributeRequest
	GetXForwardedForConfig() *UpdateListenerAttributeRequestXForwardedForConfig
}

type UpdateListenerAttributeRequest struct {
	// The list of CA certificates. You can add only one CA certificate.
	CaCertificates []*UpdateListenerAttributeRequestCaCertificates `json:"CaCertificates,omitempty" xml:"CaCertificates,omitempty" type:"Repeated"`
	// Specifies whether to enable mutual authentication. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// false
	CaEnabled *bool `json:"CaEnabled,omitempty" xml:"CaEnabled,omitempty"`
	// The list of certificates.
	Certificates []*UpdateListenerAttributeRequestCertificates `json:"Certificates,omitempty" xml:"Certificates,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate a parameter value on your client to ensure that the value is unique across different requests. The client token supports only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// example:
	//
	// 5
	ConnectTimeout *int32 `json:"ConnectTimeout,omitempty" xml:"ConnectTimeout,omitempty"`
	// The list of default rule actions.
	DefaultActions []*UpdateListenerAttributeRequestDefaultActions `json:"DefaultActions,omitempty" xml:"DefaultActions,omitempty" type:"Repeated"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run without updating the listener configurations. The system checks whether required parameters are specified, the request format is valid, and service limits are met. If the request fails the dry run, an error message is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): performs a dry run and sends the request. If the request passes the dry run, an `HTTP 2xx` status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether to enable Gzip compression to compress specific file types. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// true
	GzipEnabled *bool `json:"GzipEnabled,omitempty" xml:"GzipEnabled,omitempty"`
	// Specifies whether to enable HTTP/2. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// true
	Http2Enabled *bool `json:"Http2Enabled,omitempty" xml:"Http2Enabled,omitempty"`
	// Specifies the idle connection timeout period. Unit: seconds. Valid values: **1*	- to **600**.
	//
	// If no access request is received within the timeout period, load balancing temporarily breaks the current connection and establishes a new connection when the next request arrives.
	//
	// example:
	//
	// 15
	IdleTimeout *int32 `json:"IdleTimeout,omitempty" xml:"IdleTimeout,omitempty"`
	// The custom name of the listener.
	//
	// The name must be 2 to 256 characters in length, and can contain letters, digits, Chinese characters, commas (,), periods (.), semicolons (;), forward slashes (/), at signs (@), underscores (_), and hyphens (-).
	//
	// example:
	//
	// HTTP_80
	ListenerDescription *string `json:"ListenerDescription,omitempty" xml:"ListenerDescription,omitempty"`
	// The ID of the listener on the application load balancing instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lsn-o4u54y73wq7b******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
	// The configurations for associating a QUIC listener.
	QuicConfig *UpdateListenerAttributeRequestQuicConfig `json:"QuicConfig,omitempty" xml:"QuicConfig,omitempty" type:"Struct"`
	// Specifies the request timeout period. Unit: seconds. Valid values: **1*	- to **600**.
	//
	// If no response is received from the backend server within the timeout period, load balancing stops waiting and returns an HTTP 504 error code to the client.
	//
	// example:
	//
	// 60
	RequestTimeout *int32 `json:"RequestTimeout,omitempty" xml:"RequestTimeout,omitempty"`
	// The security policy. System security policies and custom security policies are supported.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// tls_cipher_policy_1_0
	SecurityPolicyId *string `json:"SecurityPolicyId,omitempty" xml:"SecurityPolicyId,omitempty"`
	// The configurations of X-Forwarded-For attributes.
	XForwardedForConfig *UpdateListenerAttributeRequestXForwardedForConfig `json:"XForwardedForConfig,omitempty" xml:"XForwardedForConfig,omitempty" type:"Struct"`
}

func (s UpdateListenerAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateListenerAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateListenerAttributeRequest) GetCaCertificates() []*UpdateListenerAttributeRequestCaCertificates {
	return s.CaCertificates
}

func (s *UpdateListenerAttributeRequest) GetCaEnabled() *bool {
	return s.CaEnabled
}

func (s *UpdateListenerAttributeRequest) GetCertificates() []*UpdateListenerAttributeRequestCertificates {
	return s.Certificates
}

func (s *UpdateListenerAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateListenerAttributeRequest) GetConnectTimeout() *int32 {
	return s.ConnectTimeout
}

func (s *UpdateListenerAttributeRequest) GetDefaultActions() []*UpdateListenerAttributeRequestDefaultActions {
	return s.DefaultActions
}

func (s *UpdateListenerAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateListenerAttributeRequest) GetGzipEnabled() *bool {
	return s.GzipEnabled
}

func (s *UpdateListenerAttributeRequest) GetHttp2Enabled() *bool {
	return s.Http2Enabled
}

func (s *UpdateListenerAttributeRequest) GetIdleTimeout() *int32 {
	return s.IdleTimeout
}

func (s *UpdateListenerAttributeRequest) GetListenerDescription() *string {
	return s.ListenerDescription
}

func (s *UpdateListenerAttributeRequest) GetListenerId() *string {
	return s.ListenerId
}

func (s *UpdateListenerAttributeRequest) GetQuicConfig() *UpdateListenerAttributeRequestQuicConfig {
	return s.QuicConfig
}

func (s *UpdateListenerAttributeRequest) GetRequestTimeout() *int32 {
	return s.RequestTimeout
}

func (s *UpdateListenerAttributeRequest) GetSecurityPolicyId() *string {
	return s.SecurityPolicyId
}

func (s *UpdateListenerAttributeRequest) GetXForwardedForConfig() *UpdateListenerAttributeRequestXForwardedForConfig {
	return s.XForwardedForConfig
}

func (s *UpdateListenerAttributeRequest) SetCaCertificates(v []*UpdateListenerAttributeRequestCaCertificates) *UpdateListenerAttributeRequest {
	s.CaCertificates = v
	return s
}

func (s *UpdateListenerAttributeRequest) SetCaEnabled(v bool) *UpdateListenerAttributeRequest {
	s.CaEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetCertificates(v []*UpdateListenerAttributeRequestCertificates) *UpdateListenerAttributeRequest {
	s.Certificates = v
	return s
}

func (s *UpdateListenerAttributeRequest) SetClientToken(v string) *UpdateListenerAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetConnectTimeout(v int32) *UpdateListenerAttributeRequest {
	s.ConnectTimeout = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetDefaultActions(v []*UpdateListenerAttributeRequestDefaultActions) *UpdateListenerAttributeRequest {
	s.DefaultActions = v
	return s
}

func (s *UpdateListenerAttributeRequest) SetDryRun(v bool) *UpdateListenerAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetGzipEnabled(v bool) *UpdateListenerAttributeRequest {
	s.GzipEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetHttp2Enabled(v bool) *UpdateListenerAttributeRequest {
	s.Http2Enabled = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetIdleTimeout(v int32) *UpdateListenerAttributeRequest {
	s.IdleTimeout = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetListenerDescription(v string) *UpdateListenerAttributeRequest {
	s.ListenerDescription = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetListenerId(v string) *UpdateListenerAttributeRequest {
	s.ListenerId = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetQuicConfig(v *UpdateListenerAttributeRequestQuicConfig) *UpdateListenerAttributeRequest {
	s.QuicConfig = v
	return s
}

func (s *UpdateListenerAttributeRequest) SetRequestTimeout(v int32) *UpdateListenerAttributeRequest {
	s.RequestTimeout = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetSecurityPolicyId(v string) *UpdateListenerAttributeRequest {
	s.SecurityPolicyId = &v
	return s
}

func (s *UpdateListenerAttributeRequest) SetXForwardedForConfig(v *UpdateListenerAttributeRequestXForwardedForConfig) *UpdateListenerAttributeRequest {
	s.XForwardedForConfig = v
	return s
}

func (s *UpdateListenerAttributeRequest) Validate() error {
	if s.CaCertificates != nil {
		for _, item := range s.CaCertificates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Certificates != nil {
		for _, item := range s.Certificates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DefaultActions != nil {
		for _, item := range s.DefaultActions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.QuicConfig != nil {
		if err := s.QuicConfig.Validate(); err != nil {
			return err
		}
	}
	if s.XForwardedForConfig != nil {
		if err := s.XForwardedForConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateListenerAttributeRequestCaCertificates struct {
	// The ID of the CA certificate.
	//
	// > This parameter is required when **CaEnabled*	- is set to **true**.
	//
	// example:
	//
	// 123359******
	CertificateId *string `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
}

func (s UpdateListenerAttributeRequestCaCertificates) String() string {
	return dara.Prettify(s)
}

func (s UpdateListenerAttributeRequestCaCertificates) GoString() string {
	return s.String()
}

func (s *UpdateListenerAttributeRequestCaCertificates) GetCertificateId() *string {
	return s.CertificateId
}

func (s *UpdateListenerAttributeRequestCaCertificates) SetCertificateId(v string) *UpdateListenerAttributeRequestCaCertificates {
	s.CertificateId = &v
	return s
}

func (s *UpdateListenerAttributeRequestCaCertificates) Validate() error {
	return dara.Validate(s)
}

type UpdateListenerAttributeRequestCertificates struct {
	// The ID of the default certificate. You can add only one default server certificate.
	//
	// > - This parameter is required when the listener Protocol Type is **HTTPS*	- or **QUIC**.
	//
	// > - To add more server certificates, invoke the [AssociateAdditionalCertificatesWithListener](https://help.aliyun.com/document_detail/2254830.html) operation to configure extension certificates after you create the listener.
	//
	// example:
	//
	// 123157******
	CertificateId *string `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
}

func (s UpdateListenerAttributeRequestCertificates) String() string {
	return dara.Prettify(s)
}

func (s UpdateListenerAttributeRequestCertificates) GoString() string {
	return s.String()
}

func (s *UpdateListenerAttributeRequestCertificates) GetCertificateId() *string {
	return s.CertificateId
}

func (s *UpdateListenerAttributeRequestCertificates) SetCertificateId(v string) *UpdateListenerAttributeRequestCertificates {
	s.CertificateId = &v
	return s
}

func (s *UpdateListenerAttributeRequestCertificates) Validate() error {
	return dara.Validate(s)
}

type UpdateListenerAttributeRequestDefaultActions struct {
	// The configuration for the forwarding action. This parameter is required and takes effect only when **Type*	- is set to **ForwardGroup**. You can specify up to 20 forwarding action configurations.
	ForwardGroupConfig *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig `json:"ForwardGroupConfig,omitempty" xml:"ForwardGroupConfig,omitempty" type:"Struct"`
	// The action type. You can specify only one action type. Valid values: **ForwardGroup**: forwards requests to multiple server groups.
	//
	// This parameter is required.
	//
	// example:
	//
	// ForwardGroup
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateListenerAttributeRequestDefaultActions) String() string {
	return dara.Prettify(s)
}

func (s UpdateListenerAttributeRequestDefaultActions) GoString() string {
	return s.String()
}

func (s *UpdateListenerAttributeRequestDefaultActions) GetForwardGroupConfig() *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig {
	return s.ForwardGroupConfig
}

func (s *UpdateListenerAttributeRequestDefaultActions) GetType() *string {
	return s.Type
}

func (s *UpdateListenerAttributeRequestDefaultActions) SetForwardGroupConfig(v *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig) *UpdateListenerAttributeRequestDefaultActions {
	s.ForwardGroupConfig = v
	return s
}

func (s *UpdateListenerAttributeRequestDefaultActions) SetType(v string) *UpdateListenerAttributeRequestDefaultActions {
	s.Type = &v
	return s
}

func (s *UpdateListenerAttributeRequestDefaultActions) Validate() error {
	if s.ForwardGroupConfig != nil {
		if err := s.ForwardGroupConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig struct {
	// The list of destination server group tuples for forwarding.
	//
	// This parameter is required.
	ServerGroupTuples []*UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples `json:"ServerGroupTuples,omitempty" xml:"ServerGroupTuples,omitempty" type:"Repeated"`
}

func (s UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig) GoString() string {
	return s.String()
}

func (s *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig) GetServerGroupTuples() []*UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples {
	return s.ServerGroupTuples
}

func (s *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig) SetServerGroupTuples(v []*UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples) *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig {
	s.ServerGroupTuples = v
	return s
}

func (s *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfig) Validate() error {
	if s.ServerGroupTuples != nil {
		for _, item := range s.ServerGroupTuples {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples struct {
	// The ID of the destination server group to which requests are forwarded.
	//
	// This parameter is required.
	//
	// example:
	//
	// sgp-i5qt20******
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
}

func (s UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples) String() string {
	return dara.Prettify(s)
}

func (s UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples) GoString() string {
	return s.String()
}

func (s *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples) SetServerGroupId(v string) *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples {
	s.ServerGroupId = &v
	return s
}

func (s *UpdateListenerAttributeRequestDefaultActionsForwardGroupConfigServerGroupTuples) Validate() error {
	return dara.Validate(s)
}

type UpdateListenerAttributeRequestQuicConfig struct {
	// The ID of the QUIC listener to be associated. This parameter is required when **QuicUpgradeEnabled*	- is set to **true**. This parameter is supported only by HTTPS listeners.
	//
	// > The original listener and the associated QUIC listener must belong to the same ALB instance, and the QUIC listener must not have been associated before.
	//
	// example:
	//
	// lsn-333
	QuicListenerId *string `json:"QuicListenerId,omitempty" xml:"QuicListenerId,omitempty"`
	// Specifies whether to enable QUIC upgrade. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// false
	QuicUpgradeEnabled *bool `json:"QuicUpgradeEnabled,omitempty" xml:"QuicUpgradeEnabled,omitempty"`
}

func (s UpdateListenerAttributeRequestQuicConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateListenerAttributeRequestQuicConfig) GoString() string {
	return s.String()
}

func (s *UpdateListenerAttributeRequestQuicConfig) GetQuicListenerId() *string {
	return s.QuicListenerId
}

func (s *UpdateListenerAttributeRequestQuicConfig) GetQuicUpgradeEnabled() *bool {
	return s.QuicUpgradeEnabled
}

func (s *UpdateListenerAttributeRequestQuicConfig) SetQuicListenerId(v string) *UpdateListenerAttributeRequestQuicConfig {
	s.QuicListenerId = &v
	return s
}

func (s *UpdateListenerAttributeRequestQuicConfig) SetQuicUpgradeEnabled(v bool) *UpdateListenerAttributeRequestQuicConfig {
	s.QuicUpgradeEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestQuicConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateListenerAttributeRequestXForwardedForConfig struct {
	// The custom header name. This parameter takes effect only when **XForwardedForClientCertClientVerifyEnabled*	- is set to **true**.
	//
	// The name must be 1 to 40 characters in length, and can contain lowercase letters, hyphens (-), underscores (_), and digits.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// test_client-verify-alias_123456
	XForwardedForClientCertClientVerifyAlias *string `json:"XForwardedForClientCertClientVerifyAlias,omitempty" xml:"XForwardedForClientCertClientVerifyAlias,omitempty"`
	// Specifies whether to use the `X-Forwarded-Clientcert-clientverify` header to obtain the verification result of the client certificate that accesses the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// false
	XForwardedForClientCertClientVerifyEnabled *bool `json:"XForwardedForClientCertClientVerifyEnabled,omitempty" xml:"XForwardedForClientCertClientVerifyEnabled,omitempty"`
	// The custom header name. This parameter takes effect only when **XForwardedForClientCertFingerprintEnabled*	- is set to **true**.
	//
	// The name must be 1 to 40 characters in length, and can contain lowercase letters, hyphens (-), underscores (_), and digits.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// test_finger-print-alias_123456
	XForwardedForClientCertFingerprintAlias *string `json:"XForwardedForClientCertFingerprintAlias,omitempty" xml:"XForwardedForClientCertFingerprintAlias,omitempty"`
	// Specifies whether to use the `X-Forwarded-Clientcert-fingerprint` header to obtain the fingerprint of the client certificate that accesses the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// false
	XForwardedForClientCertFingerprintEnabled *bool `json:"XForwardedForClientCertFingerprintEnabled,omitempty" xml:"XForwardedForClientCertFingerprintEnabled,omitempty"`
	// The custom header name. This parameter takes effect only when **XForwardedForClientCertIssuerDNEnabled*	- is set to **true**.
	//
	// The name must be 1 to 40 characters in length, and can contain lowercase letters, hyphens (-), underscores (_), and digits.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// test_issue-dn-alias_123456
	XForwardedForClientCertIssuerDNAlias *string `json:"XForwardedForClientCertIssuerDNAlias,omitempty" xml:"XForwardedForClientCertIssuerDNAlias,omitempty"`
	// Specifies whether to use the `X-Forwarded-Clientcert-issuerdn` header to obtain the issuer information of the client certificate that accesses the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// false
	XForwardedForClientCertIssuerDNEnabled *bool `json:"XForwardedForClientCertIssuerDNEnabled,omitempty" xml:"XForwardedForClientCertIssuerDNEnabled,omitempty"`
	// The custom header name. This parameter takes effect only when **XForwardedForClientCertSubjectDNEnabled*	- is set to **true**.
	//
	// The name must be 1 to 40 characters in length, and can contain lowercase letters, hyphens (-), underscores (_), and digits.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// test_subject-dn-alias_123456
	XForwardedForClientCertSubjectDNAlias *string `json:"XForwardedForClientCertSubjectDNAlias,omitempty" xml:"XForwardedForClientCertSubjectDNAlias,omitempty"`
	// Specifies whether to use the `X-Forwarded-Clientcert-subjectdn` header to obtain the subject information of the client certificate that accesses the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// false
	XForwardedForClientCertSubjectDNEnabled *bool `json:"XForwardedForClientCertSubjectDNEnabled,omitempty" xml:"XForwardedForClientCertSubjectDNEnabled,omitempty"`
	// Specifies whether to allow ALB to obtain the real IP address of the client from the X-Forwarded-For header. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported by HTTP and HTTPS listeners.
	//
	// example:
	//
	// false
	XForwardedForClientSourceIpsEnabled *bool `json:"XForwardedForClientSourceIpsEnabled,omitempty" xml:"XForwardedForClientSourceIpsEnabled,omitempty"`
	// The trusted proxy IP addresses.
	//
	// Load balancing traverses the `X-Forwarded-For` header from back to front and selects the first IP address that is not in the trusted IP address list as the real IP address of the client. This IP address is used for source IP address-based rate limiting.
	//
	// example:
	//
	// 10.1.1.0/24
	XForwardedForClientSourceIpsTrusted *string `json:"XForwardedForClientSourceIpsTrusted,omitempty" xml:"XForwardedForClientSourceIpsTrusted,omitempty"`
	// Specifies whether to use the `X-Forwarded-Client-srcport` header to obtain the port of the client that accesses the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported by HTTP and HTTPS listeners.
	//
	// example:
	//
	// false
	XForwardedForClientSrcPortEnabled *bool `json:"XForwardedForClientSrcPortEnabled,omitempty" xml:"XForwardedForClientSrcPortEnabled,omitempty"`
	// Specifies whether to use the `X-Forwarded-For` header to obtain the real IP address of the client. Valid values:
	//
	// - **true*	- (default): yes.
	//
	// - **false**: no.
	//
	// > 1. If you set this parameter to **true**, the default value of **XForwardedForProcessingMode*	- is **append**, and you can change it to **remove**.
	//
	// > 2. If you set this parameter to **false**, the `X-Forwarded-For` header is retained without additional processing before the request is forwarded to backend servers.
	//
	// > 3. This parameter is supported by HTTP and HTTPS listeners.
	//
	// example:
	//
	// true
	XForwardedForEnabled *bool `json:"XForwardedForEnabled,omitempty" xml:"XForwardedForEnabled,omitempty"`
	// Specifies whether to use the `X-Forwarded-Host` header to obtain the domain name of the client that accesses the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false*	- (default): no.
	//
	// > This parameter is supported by HTTP, HTTPS, and QUIC listeners.
	//
	// example:
	//
	// false
	XForwardedForHostEnabled *bool `json:"XForwardedForHostEnabled,omitempty" xml:"XForwardedForHostEnabled,omitempty"`
	// The processing mode of the `X-Forwarded-For` header. This parameter takes effect only when **XForwardedForEnabled*	- is set to **true**. Valid values:
	//
	// - **append*	- (default): appends the IP address.
	//
	// - **remove**: removes the header.
	//
	// > 1. If you set this parameter to **append**, the IP address of the last hop is added to the `X-Forwarded-For` header before the request is forwarded to backend servers.
	//
	// > 2. If you set this parameter to **remove**, the `X-Forwarded-For` header is removed before the request is forwarded to backend servers, regardless of whether the request contains the `X-Forwarded-For` header.
	//
	// > 3. This parameter is supported by HTTP and HTTPS listeners.
	//
	// example:
	//
	// append
	XForwardedForProcessingMode *string `json:"XForwardedForProcessingMode,omitempty" xml:"XForwardedForProcessingMode,omitempty"`
	// Specifies whether to use the `X-Forwarded-Proto` header to obtain the listener protocol of the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported by HTTP, HTTPS, and QUIC listeners.
	//
	// example:
	//
	// false
	XForwardedForProtoEnabled *bool `json:"XForwardedForProtoEnabled,omitempty" xml:"XForwardedForProtoEnabled,omitempty"`
	// Specifies whether to use the `SLB-ID` header to obtain the instance ID of the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported by HTTP, HTTPS, and QUIC listeners.
	//
	// example:
	//
	// false
	XForwardedForSLBIdEnabled *bool `json:"XForwardedForSLBIdEnabled,omitempty" xml:"XForwardedForSLBIdEnabled,omitempty"`
	// Specifies whether to use the `X-Forwarded-Port` header to obtain the listener port of the load balancing instance. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// > This parameter is supported by HTTP, HTTPS, and QUIC listeners.
	//
	// example:
	//
	// false
	XForwardedForSLBPortEnabled *bool `json:"XForwardedForSLBPortEnabled,omitempty" xml:"XForwardedForSLBPortEnabled,omitempty"`
}

func (s UpdateListenerAttributeRequestXForwardedForConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateListenerAttributeRequestXForwardedForConfig) GoString() string {
	return s.String()
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientCertClientVerifyAlias() *string {
	return s.XForwardedForClientCertClientVerifyAlias
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientCertClientVerifyEnabled() *bool {
	return s.XForwardedForClientCertClientVerifyEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientCertFingerprintAlias() *string {
	return s.XForwardedForClientCertFingerprintAlias
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientCertFingerprintEnabled() *bool {
	return s.XForwardedForClientCertFingerprintEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientCertIssuerDNAlias() *string {
	return s.XForwardedForClientCertIssuerDNAlias
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientCertIssuerDNEnabled() *bool {
	return s.XForwardedForClientCertIssuerDNEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientCertSubjectDNAlias() *string {
	return s.XForwardedForClientCertSubjectDNAlias
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientCertSubjectDNEnabled() *bool {
	return s.XForwardedForClientCertSubjectDNEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientSourceIpsEnabled() *bool {
	return s.XForwardedForClientSourceIpsEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientSourceIpsTrusted() *string {
	return s.XForwardedForClientSourceIpsTrusted
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForClientSrcPortEnabled() *bool {
	return s.XForwardedForClientSrcPortEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForEnabled() *bool {
	return s.XForwardedForEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForHostEnabled() *bool {
	return s.XForwardedForHostEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForProcessingMode() *string {
	return s.XForwardedForProcessingMode
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForProtoEnabled() *bool {
	return s.XForwardedForProtoEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForSLBIdEnabled() *bool {
	return s.XForwardedForSLBIdEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) GetXForwardedForSLBPortEnabled() *bool {
	return s.XForwardedForSLBPortEnabled
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientCertClientVerifyAlias(v string) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientCertClientVerifyAlias = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientCertClientVerifyEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientCertClientVerifyEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientCertFingerprintAlias(v string) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientCertFingerprintAlias = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientCertFingerprintEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientCertFingerprintEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientCertIssuerDNAlias(v string) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientCertIssuerDNAlias = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientCertIssuerDNEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientCertIssuerDNEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientCertSubjectDNAlias(v string) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientCertSubjectDNAlias = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientCertSubjectDNEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientCertSubjectDNEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientSourceIpsEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientSourceIpsEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientSourceIpsTrusted(v string) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientSourceIpsTrusted = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForClientSrcPortEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForClientSrcPortEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForHostEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForHostEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForProcessingMode(v string) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForProcessingMode = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForProtoEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForProtoEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForSLBIdEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForSLBIdEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) SetXForwardedForSLBPortEnabled(v bool) *UpdateListenerAttributeRequestXForwardedForConfig {
	s.XForwardedForSLBPortEnabled = &v
	return s
}

func (s *UpdateListenerAttributeRequestXForwardedForConfig) Validate() error {
	return dara.Validate(s)
}
