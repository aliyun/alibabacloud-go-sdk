// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDomainRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessType(v string) *CreateDomainRequest
	GetAccessType() *string
	SetDomain(v string) *CreateDomainRequest
	GetDomain() *string
	SetDryRun(v bool) *CreateDomainRequest
	GetDryRun() *bool
	SetInstanceId(v string) *CreateDomainRequest
	GetInstanceId() *string
	SetListen(v *CreateDomainRequestListen) *CreateDomainRequest
	GetListen() *CreateDomainRequestListen
	SetRedirect(v *CreateDomainRequestRedirect) *CreateDomainRequest
	GetRedirect() *CreateDomainRequestRedirect
	SetRegionId(v string) *CreateDomainRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *CreateDomainRequest
	GetResourceManagerResourceGroupId() *string
	SetTag(v []*CreateDomainRequestTag) *CreateDomainRequest
	GetTag() []*CreateDomainRequestTag
}

type CreateDomainRequest struct {
	// The access type of the WAF instance. Valid values:
	//
	// - **share*	- (default): CNAME access.
	//
	// - **hybrid_cloud_cname**: hybrid cloud CNAME access.
	//
	// > If the value is **share**, or the value is **hybrid_cloud_cname*	- and public cloud disaster recovery is enabled, you must first invoke the [DescribeVerifyContent](https://help.aliyun.com/document_detail/2985193.html) and [VerifyDomainOwner](https://help.aliyun.com/document_detail/2985192.html) operations to authenticate the domain name ownership. If the website config is added to a region in the Chinese mainland, it must also have an ICP filing.
	//
	// >
	//
	// > If the value is **hybrid_cloud_cname*	- and public cloud disaster recovery is disabled, you do not need to authenticate the domain name ownership and can directly invoke this operation.
	//
	// example:
	//
	// share
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The domain name.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Specifies whether to enable the dry run mode. If this parameter is not specified, a regular request is sent. Valid values:
	//
	// - **true**: Sends a dry run request to check whether the request meets the execution conditions without performing the specified operation. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the error code Waf.Pullin.DryRunOperation is returned.
	//
	// - **false**: Sends a regular request and performs the specified operation after the check succeeds.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_cdnsdf3****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The listener configuration.
	//
	// This parameter is required.
	Listen *CreateDomainRequestListen `json:"Listen,omitempty" xml:"Listen,omitempty" type:"Struct"`
	// The forwarding configuration.
	//
	// This parameter is required.
	Redirect *CreateDomainRequestRedirect `json:"Redirect,omitempty" xml:"Redirect,omitempty" type:"Struct"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland.
	//
	// - **ap-southeast-1**: outside the Chinese mainland.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the Alibaba Cloud resource group.
	//
	// example:
	//
	// rg-acfm***q
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
	// The list of tags. You can specify up to 20 tags.
	Tag []*CreateDomainRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreateDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequest) GoString() string {
	return s.String()
}

func (s *CreateDomainRequest) GetAccessType() *string {
	return s.AccessType
}

func (s *CreateDomainRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateDomainRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateDomainRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateDomainRequest) GetListen() *CreateDomainRequestListen {
	return s.Listen
}

func (s *CreateDomainRequest) GetRedirect() *CreateDomainRequestRedirect {
	return s.Redirect
}

func (s *CreateDomainRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDomainRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *CreateDomainRequest) GetTag() []*CreateDomainRequestTag {
	return s.Tag
}

func (s *CreateDomainRequest) SetAccessType(v string) *CreateDomainRequest {
	s.AccessType = &v
	return s
}

func (s *CreateDomainRequest) SetDomain(v string) *CreateDomainRequest {
	s.Domain = &v
	return s
}

func (s *CreateDomainRequest) SetDryRun(v bool) *CreateDomainRequest {
	s.DryRun = &v
	return s
}

func (s *CreateDomainRequest) SetInstanceId(v string) *CreateDomainRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateDomainRequest) SetListen(v *CreateDomainRequestListen) *CreateDomainRequest {
	s.Listen = v
	return s
}

func (s *CreateDomainRequest) SetRedirect(v *CreateDomainRequestRedirect) *CreateDomainRequest {
	s.Redirect = v
	return s
}

func (s *CreateDomainRequest) SetRegionId(v string) *CreateDomainRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDomainRequest) SetResourceManagerResourceGroupId(v string) *CreateDomainRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *CreateDomainRequest) SetTag(v []*CreateDomainRequestTag) *CreateDomainRequest {
	s.Tag = v
	return s
}

func (s *CreateDomainRequest) Validate() error {
	if s.Listen != nil {
		if err := s.Listen.Validate(); err != nil {
			return err
		}
	}
	if s.Redirect != nil {
		if err := s.Redirect.Validate(); err != nil {
			return err
		}
	}
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateDomainRequestListen struct {
	// The ID of the certificate to be added. This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 123
	CertId *string `json:"CertId,omitempty" xml:"CertId,omitempty"`
	// The type of cipher suite to be added. This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses the HTTPS protocol. Valid values:
	//
	// - **1**: adds all cipher suites.
	//
	// - **2**: adds strong cipher suites. This value is available only when **TLSVersion*	- is set to **tlsv1.2**.
	//
	// - **99**: adds custom cipher suites. This value is available only when **TLSVersion*	- is not set to **tlsv1.3**.
	//
	// example:
	//
	// 2
	CipherSuite *int32 `json:"CipherSuite,omitempty" xml:"CipherSuite,omitempty"`
	// The custom cipher suites to be added.
	CustomCiphers []*string `json:"CustomCiphers,omitempty" xml:"CustomCiphers,omitempty" type:"Repeated"`
	// Specifies whether to support TLS 1.3. Valid values:
	//
	// - **true**: supports TLS 1.3.
	//
	// - **false**: does not support TLS 1.3.
	//
	// > This parameter is used only when HttpsPorts is not empty, which indicates that the domain name uses the HTTPS protocol. When TLSVersion is set to tlsv1.3, this value must be set to true.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	EnableTLSv3 *bool `json:"EnableTLSv3,omitempty" xml:"EnableTLSv3,omitempty"`
	// Specifies whether to enable an exclusive IP address. This parameter is used only when **IPv6Enabled*	- is set to **false**, which indicates that IPv6 is disabled, and **ProtectionResource*	- is set to **share**, which indicates that a shared cluster is used. Valid values:
	//
	// - **true**: enables an exclusive IP address.
	//
	// - **false*	- (default): disables an exclusive IP address.
	//
	// example:
	//
	// true
	ExclusiveIp *bool `json:"ExclusiveIp,omitempty" xml:"ExclusiveIp,omitempty"`
	// Specifies whether to enable force redirect to HTTPS. This parameter is used only when HttpsPorts is not empty, which indicates that the domain name uses the HTTPS protocol, and HttpPorts is empty, which indicates that the domain name does not use the HTTP protocol. Valid values:
	//
	// - **true**: enables force redirect to HTTPS.
	//
	// - **false**: disables force redirect to HTTPS.
	//
	// example:
	//
	// true
	FocusHttps *bool `json:"FocusHttps,omitempty" xml:"FocusHttps,omitempty"`
	// Specifies whether HTTP Strict Transport Security (HSTS) includes subdomains. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// true
	HstsIncludeSubDomain *bool `json:"HstsIncludeSubDomain,omitempty" xml:"HstsIncludeSubDomain,omitempty"`
	// The expiration time of HSTS, in seconds.
	//
	// example:
	//
	// 365000
	HstsMaxAge *int64 `json:"HstsMaxAge,omitempty" xml:"HstsMaxAge,omitempty"`
	// Specifies whether to enable HSTS preload. Default value: disabled. Valid values:
	//
	// - true: enabled.
	//
	// - false: disabled.
	//
	// example:
	//
	// false
	HstsPreload *bool `json:"HstsPreload,omitempty" xml:"HstsPreload,omitempty"`
	// Specifies whether to enable HTTP/2. This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses the HTTPS protocol. Valid values:
	//
	// - **true**: enables HTTP/2.
	//
	// - **false*	- (default): disables HTTP/2.
	//
	// example:
	//
	// true
	Http2Enabled *bool `json:"Http2Enabled,omitempty" xml:"Http2Enabled,omitempty"`
	// The HTTP listening ports.
	HttpPorts []*int32 `json:"HttpPorts,omitempty" xml:"HttpPorts,omitempty" type:"Repeated"`
	// The HTTPS listening ports.
	HttpsPorts []*int32 `json:"HttpsPorts,omitempty" xml:"HttpsPorts,omitempty" type:"Repeated"`
	// Specifies whether to enable IPv6. Valid values:
	//
	// - **true**: enables IPv6.
	//
	// - **false*	- (default): disables IPv6.
	//
	// example:
	//
	// true
	IPv6Enabled *bool `json:"IPv6Enabled,omitempty" xml:"IPv6Enabled,omitempty"`
	// The type of protection resource to use. Valid values:
	//
	// - **share*	- (default): uses a shared cluster.
	//
	// - **gslb**: uses intelligent load balancing of a shared cluster.
	//
	// example:
	//
	// share
	ProtectionResource *string `json:"ProtectionResource,omitempty" xml:"ProtectionResource,omitempty"`
	// Specifies whether to allow access only from SM2 clients. This parameter is used only when SM2Enabled is set to true. Valid values:
	//
	// - true: allows access only from SM2 clients.
	//
	// - false: allows access from both SM2 and non-SM2 clients.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	SM2AccessOnly *bool `json:"SM2AccessOnly,omitempty" xml:"SM2AccessOnly,omitempty"`
	// The ID of the SM2 certificate to be added. This parameter is used only when SM2Enabled is set to true.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 123-cn-hangzhou
	SM2CertId *string `json:"SM2CertId,omitempty" xml:"SM2CertId,omitempty"`
	// Specifies whether to enable the SM2 certificate.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	SM2Enabled *bool `json:"SM2Enabled,omitempty" xml:"SM2Enabled,omitempty"`
	// The TLS version to be added. This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses the HTTPS protocol. Valid values:
	//
	// - **tlsv1**: supports TLS 1.0 and later versions. This value provides the highest compatibility but lower security.
	//
	// - **tlsv1.1**: supports TLS 1.1 and later versions. This value provides good compatibility and security.
	//
	// - **tlsv1.2**: supports TLS 1.2 and later versions. This value provides good compatibility and the highest security.
	//
	// - **tlsv1.3**: supports only TLS 1.3. This value provides the highest security but lower compatibility.
	//
	// example:
	//
	// tlsv1
	TLSVersion *string `json:"TLSVersion,omitempty" xml:"TLSVersion,omitempty"`
	// The method that WAF uses to obtain the actual IP address of the client. Valid values:
	//
	// - **0*	- (default): The client access traffic is not forwarded by other Layer 7 proxies before it reaches WAF.
	//
	// - **1**: WAF reads the first value of the X-Forwarded-For (XFF) field in the request header as the client IP address.
	//
	// - **2**: WAF reads the value of a custom field that you specified in the request header as the client IP address.
	//
	// - **3**: WAF reads the Client IP address in the Proxy Protocol header as the client IP address.
	//
	// example:
	//
	// 1
	XffHeaderMode *int32 `json:"XffHeaderMode,omitempty" xml:"XffHeaderMode,omitempty"`
	// The list of custom fields used to obtain the client IP address.
	XffHeaders []*string `json:"XffHeaders,omitempty" xml:"XffHeaders,omitempty" type:"Repeated"`
}

func (s CreateDomainRequestListen) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequestListen) GoString() string {
	return s.String()
}

func (s *CreateDomainRequestListen) GetCertId() *string {
	return s.CertId
}

func (s *CreateDomainRequestListen) GetCipherSuite() *int32 {
	return s.CipherSuite
}

func (s *CreateDomainRequestListen) GetCustomCiphers() []*string {
	return s.CustomCiphers
}

func (s *CreateDomainRequestListen) GetEnableTLSv3() *bool {
	return s.EnableTLSv3
}

func (s *CreateDomainRequestListen) GetExclusiveIp() *bool {
	return s.ExclusiveIp
}

func (s *CreateDomainRequestListen) GetFocusHttps() *bool {
	return s.FocusHttps
}

func (s *CreateDomainRequestListen) GetHstsIncludeSubDomain() *bool {
	return s.HstsIncludeSubDomain
}

func (s *CreateDomainRequestListen) GetHstsMaxAge() *int64 {
	return s.HstsMaxAge
}

func (s *CreateDomainRequestListen) GetHstsPreload() *bool {
	return s.HstsPreload
}

func (s *CreateDomainRequestListen) GetHttp2Enabled() *bool {
	return s.Http2Enabled
}

func (s *CreateDomainRequestListen) GetHttpPorts() []*int32 {
	return s.HttpPorts
}

func (s *CreateDomainRequestListen) GetHttpsPorts() []*int32 {
	return s.HttpsPorts
}

func (s *CreateDomainRequestListen) GetIPv6Enabled() *bool {
	return s.IPv6Enabled
}

func (s *CreateDomainRequestListen) GetProtectionResource() *string {
	return s.ProtectionResource
}

func (s *CreateDomainRequestListen) GetSM2AccessOnly() *bool {
	return s.SM2AccessOnly
}

func (s *CreateDomainRequestListen) GetSM2CertId() *string {
	return s.SM2CertId
}

func (s *CreateDomainRequestListen) GetSM2Enabled() *bool {
	return s.SM2Enabled
}

func (s *CreateDomainRequestListen) GetTLSVersion() *string {
	return s.TLSVersion
}

func (s *CreateDomainRequestListen) GetXffHeaderMode() *int32 {
	return s.XffHeaderMode
}

func (s *CreateDomainRequestListen) GetXffHeaders() []*string {
	return s.XffHeaders
}

func (s *CreateDomainRequestListen) SetCertId(v string) *CreateDomainRequestListen {
	s.CertId = &v
	return s
}

func (s *CreateDomainRequestListen) SetCipherSuite(v int32) *CreateDomainRequestListen {
	s.CipherSuite = &v
	return s
}

func (s *CreateDomainRequestListen) SetCustomCiphers(v []*string) *CreateDomainRequestListen {
	s.CustomCiphers = v
	return s
}

func (s *CreateDomainRequestListen) SetEnableTLSv3(v bool) *CreateDomainRequestListen {
	s.EnableTLSv3 = &v
	return s
}

func (s *CreateDomainRequestListen) SetExclusiveIp(v bool) *CreateDomainRequestListen {
	s.ExclusiveIp = &v
	return s
}

func (s *CreateDomainRequestListen) SetFocusHttps(v bool) *CreateDomainRequestListen {
	s.FocusHttps = &v
	return s
}

func (s *CreateDomainRequestListen) SetHstsIncludeSubDomain(v bool) *CreateDomainRequestListen {
	s.HstsIncludeSubDomain = &v
	return s
}

func (s *CreateDomainRequestListen) SetHstsMaxAge(v int64) *CreateDomainRequestListen {
	s.HstsMaxAge = &v
	return s
}

func (s *CreateDomainRequestListen) SetHstsPreload(v bool) *CreateDomainRequestListen {
	s.HstsPreload = &v
	return s
}

func (s *CreateDomainRequestListen) SetHttp2Enabled(v bool) *CreateDomainRequestListen {
	s.Http2Enabled = &v
	return s
}

func (s *CreateDomainRequestListen) SetHttpPorts(v []*int32) *CreateDomainRequestListen {
	s.HttpPorts = v
	return s
}

func (s *CreateDomainRequestListen) SetHttpsPorts(v []*int32) *CreateDomainRequestListen {
	s.HttpsPorts = v
	return s
}

func (s *CreateDomainRequestListen) SetIPv6Enabled(v bool) *CreateDomainRequestListen {
	s.IPv6Enabled = &v
	return s
}

func (s *CreateDomainRequestListen) SetProtectionResource(v string) *CreateDomainRequestListen {
	s.ProtectionResource = &v
	return s
}

func (s *CreateDomainRequestListen) SetSM2AccessOnly(v bool) *CreateDomainRequestListen {
	s.SM2AccessOnly = &v
	return s
}

func (s *CreateDomainRequestListen) SetSM2CertId(v string) *CreateDomainRequestListen {
	s.SM2CertId = &v
	return s
}

func (s *CreateDomainRequestListen) SetSM2Enabled(v bool) *CreateDomainRequestListen {
	s.SM2Enabled = &v
	return s
}

func (s *CreateDomainRequestListen) SetTLSVersion(v string) *CreateDomainRequestListen {
	s.TLSVersion = &v
	return s
}

func (s *CreateDomainRequestListen) SetXffHeaderMode(v int32) *CreateDomainRequestListen {
	s.XffHeaderMode = &v
	return s
}

func (s *CreateDomainRequestListen) SetXffHeaders(v []*string) *CreateDomainRequestListen {
	s.XffHeaders = v
	return s
}

func (s *CreateDomainRequestListen) Validate() error {
	return dara.Validate(s)
}

type CreateDomainRequestRedirect struct {
	// The custom back-to-origin configuration.
	BackendConfig []*CreateDomainRequestRedirectBackendConfig `json:"BackendConfig,omitempty" xml:"BackendConfig,omitempty" type:"Repeated"`
	// The custom port configuration.
	BackendPorts []*CreateDomainRequestRedirectBackendPorts `json:"BackendPorts,omitempty" xml:"BackendPorts,omitempty" type:"Repeated"`
	// The IP addresses of the origin servers or the back-to-origin domain names for the domain name.
	Backends []*string `json:"Backends,omitempty" xml:"Backends,omitempty" type:"Repeated"`
	// The IP addresses of the secondary origin servers or the secondary back-to-origin domain names for the domain name.
	BackupBackends []*string `json:"BackupBackends,omitempty" xml:"BackupBackends,omitempty" type:"Repeated"`
	// Specifies whether to enable public cloud disaster recovery. Valid values:
	//
	// - **true**: enables public cloud disaster recovery.
	//
	// - **false*	- (default): disables public cloud disaster recovery.
	//
	// example:
	//
	// true
	CnameEnabled *bool `json:"CnameEnabled,omitempty" xml:"CnameEnabled,omitempty"`
	// The connection timeout period. Unit: seconds.
	//
	// Valid values: 1 to 3600.
	//
	// Default value: 5.
	//
	// example:
	//
	// 120
	ConnectTimeout *int32 `json:"ConnectTimeout,omitempty" xml:"ConnectTimeout,omitempty"`
	// Specifies whether to enable force back-to-origin over HTTP. This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses the HTTPS protocol. Valid values:
	//
	// - **true**: enables force back-to-origin over HTTP.
	//
	// - **false**: disables force back-to-origin over HTTP.
	//
	// example:
	//
	// true
	FocusHttpBackend *bool `json:"FocusHttpBackend,omitempty" xml:"FocusHttpBackend,omitempty"`
	// Specifies whether to enable back-to-origin over HTTP/2. Valid values:
	//
	// - **true**: enables back-to-origin over HTTP/2.
	//
	// - **false**: disables back-to-origin over HTTP/2.
	//
	// example:
	//
	// true
	Http2Origin *bool `json:"Http2Origin,omitempty" xml:"Http2Origin,omitempty"`
	// The maximum number of concurrent connections for back-to-origin over HTTP/2. Valid values: 1 to 512. Default value: 128. Unit: connections.
	//
	// example:
	//
	// 128
	Http2OriginMaxConcurrency *int32 `json:"Http2OriginMaxConcurrency,omitempty" xml:"Http2OriginMaxConcurrency,omitempty"`
	// Specifies whether to keep persistent connections alive. Valid values:
	//
	// - **true*	- (default): keeps persistent connections alive.
	//
	// - **false**: does not keep persistent connections alive.
	//
	// example:
	//
	// true
	Keepalive *bool `json:"Keepalive,omitempty" xml:"Keepalive,omitempty"`
	// The number of requests that reuse a persistent connection. Valid values: 60 to 1000. Default value: 1000. Unit: requests.
	//
	// > The number of requests that can reuse a persistent connection after persistent connections are enabled.
	//
	// example:
	//
	// 1000
	KeepaliveRequests *int32 `json:"KeepaliveRequests,omitempty" xml:"KeepaliveRequests,omitempty"`
	// The timeout period for idle persistent connections. Valid values: 1 to 60. Default value: 15. Unit: seconds.
	//
	// > The duration after which an idle reused persistent connection is released.
	//
	// example:
	//
	// 15
	KeepaliveTimeout *int32 `json:"KeepaliveTimeout,omitempty" xml:"KeepaliveTimeout,omitempty"`
	// The load balancing algorithm used for back-to-origin requests. Valid values:
	//
	// - **iphash**: the IP hash algorithm.
	//
	// - **roundRobin**: the round-robin algorithm.
	//
	// - **leastTime**: the least time algorithm. This value is available only when **ProtectionResource*	- is set to **gslb**, which indicates that intelligent load balancing of a shared cluster is used.
	//
	// This parameter is required.
	//
	// example:
	//
	// roundRobin
	Loadbalance *string `json:"Loadbalance,omitempty" xml:"Loadbalance,omitempty"`
	// The maximum request body size. Valid values: 2 to 10. Default value: 2. Unit: GB.
	//
	// > This parameter is supported only by the Ultimate Edition.
	//
	// example:
	//
	// 2
	MaxBodySize *int32 `json:"MaxBodySize,omitempty" xml:"MaxBodySize,omitempty"`
	// Specifies whether the feature to preserve the originating IP address of the client is enabled.
	//
	// - **true**: The feature is enabled. After it is enabled, backend services can view the originating IP address of the client.
	//
	// - **false**: The feature is disabled.
	//
	// example:
	//
	// false
	ProxyProtocol *bool `json:"ProxyProtocol,omitempty" xml:"ProxyProtocol,omitempty"`
	// The read timeout period. Unit: seconds.
	//
	// Valid values: 1 to 3600.
	//
	// Default value: 120.
	//
	// example:
	//
	// 200
	ReadTimeout *int32 `json:"ReadTimeout,omitempty" xml:"ReadTimeout,omitempty"`
	// The traffic marking fields and values for the domain name, which are used to mark the traffic processed by WAF.
	//
	// By specifying custom request header fields and their corresponding values, WAF automatically adds the specified custom field values to the request headers as traffic marks when the access traffic of the domain name passes through WAF. This facilitates the collection of related information by backend services.
	RequestHeaders []*CreateDomainRequestRedirectRequestHeaders `json:"RequestHeaders,omitempty" xml:"RequestHeaders,omitempty" type:"Repeated"`
	// Specifies whether to retry when WAF fails to forward requests to the origin server. Valid values:
	//
	// - **true*	- (default): retries.
	//
	// - **false**: does not retry.
	//
	// example:
	//
	// true
	Retry *bool `json:"Retry,omitempty" xml:"Retry,omitempty"`
	// The hybrid cloud forwarding rules. The value is a string transformed from a JSON array. Each element in the JSON array is a struct that contains the following fields:
	//
	// - **rs**: Array | The list of back-to-origin IP addresses or back-to-origin CNAMEs.
	//
	// - **backupRs**: Array | The list of secondary back-to-origin IP addresses or secondary back-to-origin CNAMEs. This field is required. An empty array [] indicates that no secondary addresses are configured.
	//
	// - **location**: String | The name of the protection node.
	//
	// - **locationId**: Long | The ID of the protection node.
	//
	// example:
	//
	// [
	//
	//     {
	//
	//         "rs":
	//
	//         [
	//
	//             "1.1.XX.XX"
	//
	//         ],
	//
	//         "backupRs":
	//
	//         [
	//
	//             "2.2.XX.XX"
	//
	//         ],
	//
	//         "locationId": 535,
	//
	//         "location": "test1111"
	//
	//     }
	//
	// ]
	RoutingRules *string `json:"RoutingRules,omitempty" xml:"RoutingRules,omitempty"`
	// Specifies whether to enable back-to-origin Server Name Indication (SNI). This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses the HTTPS protocol. Valid values:
	//
	// - **true**: enables back-to-origin SNI.
	//
	// - **false*	- (default): disables back-to-origin SNI.
	//
	// example:
	//
	// true
	SniEnabled *bool `json:"SniEnabled,omitempty" xml:"SniEnabled,omitempty"`
	// The value of the custom SNI extension field. If you do not specify this parameter, the value of the **Host*	- field in the request header is used as the value of the SNI extension field by default.
	//
	// In most cases, you do not need to customize the SNI unless your business has special configuration requirements and you want WAF to use an SNI that is different from the actual request Host in back-to-origin requests, which is the custom SNI specified here.
	//
	// > This parameter is required only when **SniEnabled*	- is set to **true**, which indicates that back-to-origin SNI is enabled.
	//
	// example:
	//
	// www.aliyundoc.com
	SniHost *string `json:"SniHost,omitempty" xml:"SniHost,omitempty"`
	// Specifies whether to allow WAF to overwrite the WL-Proxy-Client-IP header. Valid values:
	//
	// - **true*	- (default): allows WAF to overwrite the header.
	//
	// - **false**: does not allow WAF to overwrite the header.
	//
	// example:
	//
	// true
	WLProxyClientIp *bool `json:"WLProxyClientIp,omitempty" xml:"WLProxyClientIp,omitempty"`
	// Specifies whether to allow WAF to overwrite the Web-Server-Type header. Valid values:
	//
	// - **true*	- (default): allows WAF to overwrite the header.
	//
	// - **false**: does not allow WAF to overwrite the header.
	//
	// example:
	//
	// true
	WebServerType *bool `json:"WebServerType,omitempty" xml:"WebServerType,omitempty"`
	// The write timeout period. Unit: seconds.
	//
	// Valid values: 1 to 3600.
	//
	// Default value: 120.
	//
	// example:
	//
	// 200
	WriteTimeout *int32 `json:"WriteTimeout,omitempty" xml:"WriteTimeout,omitempty"`
	// Specifies whether to allow WAF to overwrite the X-Client-IP header. Valid values:
	//
	// - **true*	- (default): allows WAF to overwrite the header.
	//
	// - **false**: does not allow WAF to overwrite the header.
	//
	// example:
	//
	// true
	XClientIp *bool `json:"XClientIp,omitempty" xml:"XClientIp,omitempty"`
	// Specifies whether to allow WAF to overwrite the X-True-IP header. Valid values:
	//
	// - **true*	- (default): allows WAF to overwrite the header.
	//
	// - **false**: does not allow WAF to overwrite the header.
	//
	// example:
	//
	// true
	XTrueIp *bool `json:"XTrueIp,omitempty" xml:"XTrueIp,omitempty"`
	// Specifies whether to pass the WAF protocol by using the X-Forwarded-Proto header. Valid values:
	//
	// - **true*	- (default): passes the WAF protocol.
	//
	// - **false**: does not pass the WAF protocol.
	//
	// example:
	//
	// false
	XffProto *bool `json:"XffProto,omitempty" xml:"XffProto,omitempty"`
}

func (s CreateDomainRequestRedirect) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequestRedirect) GoString() string {
	return s.String()
}

func (s *CreateDomainRequestRedirect) GetBackendConfig() []*CreateDomainRequestRedirectBackendConfig {
	return s.BackendConfig
}

func (s *CreateDomainRequestRedirect) GetBackendPorts() []*CreateDomainRequestRedirectBackendPorts {
	return s.BackendPorts
}

func (s *CreateDomainRequestRedirect) GetBackends() []*string {
	return s.Backends
}

func (s *CreateDomainRequestRedirect) GetBackupBackends() []*string {
	return s.BackupBackends
}

func (s *CreateDomainRequestRedirect) GetCnameEnabled() *bool {
	return s.CnameEnabled
}

func (s *CreateDomainRequestRedirect) GetConnectTimeout() *int32 {
	return s.ConnectTimeout
}

func (s *CreateDomainRequestRedirect) GetFocusHttpBackend() *bool {
	return s.FocusHttpBackend
}

func (s *CreateDomainRequestRedirect) GetHttp2Origin() *bool {
	return s.Http2Origin
}

func (s *CreateDomainRequestRedirect) GetHttp2OriginMaxConcurrency() *int32 {
	return s.Http2OriginMaxConcurrency
}

func (s *CreateDomainRequestRedirect) GetKeepalive() *bool {
	return s.Keepalive
}

func (s *CreateDomainRequestRedirect) GetKeepaliveRequests() *int32 {
	return s.KeepaliveRequests
}

func (s *CreateDomainRequestRedirect) GetKeepaliveTimeout() *int32 {
	return s.KeepaliveTimeout
}

func (s *CreateDomainRequestRedirect) GetLoadbalance() *string {
	return s.Loadbalance
}

func (s *CreateDomainRequestRedirect) GetMaxBodySize() *int32 {
	return s.MaxBodySize
}

func (s *CreateDomainRequestRedirect) GetProxyProtocol() *bool {
	return s.ProxyProtocol
}

func (s *CreateDomainRequestRedirect) GetReadTimeout() *int32 {
	return s.ReadTimeout
}

func (s *CreateDomainRequestRedirect) GetRequestHeaders() []*CreateDomainRequestRedirectRequestHeaders {
	return s.RequestHeaders
}

func (s *CreateDomainRequestRedirect) GetRetry() *bool {
	return s.Retry
}

func (s *CreateDomainRequestRedirect) GetRoutingRules() *string {
	return s.RoutingRules
}

func (s *CreateDomainRequestRedirect) GetSniEnabled() *bool {
	return s.SniEnabled
}

func (s *CreateDomainRequestRedirect) GetSniHost() *string {
	return s.SniHost
}

func (s *CreateDomainRequestRedirect) GetWLProxyClientIp() *bool {
	return s.WLProxyClientIp
}

func (s *CreateDomainRequestRedirect) GetWebServerType() *bool {
	return s.WebServerType
}

func (s *CreateDomainRequestRedirect) GetWriteTimeout() *int32 {
	return s.WriteTimeout
}

func (s *CreateDomainRequestRedirect) GetXClientIp() *bool {
	return s.XClientIp
}

func (s *CreateDomainRequestRedirect) GetXTrueIp() *bool {
	return s.XTrueIp
}

func (s *CreateDomainRequestRedirect) GetXffProto() *bool {
	return s.XffProto
}

func (s *CreateDomainRequestRedirect) SetBackendConfig(v []*CreateDomainRequestRedirectBackendConfig) *CreateDomainRequestRedirect {
	s.BackendConfig = v
	return s
}

func (s *CreateDomainRequestRedirect) SetBackendPorts(v []*CreateDomainRequestRedirectBackendPorts) *CreateDomainRequestRedirect {
	s.BackendPorts = v
	return s
}

func (s *CreateDomainRequestRedirect) SetBackends(v []*string) *CreateDomainRequestRedirect {
	s.Backends = v
	return s
}

func (s *CreateDomainRequestRedirect) SetBackupBackends(v []*string) *CreateDomainRequestRedirect {
	s.BackupBackends = v
	return s
}

func (s *CreateDomainRequestRedirect) SetCnameEnabled(v bool) *CreateDomainRequestRedirect {
	s.CnameEnabled = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetConnectTimeout(v int32) *CreateDomainRequestRedirect {
	s.ConnectTimeout = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetFocusHttpBackend(v bool) *CreateDomainRequestRedirect {
	s.FocusHttpBackend = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetHttp2Origin(v bool) *CreateDomainRequestRedirect {
	s.Http2Origin = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetHttp2OriginMaxConcurrency(v int32) *CreateDomainRequestRedirect {
	s.Http2OriginMaxConcurrency = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetKeepalive(v bool) *CreateDomainRequestRedirect {
	s.Keepalive = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetKeepaliveRequests(v int32) *CreateDomainRequestRedirect {
	s.KeepaliveRequests = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetKeepaliveTimeout(v int32) *CreateDomainRequestRedirect {
	s.KeepaliveTimeout = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetLoadbalance(v string) *CreateDomainRequestRedirect {
	s.Loadbalance = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetMaxBodySize(v int32) *CreateDomainRequestRedirect {
	s.MaxBodySize = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetProxyProtocol(v bool) *CreateDomainRequestRedirect {
	s.ProxyProtocol = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetReadTimeout(v int32) *CreateDomainRequestRedirect {
	s.ReadTimeout = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetRequestHeaders(v []*CreateDomainRequestRedirectRequestHeaders) *CreateDomainRequestRedirect {
	s.RequestHeaders = v
	return s
}

func (s *CreateDomainRequestRedirect) SetRetry(v bool) *CreateDomainRequestRedirect {
	s.Retry = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetRoutingRules(v string) *CreateDomainRequestRedirect {
	s.RoutingRules = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetSniEnabled(v bool) *CreateDomainRequestRedirect {
	s.SniEnabled = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetSniHost(v string) *CreateDomainRequestRedirect {
	s.SniHost = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetWLProxyClientIp(v bool) *CreateDomainRequestRedirect {
	s.WLProxyClientIp = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetWebServerType(v bool) *CreateDomainRequestRedirect {
	s.WebServerType = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetWriteTimeout(v int32) *CreateDomainRequestRedirect {
	s.WriteTimeout = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetXClientIp(v bool) *CreateDomainRequestRedirect {
	s.XClientIp = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetXTrueIp(v bool) *CreateDomainRequestRedirect {
	s.XTrueIp = &v
	return s
}

func (s *CreateDomainRequestRedirect) SetXffProto(v bool) *CreateDomainRequestRedirect {
	s.XffProto = &v
	return s
}

func (s *CreateDomainRequestRedirect) Validate() error {
	if s.BackendConfig != nil {
		for _, item := range s.BackendConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.BackendPorts != nil {
		for _, item := range s.BackendPorts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RequestHeaders != nil {
		for _, item := range s.RequestHeaders {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateDomainRequestRedirectBackendConfig struct {
	// The origin server.
	//
	// example:
	//
	// 1.1.XX.XX
	Backend *string `json:"Backend,omitempty" xml:"Backend,omitempty"`
	// The weight.
	//
	// example:
	//
	// 1
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
}

func (s CreateDomainRequestRedirectBackendConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequestRedirectBackendConfig) GoString() string {
	return s.String()
}

func (s *CreateDomainRequestRedirectBackendConfig) GetBackend() *string {
	return s.Backend
}

func (s *CreateDomainRequestRedirectBackendConfig) GetWeight() *int32 {
	return s.Weight
}

func (s *CreateDomainRequestRedirectBackendConfig) SetBackend(v string) *CreateDomainRequestRedirectBackendConfig {
	s.Backend = &v
	return s
}

func (s *CreateDomainRequestRedirectBackendConfig) SetWeight(v int32) *CreateDomainRequestRedirectBackendConfig {
	s.Weight = &v
	return s
}

func (s *CreateDomainRequestRedirectBackendConfig) Validate() error {
	return dara.Validate(s)
}

type CreateDomainRequestRedirectBackendPorts struct {
	// The back-to-origin port.
	//
	// example:
	//
	// 80
	BackendPort *int32 `json:"BackendPort,omitempty" xml:"BackendPort,omitempty"`
	// The listening port.
	//
	// example:
	//
	// 80
	ListenPort *int32 `json:"ListenPort,omitempty" xml:"ListenPort,omitempty"`
	// The protocol of the listening port. Valid values:
	//
	// - **http**: The protocol of the listening port is HTTP.
	//
	// - **https**: The protocol of the listening port is HTTPS.
	//
	// example:
	//
	// http
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
}

func (s CreateDomainRequestRedirectBackendPorts) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequestRedirectBackendPorts) GoString() string {
	return s.String()
}

func (s *CreateDomainRequestRedirectBackendPorts) GetBackendPort() *int32 {
	return s.BackendPort
}

func (s *CreateDomainRequestRedirectBackendPorts) GetListenPort() *int32 {
	return s.ListenPort
}

func (s *CreateDomainRequestRedirectBackendPorts) GetProtocol() *string {
	return s.Protocol
}

func (s *CreateDomainRequestRedirectBackendPorts) SetBackendPort(v int32) *CreateDomainRequestRedirectBackendPorts {
	s.BackendPort = &v
	return s
}

func (s *CreateDomainRequestRedirectBackendPorts) SetListenPort(v int32) *CreateDomainRequestRedirectBackendPorts {
	s.ListenPort = &v
	return s
}

func (s *CreateDomainRequestRedirectBackendPorts) SetProtocol(v string) *CreateDomainRequestRedirectBackendPorts {
	s.Protocol = &v
	return s
}

func (s *CreateDomainRequestRedirectBackendPorts) Validate() error {
	return dara.Validate(s)
}

type CreateDomainRequestRedirectRequestHeaders struct {
	// The specified custom request header field.
	//
	// example:
	//
	// aaa
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value set for the custom request header field.
	//
	// example:
	//
	// bbb
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateDomainRequestRedirectRequestHeaders) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequestRedirectRequestHeaders) GoString() string {
	return s.String()
}

func (s *CreateDomainRequestRedirectRequestHeaders) GetKey() *string {
	return s.Key
}

func (s *CreateDomainRequestRedirectRequestHeaders) GetValue() *string {
	return s.Value
}

func (s *CreateDomainRequestRedirectRequestHeaders) SetKey(v string) *CreateDomainRequestRedirectRequestHeaders {
	s.Key = &v
	return s
}

func (s *CreateDomainRequestRedirectRequestHeaders) SetValue(v string) *CreateDomainRequestRedirectRequestHeaders {
	s.Value = &v
	return s
}

func (s *CreateDomainRequestRedirectRequestHeaders) Validate() error {
	return dara.Validate(s)
}

type CreateDomainRequestTag struct {
	// The tag key.
	//
	// example:
	//
	// Tagkey1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// TagValue1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateDomainRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequestTag) GoString() string {
	return s.String()
}

func (s *CreateDomainRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateDomainRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateDomainRequestTag) SetKey(v string) *CreateDomainRequestTag {
	s.Key = &v
	return s
}

func (s *CreateDomainRequestTag) SetValue(v string) *CreateDomainRequestTag {
	s.Value = &v
	return s
}

func (s *CreateDomainRequestTag) Validate() error {
	return dara.Validate(s)
}
