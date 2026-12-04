// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetListenerAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAclConfig(v *GetListenerAttributeResponseBodyAclConfig) *GetListenerAttributeResponseBody
	GetAclConfig() *GetListenerAttributeResponseBodyAclConfig
	SetCaCertificates(v []*GetListenerAttributeResponseBodyCaCertificates) *GetListenerAttributeResponseBody
	GetCaCertificates() []*GetListenerAttributeResponseBodyCaCertificates
	SetCaEnabled(v bool) *GetListenerAttributeResponseBody
	GetCaEnabled() *bool
	SetCertificates(v []*GetListenerAttributeResponseBodyCertificates) *GetListenerAttributeResponseBody
	GetCertificates() []*GetListenerAttributeResponseBodyCertificates
	SetDefaultActions(v []*GetListenerAttributeResponseBodyDefaultActions) *GetListenerAttributeResponseBody
	GetDefaultActions() []*GetListenerAttributeResponseBodyDefaultActions
	SetGzipEnabled(v bool) *GetListenerAttributeResponseBody
	GetGzipEnabled() *bool
	SetHttp2Enabled(v bool) *GetListenerAttributeResponseBody
	GetHttp2Enabled() *bool
	SetIdleTimeout(v int32) *GetListenerAttributeResponseBody
	GetIdleTimeout() *int32
	SetListenerDescription(v string) *GetListenerAttributeResponseBody
	GetListenerDescription() *string
	SetListenerId(v string) *GetListenerAttributeResponseBody
	GetListenerId() *string
	SetListenerPort(v int32) *GetListenerAttributeResponseBody
	GetListenerPort() *int32
	SetListenerProtocol(v string) *GetListenerAttributeResponseBody
	GetListenerProtocol() *string
	SetListenerStatus(v string) *GetListenerAttributeResponseBody
	GetListenerStatus() *string
	SetLoadBalancerId(v string) *GetListenerAttributeResponseBody
	GetLoadBalancerId() *string
	SetLogConfig(v *GetListenerAttributeResponseBodyLogConfig) *GetListenerAttributeResponseBody
	GetLogConfig() *GetListenerAttributeResponseBodyLogConfig
	SetQuicConfig(v *GetListenerAttributeResponseBodyQuicConfig) *GetListenerAttributeResponseBody
	GetQuicConfig() *GetListenerAttributeResponseBodyQuicConfig
	SetRequestId(v string) *GetListenerAttributeResponseBody
	GetRequestId() *string
	SetRequestTimeout(v int32) *GetListenerAttributeResponseBody
	GetRequestTimeout() *int32
	SetSecurityPolicyId(v string) *GetListenerAttributeResponseBody
	GetSecurityPolicyId() *string
	SetTags(v []*GetListenerAttributeResponseBodyTags) *GetListenerAttributeResponseBody
	GetTags() []*GetListenerAttributeResponseBodyTags
	SetXForwardedForConfig(v *GetListenerAttributeResponseBodyXForwardedForConfig) *GetListenerAttributeResponseBody
	GetXForwardedForConfig() *GetListenerAttributeResponseBodyXForwardedForConfig
}

type GetListenerAttributeResponseBody struct {
	// The ACL configuration structure.
	AclConfig *GetListenerAttributeResponseBodyAclConfig `json:"AclConfig,omitempty" xml:"AclConfig,omitempty" type:"Struct"`
	// The list of CA certificates.
	CaCertificates []*GetListenerAttributeResponseBodyCaCertificates `json:"CaCertificates,omitempty" xml:"CaCertificates,omitempty" type:"Repeated"`
	// Specifies whether mutual authentication is enabled. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// false
	CaEnabled *bool `json:"CaEnabled,omitempty" xml:"CaEnabled,omitempty"`
	// The list of certificates.
	Certificates []*GetListenerAttributeResponseBodyCertificates `json:"Certificates,omitempty" xml:"Certificates,omitempty" type:"Repeated"`
	// The list of default rule actions.
	DefaultActions []*GetListenerAttributeResponseBodyDefaultActions `json:"DefaultActions,omitempty" xml:"DefaultActions,omitempty" type:"Repeated"`
	// Specifies whether Gzip compression is enabled to compress specific file types. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	GzipEnabled *bool `json:"GzipEnabled,omitempty" xml:"GzipEnabled,omitempty"`
	// Specifies whether HTTP/2 is enabled. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// true
	Http2Enabled *bool `json:"Http2Enabled,omitempty" xml:"Http2Enabled,omitempty"`
	// Specifies the idle connection timeout period. Unit: seconds.
	//
	// If no request is received within the timeout period, the load balancer temporarily closes the current connection and establishes a new connection when the next request arrives.
	//
	// example:
	//
	// 2
	IdleTimeout *int32 `json:"IdleTimeout,omitempty" xml:"IdleTimeout,omitempty"`
	// The custom name of the listener.
	//
	// example:
	//
	// HTTP_80
	ListenerDescription *string `json:"ListenerDescription,omitempty" xml:"ListenerDescription,omitempty"`
	// The listener ID.
	//
	// example:
	//
	// lsn-o4u54y73wq7b******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
	// The frontend port used by the load balancer.
	//
	// example:
	//
	// 80
	ListenerPort *int32 `json:"ListenerPort,omitempty" xml:"ListenerPort,omitempty"`
	// The listener protocol. Valid values: **HTTP**, **HTTPS**, and **QUIC**.
	//
	// example:
	//
	// HTTP
	ListenerProtocol *string `json:"ListenerProtocol,omitempty" xml:"ListenerProtocol,omitempty"`
	// The current status of the listener. Valid values:
	//
	// - **Provisioning**: The listener is being created.
	//
	// - **Running**: The listener is running.
	//
	// - **Configuring**: The listener is being configured.
	//
	// - **Stopped**: The listener is stopped.
	//
	// example:
	//
	// Running
	ListenerStatus *string `json:"ListenerStatus,omitempty" xml:"ListenerStatus,omitempty"`
	// The ID of the ALB instance.
	//
	// example:
	//
	// alb-bd6oylbckp6k9x****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The log configuration information.
	LogConfig *GetListenerAttributeResponseBodyLogConfig `json:"LogConfig,omitempty" xml:"LogConfig,omitempty" type:"Struct"`
	// The configuration information for associating a QUIC listener.
	QuicConfig *GetListenerAttributeResponseBodyQuicConfig `json:"QuicConfig,omitempty" xml:"QuicConfig,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 365F4154-92F6-4AE4-92F8-7FF******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies the request timeout period. Unit: seconds.
	//
	// If a backend server does not send a response within the timeout period, the load balancer stops waiting and returns an `HTTP 504` error code to the client.
	//
	// example:
	//
	// 34
	RequestTimeout *int32 `json:"RequestTimeout,omitempty" xml:"RequestTimeout,omitempty"`
	// The security policy.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// tls_cipher_policy_1_1
	SecurityPolicyId *string `json:"SecurityPolicyId,omitempty" xml:"SecurityPolicyId,omitempty"`
	// The tags.
	Tags []*GetListenerAttributeResponseBodyTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The X-Forwarded-For field configuration.
	XForwardedForConfig *GetListenerAttributeResponseBodyXForwardedForConfig `json:"XForwardedForConfig,omitempty" xml:"XForwardedForConfig,omitempty" type:"Struct"`
}

func (s GetListenerAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBody) GetAclConfig() *GetListenerAttributeResponseBodyAclConfig {
	return s.AclConfig
}

func (s *GetListenerAttributeResponseBody) GetCaCertificates() []*GetListenerAttributeResponseBodyCaCertificates {
	return s.CaCertificates
}

func (s *GetListenerAttributeResponseBody) GetCaEnabled() *bool {
	return s.CaEnabled
}

func (s *GetListenerAttributeResponseBody) GetCertificates() []*GetListenerAttributeResponseBodyCertificates {
	return s.Certificates
}

func (s *GetListenerAttributeResponseBody) GetDefaultActions() []*GetListenerAttributeResponseBodyDefaultActions {
	return s.DefaultActions
}

func (s *GetListenerAttributeResponseBody) GetGzipEnabled() *bool {
	return s.GzipEnabled
}

func (s *GetListenerAttributeResponseBody) GetHttp2Enabled() *bool {
	return s.Http2Enabled
}

func (s *GetListenerAttributeResponseBody) GetIdleTimeout() *int32 {
	return s.IdleTimeout
}

func (s *GetListenerAttributeResponseBody) GetListenerDescription() *string {
	return s.ListenerDescription
}

func (s *GetListenerAttributeResponseBody) GetListenerId() *string {
	return s.ListenerId
}

func (s *GetListenerAttributeResponseBody) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *GetListenerAttributeResponseBody) GetListenerProtocol() *string {
	return s.ListenerProtocol
}

func (s *GetListenerAttributeResponseBody) GetListenerStatus() *string {
	return s.ListenerStatus
}

func (s *GetListenerAttributeResponseBody) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *GetListenerAttributeResponseBody) GetLogConfig() *GetListenerAttributeResponseBodyLogConfig {
	return s.LogConfig
}

func (s *GetListenerAttributeResponseBody) GetQuicConfig() *GetListenerAttributeResponseBodyQuicConfig {
	return s.QuicConfig
}

func (s *GetListenerAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetListenerAttributeResponseBody) GetRequestTimeout() *int32 {
	return s.RequestTimeout
}

func (s *GetListenerAttributeResponseBody) GetSecurityPolicyId() *string {
	return s.SecurityPolicyId
}

func (s *GetListenerAttributeResponseBody) GetTags() []*GetListenerAttributeResponseBodyTags {
	return s.Tags
}

func (s *GetListenerAttributeResponseBody) GetXForwardedForConfig() *GetListenerAttributeResponseBodyXForwardedForConfig {
	return s.XForwardedForConfig
}

func (s *GetListenerAttributeResponseBody) SetAclConfig(v *GetListenerAttributeResponseBodyAclConfig) *GetListenerAttributeResponseBody {
	s.AclConfig = v
	return s
}

func (s *GetListenerAttributeResponseBody) SetCaCertificates(v []*GetListenerAttributeResponseBodyCaCertificates) *GetListenerAttributeResponseBody {
	s.CaCertificates = v
	return s
}

func (s *GetListenerAttributeResponseBody) SetCaEnabled(v bool) *GetListenerAttributeResponseBody {
	s.CaEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetCertificates(v []*GetListenerAttributeResponseBodyCertificates) *GetListenerAttributeResponseBody {
	s.Certificates = v
	return s
}

func (s *GetListenerAttributeResponseBody) SetDefaultActions(v []*GetListenerAttributeResponseBodyDefaultActions) *GetListenerAttributeResponseBody {
	s.DefaultActions = v
	return s
}

func (s *GetListenerAttributeResponseBody) SetGzipEnabled(v bool) *GetListenerAttributeResponseBody {
	s.GzipEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetHttp2Enabled(v bool) *GetListenerAttributeResponseBody {
	s.Http2Enabled = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetIdleTimeout(v int32) *GetListenerAttributeResponseBody {
	s.IdleTimeout = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetListenerDescription(v string) *GetListenerAttributeResponseBody {
	s.ListenerDescription = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetListenerId(v string) *GetListenerAttributeResponseBody {
	s.ListenerId = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetListenerPort(v int32) *GetListenerAttributeResponseBody {
	s.ListenerPort = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetListenerProtocol(v string) *GetListenerAttributeResponseBody {
	s.ListenerProtocol = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetListenerStatus(v string) *GetListenerAttributeResponseBody {
	s.ListenerStatus = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetLoadBalancerId(v string) *GetListenerAttributeResponseBody {
	s.LoadBalancerId = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetLogConfig(v *GetListenerAttributeResponseBodyLogConfig) *GetListenerAttributeResponseBody {
	s.LogConfig = v
	return s
}

func (s *GetListenerAttributeResponseBody) SetQuicConfig(v *GetListenerAttributeResponseBodyQuicConfig) *GetListenerAttributeResponseBody {
	s.QuicConfig = v
	return s
}

func (s *GetListenerAttributeResponseBody) SetRequestId(v string) *GetListenerAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetRequestTimeout(v int32) *GetListenerAttributeResponseBody {
	s.RequestTimeout = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetSecurityPolicyId(v string) *GetListenerAttributeResponseBody {
	s.SecurityPolicyId = &v
	return s
}

func (s *GetListenerAttributeResponseBody) SetTags(v []*GetListenerAttributeResponseBodyTags) *GetListenerAttributeResponseBody {
	s.Tags = v
	return s
}

func (s *GetListenerAttributeResponseBody) SetXForwardedForConfig(v *GetListenerAttributeResponseBodyXForwardedForConfig) *GetListenerAttributeResponseBody {
	s.XForwardedForConfig = v
	return s
}

func (s *GetListenerAttributeResponseBody) Validate() error {
	if s.AclConfig != nil {
		if err := s.AclConfig.Validate(); err != nil {
			return err
		}
	}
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
	if s.LogConfig != nil {
		if err := s.LogConfig.Validate(); err != nil {
			return err
		}
	}
	if s.QuicConfig != nil {
		if err := s.QuicConfig.Validate(); err != nil {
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
	if s.XForwardedForConfig != nil {
		if err := s.XForwardedForConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetListenerAttributeResponseBodyAclConfig struct {
	// The IDs of the access control policies associated with the listener.
	AclRelations []*GetListenerAttributeResponseBodyAclConfigAclRelations `json:"AclRelations,omitempty" xml:"AclRelations,omitempty" type:"Repeated"`
	// The access control type. Valid values:
	//
	// - **White**: Only requests from the IP addresses or CIDR blocks configured in the selected ACL are forwarded. A whitelist is applicable to scenarios where an application allows access only from specific IP addresses. Configuring a whitelist poses business risks. After a whitelist is configured, only requests from the IP addresses in the whitelist can access the load balancing listener. If you enable whitelist access but do not add any IP addresses to the ACL, the load balancing listener forwards all requests.
	//
	// - **Black**: No requests from the IP addresses or CIDR blocks configured in the selected ACL are forwarded. A blacklist is applicable to scenarios where an application blocks access from specific IP addresses. If you enable blacklist access but do not add any IP addresses to the ACL, the load balancing listener forwards all requests.
	//
	// example:
	//
	// White
	AclType *string `json:"AclType,omitempty" xml:"AclType,omitempty"`
}

func (s GetListenerAttributeResponseBodyAclConfig) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyAclConfig) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyAclConfig) GetAclRelations() []*GetListenerAttributeResponseBodyAclConfigAclRelations {
	return s.AclRelations
}

func (s *GetListenerAttributeResponseBodyAclConfig) GetAclType() *string {
	return s.AclType
}

func (s *GetListenerAttributeResponseBodyAclConfig) SetAclRelations(v []*GetListenerAttributeResponseBodyAclConfigAclRelations) *GetListenerAttributeResponseBodyAclConfig {
	s.AclRelations = v
	return s
}

func (s *GetListenerAttributeResponseBodyAclConfig) SetAclType(v string) *GetListenerAttributeResponseBodyAclConfig {
	s.AclType = &v
	return s
}

func (s *GetListenerAttributeResponseBodyAclConfig) Validate() error {
	if s.AclRelations != nil {
		for _, item := range s.AclRelations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetListenerAttributeResponseBodyAclConfigAclRelations struct {
	// The ID of the access control policy associated with the listener.
	//
	// example:
	//
	// acl-doc****
	AclId *string `json:"AclId,omitempty" xml:"AclId,omitempty"`
	// The association status between the ACL and the listener. Valid values:
	//
	// - **Associating**: The ACL is being associated.
	//
	// - **Associated**: The ACL is associated.
	//
	// - **Dissociating**: The ACL is being dissociated.
	//
	// example:
	//
	// Associating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetListenerAttributeResponseBodyAclConfigAclRelations) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyAclConfigAclRelations) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyAclConfigAclRelations) GetAclId() *string {
	return s.AclId
}

func (s *GetListenerAttributeResponseBodyAclConfigAclRelations) GetStatus() *string {
	return s.Status
}

func (s *GetListenerAttributeResponseBodyAclConfigAclRelations) SetAclId(v string) *GetListenerAttributeResponseBodyAclConfigAclRelations {
	s.AclId = &v
	return s
}

func (s *GetListenerAttributeResponseBodyAclConfigAclRelations) SetStatus(v string) *GetListenerAttributeResponseBodyAclConfigAclRelations {
	s.Status = &v
	return s
}

func (s *GetListenerAttributeResponseBodyAclConfigAclRelations) Validate() error {
	return dara.Validate(s)
}

type GetListenerAttributeResponseBodyCaCertificates struct {
	// The ID of the CA certificate.
	//
	// example:
	//
	// 139a00*****
	CertificateId *string `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// Specifies whether the certificate is the default certificate. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	IsDefault *bool `json:"IsDefault,omitempty" xml:"IsDefault,omitempty"`
	// The status of the certificate.
	//
	// example:
	//
	// Associated
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetListenerAttributeResponseBodyCaCertificates) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyCaCertificates) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyCaCertificates) GetCertificateId() *string {
	return s.CertificateId
}

func (s *GetListenerAttributeResponseBodyCaCertificates) GetIsDefault() *bool {
	return s.IsDefault
}

func (s *GetListenerAttributeResponseBodyCaCertificates) GetStatus() *string {
	return s.Status
}

func (s *GetListenerAttributeResponseBodyCaCertificates) SetCertificateId(v string) *GetListenerAttributeResponseBodyCaCertificates {
	s.CertificateId = &v
	return s
}

func (s *GetListenerAttributeResponseBodyCaCertificates) SetIsDefault(v bool) *GetListenerAttributeResponseBodyCaCertificates {
	s.IsDefault = &v
	return s
}

func (s *GetListenerAttributeResponseBodyCaCertificates) SetStatus(v string) *GetListenerAttributeResponseBodyCaCertificates {
	s.Status = &v
	return s
}

func (s *GetListenerAttributeResponseBodyCaCertificates) Validate() error {
	return dara.Validate(s)
}

type GetListenerAttributeResponseBodyCertificates struct {
	// The ID of the certificate. Only server certificates are supported.
	//
	// example:
	//
	// 123157*******
	CertificateId *string `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
}

func (s GetListenerAttributeResponseBodyCertificates) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyCertificates) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyCertificates) GetCertificateId() *string {
	return s.CertificateId
}

func (s *GetListenerAttributeResponseBodyCertificates) SetCertificateId(v string) *GetListenerAttributeResponseBodyCertificates {
	s.CertificateId = &v
	return s
}

func (s *GetListenerAttributeResponseBodyCertificates) Validate() error {
	return dara.Validate(s)
}

type GetListenerAttributeResponseBodyDefaultActions struct {
	// The configuration of the forwarding action. This parameter takes effect only when the action type is **ForwardGroup**.
	ForwardGroupConfig *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig `json:"ForwardGroupConfig,omitempty" xml:"ForwardGroupConfig,omitempty" type:"Struct"`
	// The action type. Valid value: **ForwardGroup**, which indicates that requests are forwarded to multiple server groups.
	//
	// example:
	//
	// ForwardGroup
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetListenerAttributeResponseBodyDefaultActions) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyDefaultActions) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyDefaultActions) GetForwardGroupConfig() *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig {
	return s.ForwardGroupConfig
}

func (s *GetListenerAttributeResponseBodyDefaultActions) GetType() *string {
	return s.Type
}

func (s *GetListenerAttributeResponseBodyDefaultActions) SetForwardGroupConfig(v *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig) *GetListenerAttributeResponseBodyDefaultActions {
	s.ForwardGroupConfig = v
	return s
}

func (s *GetListenerAttributeResponseBodyDefaultActions) SetType(v string) *GetListenerAttributeResponseBodyDefaultActions {
	s.Type = &v
	return s
}

func (s *GetListenerAttributeResponseBodyDefaultActions) Validate() error {
	if s.ForwardGroupConfig != nil {
		if err := s.ForwardGroupConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig struct {
	// The destination server groups for forwarding.
	ServerGroupTuples []*GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples `json:"ServerGroupTuples,omitempty" xml:"ServerGroupTuples,omitempty" type:"Repeated"`
}

func (s GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig) GetServerGroupTuples() []*GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples {
	return s.ServerGroupTuples
}

func (s *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig) SetServerGroupTuples(v []*GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples) *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig {
	s.ServerGroupTuples = v
	return s
}

func (s *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfig) Validate() error {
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

type GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples struct {
	// The ID of the destination server group.
	//
	// example:
	//
	// sgp-i5qt20******
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
}

func (s GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples) SetServerGroupId(v string) *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples {
	s.ServerGroupId = &v
	return s
}

func (s *GetListenerAttributeResponseBodyDefaultActionsForwardGroupConfigServerGroupTuples) Validate() error {
	return dara.Validate(s)
}

type GetListenerAttributeResponseBodyLogConfig struct {
	// Specifies whether custom header fields are included in access logs. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	AccessLogRecordCustomizedHeadersEnabled *bool `json:"AccessLogRecordCustomizedHeadersEnabled,omitempty" xml:"AccessLogRecordCustomizedHeadersEnabled,omitempty"`
	// The Xtrace configuration information for access logs.
	AccessLogTracingConfig *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig `json:"AccessLogTracingConfig,omitempty" xml:"AccessLogTracingConfig,omitempty" type:"Struct"`
}

func (s GetListenerAttributeResponseBodyLogConfig) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyLogConfig) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyLogConfig) GetAccessLogRecordCustomizedHeadersEnabled() *bool {
	return s.AccessLogRecordCustomizedHeadersEnabled
}

func (s *GetListenerAttributeResponseBodyLogConfig) GetAccessLogTracingConfig() *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig {
	return s.AccessLogTracingConfig
}

func (s *GetListenerAttributeResponseBodyLogConfig) SetAccessLogRecordCustomizedHeadersEnabled(v bool) *GetListenerAttributeResponseBodyLogConfig {
	s.AccessLogRecordCustomizedHeadersEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyLogConfig) SetAccessLogTracingConfig(v *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) *GetListenerAttributeResponseBodyLogConfig {
	s.AccessLogTracingConfig = v
	return s
}

func (s *GetListenerAttributeResponseBodyLogConfig) Validate() error {
	if s.AccessLogTracingConfig != nil {
		if err := s.AccessLogTracingConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig struct {
	// The status of the Xtrace feature. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > You can set this parameter to **true*	- only when the access log feature (AccessLogEnabled) is enabled for the instance.
	//
	// example:
	//
	// true
	TracingEnabled *bool `json:"TracingEnabled,omitempty" xml:"TracingEnabled,omitempty"`
	// The sampling rate for Xtrace. Valid values: 1 to 10000.
	//
	// > This parameter takes effect only when **TracingEnabled*	- is set to **true**.
	//
	// example:
	//
	// 100
	TracingSample *int32 `json:"TracingSample,omitempty" xml:"TracingSample,omitempty"`
	// The Xtrace type. Valid value: **Zipkin**.
	//
	// > This parameter takes effect only when **TracingEnabled*	- is set to **true**.
	//
	// example:
	//
	// Zipkin
	TracingType *string `json:"TracingType,omitempty" xml:"TracingType,omitempty"`
}

func (s GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) GetTracingEnabled() *bool {
	return s.TracingEnabled
}

func (s *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) GetTracingSample() *int32 {
	return s.TracingSample
}

func (s *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) GetTracingType() *string {
	return s.TracingType
}

func (s *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) SetTracingEnabled(v bool) *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig {
	s.TracingEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) SetTracingSample(v int32) *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig {
	s.TracingSample = &v
	return s
}

func (s *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) SetTracingType(v string) *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig {
	s.TracingType = &v
	return s
}

func (s *GetListenerAttributeResponseBodyLogConfigAccessLogTracingConfig) Validate() error {
	return dara.Validate(s)
}

type GetListenerAttributeResponseBodyQuicConfig struct {
	// The ID of the QUIC listener to be associated. This parameter is required when **QuicUpgradeEnabled*	- is set to **true**. This parameter takes effect only for HTTPS listeners.
	//
	// > The original listener and the associated QUIC listener must belong to the same ALB instance, and the QUIC listener must not have been associated before.
	//
	// example:
	//
	// lsn-ek6ad66t****
	QuicListenerId *string `json:"QuicListenerId,omitempty" xml:"QuicListenerId,omitempty"`
	// Specifies whether QUIC upgrade is enabled. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter takes effect only for HTTPS listeners.
	//
	// example:
	//
	// true
	QuicUpgradeEnabled *bool `json:"QuicUpgradeEnabled,omitempty" xml:"QuicUpgradeEnabled,omitempty"`
}

func (s GetListenerAttributeResponseBodyQuicConfig) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyQuicConfig) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyQuicConfig) GetQuicListenerId() *string {
	return s.QuicListenerId
}

func (s *GetListenerAttributeResponseBodyQuicConfig) GetQuicUpgradeEnabled() *bool {
	return s.QuicUpgradeEnabled
}

func (s *GetListenerAttributeResponseBodyQuicConfig) SetQuicListenerId(v string) *GetListenerAttributeResponseBodyQuicConfig {
	s.QuicListenerId = &v
	return s
}

func (s *GetListenerAttributeResponseBodyQuicConfig) SetQuicUpgradeEnabled(v bool) *GetListenerAttributeResponseBodyQuicConfig {
	s.QuicUpgradeEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyQuicConfig) Validate() error {
	return dara.Validate(s)
}

type GetListenerAttributeResponseBodyTags struct {
	// The tag key. It can be up to 128 characters in length and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// example:
	//
	// env
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. It can be up to 128 characters in length and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// example:
	//
	// product
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetListenerAttributeResponseBodyTags) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyTags) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyTags) GetKey() *string {
	return s.Key
}

func (s *GetListenerAttributeResponseBodyTags) GetValue() *string {
	return s.Value
}

func (s *GetListenerAttributeResponseBodyTags) SetKey(v string) *GetListenerAttributeResponseBodyTags {
	s.Key = &v
	return s
}

func (s *GetListenerAttributeResponseBodyTags) SetValue(v string) *GetListenerAttributeResponseBodyTags {
	s.Value = &v
	return s
}

func (s *GetListenerAttributeResponseBodyTags) Validate() error {
	return dara.Validate(s)
}

type GetListenerAttributeResponseBodyXForwardedForConfig struct {
	// The custom header name. This parameter takes effect only when **XForwardedForClientCertClientVerifyEnabled*	- is set to **true**. The name must be 1 to 40 characters in length and can contain lowercase letters, hyphens (-), underscores (_), and digits.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// test_client-verify-alias_123456
	XForwardedForClientCertClientVerifyAlias *string `json:"XForwardedForClientCertClientVerifyAlias,omitempty" xml:"XForwardedForClientCertClientVerifyAlias,omitempty"`
	// Specifies whether to use the `X-Forwarded-Clientcert-clientverify` header field to retrieve the verification result of the client certificate that accesses the load balancing instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// true
	XForwardedForClientCertClientVerifyEnabled *bool `json:"XForwardedForClientCertClientVerifyEnabled,omitempty" xml:"XForwardedForClientCertClientVerifyEnabled,omitempty"`
	// The custom header name. This parameter takes effect only when **XForwardedForClientCertFingerprintEnabled*	- is set to **true**. The name must be 1 to 40 characters in length and can contain lowercase letters, hyphens (-), underscores (_), and digits.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// test_finger-print-alias_123456
	XForwardedForClientCertFingerprintAlias *string `json:"XForwardedForClientCertFingerprintAlias,omitempty" xml:"XForwardedForClientCertFingerprintAlias,omitempty"`
	// Specifies whether to use the `X-Forwarded-Clientcert-fingerprint` header field to retrieve the fingerprint of the client certificate that accesses the load balancing instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// true
	XForwardedForClientCertFingerprintEnabled *bool `json:"XForwardedForClientCertFingerprintEnabled,omitempty" xml:"XForwardedForClientCertFingerprintEnabled,omitempty"`
	// The custom header name. This parameter takes effect only when **XForwardedForClientCertIssuerDNEnabled*	- is set to **true**. The name must be 1 to 40 characters in length and can contain lowercase letters, hyphens (-), underscores (_), and digits.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// test_issue-dn-alias_123456
	XForwardedForClientCertIssuerDNAlias *string `json:"XForwardedForClientCertIssuerDNAlias,omitempty" xml:"XForwardedForClientCertIssuerDNAlias,omitempty"`
	// Specifies whether to use the `X-Forwarded-Clientcert-issuerdn` header field to retrieve the issuer information of the client certificate that accesses the load balancing instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// true
	XForwardedForClientCertIssuerDNEnabled *bool `json:"XForwardedForClientCertIssuerDNEnabled,omitempty" xml:"XForwardedForClientCertIssuerDNEnabled,omitempty"`
	// The custom header name. This parameter takes effect only when **XForwardedForClientCertSubjectDNEnabled*	- is set to **true**. The name must be 1 to 40 characters in length and can contain lowercase letters, hyphens (-), underscores (_), and digits.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// test_subject-dn-alias_123456
	XForwardedForClientCertSubjectDNAlias *string `json:"XForwardedForClientCertSubjectDNAlias,omitempty" xml:"XForwardedForClientCertSubjectDNAlias,omitempty"`
	// Specifies whether to use the `X-Forwarded-Clientcert-subjectdn` header field to retrieve the subject information of the client certificate that accesses the load balancing instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported only by HTTPS listeners.
	//
	// example:
	//
	// true
	XForwardedForClientCertSubjectDNEnabled *bool `json:"XForwardedForClientCertSubjectDNEnabled,omitempty" xml:"XForwardedForClientCertSubjectDNEnabled,omitempty"`
	// Specifies whether to allow Application Load Balancer (ALB) to retrieve the actual client IP address from the `X-Forwarded-For` header field. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported by HTTP and HTTPS listeners.
	//
	// example:
	//
	// false
	XForwardedForClientSourceIpsEnabled *bool `json:"XForwardedForClientSourceIpsEnabled,omitempty" xml:"XForwardedForClientSourceIpsEnabled,omitempty"`
	// The trusted proxy IP addresses.
	//
	// Application Load Balancing (ALB) traverses the `X-Forwarded-For` header field from back to front and selects the first IP address that is not in the trusted IP address list as the actual client IP address. This IP address is used for source IP address-based rate limiting.
	//
	// example:
	//
	// 10.1.1.0/24
	XForwardedForClientSourceIpsTrusted *string `json:"XForwardedForClientSourceIpsTrusted,omitempty" xml:"XForwardedForClientSourceIpsTrusted,omitempty"`
	// Specifies whether to use the `X-Forwarded-Client-Port` header field to retrieve the port of the client that accesses the load balancing instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported by HTTP and HTTPS listeners.
	//
	// example:
	//
	// true
	XForwardedForClientSrcPortEnabled *bool `json:"XForwardedForClientSrcPortEnabled,omitempty" xml:"XForwardedForClientSrcPortEnabled,omitempty"`
	// Specifies whether to use the `X-Forwarded-For` header field to retrieve the actual IP address of the client. Valid values:
	//
	// - **true*	- (default): Yes.
	//
	// - **false**: No.
	//
	// > 1. If you set this parameter to **true**, the default value of **XForwardedForProcessingMode*	- is **append**, and you can change it to **remove**.
	//
	// > 2. If you set this parameter to **false**, the `X-Forwarded-For` header field is retained without additional processing before the request is forwarded to the backend server.
	//
	// > 3. This parameter is supported by HTTP and HTTPS listeners.
	//
	// example:
	//
	// true
	XForwardedForEnabled *bool `json:"XForwardedForEnabled,omitempty" xml:"XForwardedForEnabled,omitempty"`
	// Specifies whether to use the `X-Forwarded-Host` header field to retrieve the domain name of the client that accesses the load balancing instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false*	- (default): No.
	//
	// > This parameter is supported by HTTP, HTTPS, and QUIC listeners.
	//
	// example:
	//
	// false
	XForwardedForHostEnabled *bool `json:"XForwardedForHostEnabled,omitempty" xml:"XForwardedForHostEnabled,omitempty"`
	// The processing mode for the `X-Forwarded-For` header field. This parameter takes effect only when **XForwardedForEnabled*	- is set to **true**. Valid values:
	//
	// - **append*	- (default): Appends the IP address of the last hop to the `X-Forwarded-For` header field before the request is forwarded to the backend server.
	//
	// - **remove**: Deletes the `X-Forwarded-For` header field before the request is forwarded to the backend server, regardless of whether the request contains the `X-Forwarded-For` header field.
	//
	// > 1. If you set this parameter to **append**, the IP address of the last hop is added to the `X-Forwarded-For` header field before the request is forwarded to the backend server.
	//
	// > 2. If you set this parameter to **remove**, the `X-Forwarded-For` header field is deleted before the request is forwarded to the backend server, regardless of whether the request contains the `X-Forwarded-For` header field.
	//
	// > 3. This parameter is supported by HTTP and HTTPS listeners.
	//
	// example:
	//
	// append
	XForwardedForProcessingMode *string `json:"XForwardedForProcessingMode,omitempty" xml:"XForwardedForProcessingMode,omitempty"`
	// Specifies whether to use the `X-Forwarded-Proto` header field to retrieve the listener protocol of the load balancing instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported by HTTP, HTTPS, and QUIC listeners.
	//
	// example:
	//
	// true
	XForwardedForProtoEnabled *bool `json:"XForwardedForProtoEnabled,omitempty" xml:"XForwardedForProtoEnabled,omitempty"`
	// Specifies whether to use the `SLB-ID` header field to retrieve the load balancing instance ID. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported by HTTP, HTTPS, and QUIC listeners.
	//
	// example:
	//
	// true
	XForwardedForSLBIdEnabled *bool `json:"XForwardedForSLBIdEnabled,omitempty" xml:"XForwardedForSLBIdEnabled,omitempty"`
	// Specifies whether to use the `X-Forwarded-Port` header field to retrieve the listener port of the load balancing instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > This parameter is supported by HTTP, HTTPS, and QUIC listeners.
	//
	// example:
	//
	// true
	XForwardedForSLBPortEnabled *bool `json:"XForwardedForSLBPortEnabled,omitempty" xml:"XForwardedForSLBPortEnabled,omitempty"`
}

func (s GetListenerAttributeResponseBodyXForwardedForConfig) String() string {
	return dara.Prettify(s)
}

func (s GetListenerAttributeResponseBodyXForwardedForConfig) GoString() string {
	return s.String()
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientCertClientVerifyAlias() *string {
	return s.XForwardedForClientCertClientVerifyAlias
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientCertClientVerifyEnabled() *bool {
	return s.XForwardedForClientCertClientVerifyEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientCertFingerprintAlias() *string {
	return s.XForwardedForClientCertFingerprintAlias
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientCertFingerprintEnabled() *bool {
	return s.XForwardedForClientCertFingerprintEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientCertIssuerDNAlias() *string {
	return s.XForwardedForClientCertIssuerDNAlias
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientCertIssuerDNEnabled() *bool {
	return s.XForwardedForClientCertIssuerDNEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientCertSubjectDNAlias() *string {
	return s.XForwardedForClientCertSubjectDNAlias
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientCertSubjectDNEnabled() *bool {
	return s.XForwardedForClientCertSubjectDNEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientSourceIpsEnabled() *bool {
	return s.XForwardedForClientSourceIpsEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientSourceIpsTrusted() *string {
	return s.XForwardedForClientSourceIpsTrusted
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForClientSrcPortEnabled() *bool {
	return s.XForwardedForClientSrcPortEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForEnabled() *bool {
	return s.XForwardedForEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForHostEnabled() *bool {
	return s.XForwardedForHostEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForProcessingMode() *string {
	return s.XForwardedForProcessingMode
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForProtoEnabled() *bool {
	return s.XForwardedForProtoEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForSLBIdEnabled() *bool {
	return s.XForwardedForSLBIdEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) GetXForwardedForSLBPortEnabled() *bool {
	return s.XForwardedForSLBPortEnabled
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientCertClientVerifyAlias(v string) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientCertClientVerifyAlias = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientCertClientVerifyEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientCertClientVerifyEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientCertFingerprintAlias(v string) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientCertFingerprintAlias = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientCertFingerprintEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientCertFingerprintEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientCertIssuerDNAlias(v string) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientCertIssuerDNAlias = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientCertIssuerDNEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientCertIssuerDNEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientCertSubjectDNAlias(v string) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientCertSubjectDNAlias = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientCertSubjectDNEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientCertSubjectDNEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientSourceIpsEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientSourceIpsEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientSourceIpsTrusted(v string) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientSourceIpsTrusted = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForClientSrcPortEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForClientSrcPortEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForHostEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForHostEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForProcessingMode(v string) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForProcessingMode = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForProtoEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForProtoEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForSLBIdEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForSLBIdEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) SetXForwardedForSLBPortEnabled(v bool) *GetListenerAttributeResponseBodyXForwardedForConfig {
	s.XForwardedForSLBPortEnabled = &v
	return s
}

func (s *GetListenerAttributeResponseBodyXForwardedForConfig) Validate() error {
	return dara.Validate(s)
}
