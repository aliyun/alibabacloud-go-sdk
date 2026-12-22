// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCloudResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *CreateCloudResourceRequest
	GetDryRun() *bool
	SetInstanceId(v string) *CreateCloudResourceRequest
	GetInstanceId() *string
	SetListen(v *CreateCloudResourceRequestListen) *CreateCloudResourceRequest
	GetListen() *CreateCloudResourceRequestListen
	SetOwnerUserId(v string) *CreateCloudResourceRequest
	GetOwnerUserId() *string
	SetRedirect(v *CreateCloudResourceRequestRedirect) *CreateCloudResourceRequest
	GetRedirect() *CreateCloudResourceRequestRedirect
	SetRegionId(v string) *CreateCloudResourceRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *CreateCloudResourceRequest
	GetResourceManagerResourceGroupId() *string
	SetTag(v []*CreateCloudResourceRequestTag) *CreateCloudResourceRequest
	GetTag() []*CreateCloudResourceRequestTag
}

type CreateCloudResourceRequest struct {
	// Specifies whether to enable the dry run mode. If this parameter is not specified, a normal request is initiated. Valid values:
	//
	// - **true**: Initiates a dry run request to check whether the request meets the execution conditions without performing the specified operation. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the error code Waf.Pullin.DryRunOperation is returned.
	//
	// - **false**: Initiates a normal request. The specified operation is performed if the check succeeds.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_v3prepaid_public_cn-***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The listener configuration.
	//
	// This parameter is required.
	Listen *CreateCloudResourceRequestListen `json:"Listen,omitempty" xml:"Listen,omitempty" type:"Struct"`
	// The UID of the current resource ownership.
	//
	// example:
	//
	// 123
	OwnerUserId *string `json:"OwnerUserId,omitempty" xml:"OwnerUserId,omitempty"`
	// The forwarding configuration.
	Redirect *CreateCloudResourceRequestRedirect `json:"Redirect,omitempty" xml:"Redirect,omitempty" type:"Struct"`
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
	// The list of tags. You can add up to 20 tags.
	Tag []*CreateCloudResourceRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreateCloudResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCloudResourceRequest) GoString() string {
	return s.String()
}

func (s *CreateCloudResourceRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateCloudResourceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateCloudResourceRequest) GetListen() *CreateCloudResourceRequestListen {
	return s.Listen
}

func (s *CreateCloudResourceRequest) GetOwnerUserId() *string {
	return s.OwnerUserId
}

func (s *CreateCloudResourceRequest) GetRedirect() *CreateCloudResourceRequestRedirect {
	return s.Redirect
}

func (s *CreateCloudResourceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateCloudResourceRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *CreateCloudResourceRequest) GetTag() []*CreateCloudResourceRequestTag {
	return s.Tag
}

func (s *CreateCloudResourceRequest) SetDryRun(v bool) *CreateCloudResourceRequest {
	s.DryRun = &v
	return s
}

func (s *CreateCloudResourceRequest) SetInstanceId(v string) *CreateCloudResourceRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateCloudResourceRequest) SetListen(v *CreateCloudResourceRequestListen) *CreateCloudResourceRequest {
	s.Listen = v
	return s
}

func (s *CreateCloudResourceRequest) SetOwnerUserId(v string) *CreateCloudResourceRequest {
	s.OwnerUserId = &v
	return s
}

func (s *CreateCloudResourceRequest) SetRedirect(v *CreateCloudResourceRequestRedirect) *CreateCloudResourceRequest {
	s.Redirect = v
	return s
}

func (s *CreateCloudResourceRequest) SetRegionId(v string) *CreateCloudResourceRequest {
	s.RegionId = &v
	return s
}

func (s *CreateCloudResourceRequest) SetResourceManagerResourceGroupId(v string) *CreateCloudResourceRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *CreateCloudResourceRequest) SetTag(v []*CreateCloudResourceRequestTag) *CreateCloudResourceRequest {
	s.Tag = v
	return s
}

func (s *CreateCloudResourceRequest) Validate() error {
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

type CreateCloudResourceRequestListen struct {
	// The list of certificate IDs.
	Certificates []*CreateCloudResourceRequestListenCertificates `json:"Certificates,omitempty" xml:"Certificates,omitempty" type:"Repeated"`
	// The type of cipher suite to add. This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses HTTPS. Valid values:
	//
	// - **1**: adds all cipher suites.
	//
	// - **2**: adds strong cipher suites. This value is available only when **TLSVersion*	- is set to **tlsv1.2**.
	//
	// - **99**: adds custom cipher suites. This value is available only when **TLSVersion*	- is not set to tlsv1.3.
	//
	// example:
	//
	// 1
	CipherSuite *int32 `json:"CipherSuite,omitempty" xml:"CipherSuite,omitempty"`
	// The specific custom cipher suites to add. This parameter is used only when **CipherSuite*	- is set to **99**.
	CustomCiphers []*string `json:"CustomCiphers,omitempty" xml:"CustomCiphers,omitempty" type:"Repeated"`
	// The domain name that is onboarded to WAF.
	//
	// > This parameter is required only when the cloud service type is ddos. For other service types, leave this parameter empty.
	//
	// > For the applicable scope of domain names, see the Anti-DDoS onboarding document listed in the operation description.
	//
	// example:
	//
	// www.c**sw.net
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Specifies whether to support TLS 1.3. Valid values:
	//
	// - **true**: supports TLS 1.3.
	//
	// - **false**: does not support TLS 1.3.
	//
	// > This parameter is used only when HttpsPorts is not empty, which indicates that the domain name uses HTTPS. When TLSVersion is set to tlsv1.3, this parameter must be set to true.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	EnableTLSv3 *bool `json:"EnableTLSv3,omitempty" xml:"EnableTLSv3,omitempty"`
	// Specifies whether to enable HTTP/2. This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses HTTPS. Valid values:
	//
	// - **true**: enables HTTP/2.
	//
	// - **false*	- (default): disables HTTP/2.
	//
	// example:
	//
	// true
	Http2Enabled *bool `json:"Http2Enabled,omitempty" xml:"Http2Enabled,omitempty"`
	// The port of the cloud service that is onboarded to WAF.
	//
	// example:
	//
	// 80
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The protocol type.
	//
	// example:
	//
	// http
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The ID of the cloud service instance.
	//
	// > The instance must meet the applicable scope for onboarding the corresponding cloud service, such as instance specifications and region. For more information, see the onboarding document for the corresponding service listed in the operation description.
	//
	// >
	//
	// > This parameter is required when **ResourceProduct*	- is set to **ecs**, **clb4**, **clb7**, or **nlb**.
	//
	// example:
	//
	// lb-bp1*****
	ResourceInstanceId *string `json:"ResourceInstanceId,omitempty" xml:"ResourceInstanceId,omitempty"`
	// The type of the cloud service.
	//
	// This parameter is required.
	//
	// example:
	//
	// clb4
	ResourceProduct *string `json:"ResourceProduct,omitempty" xml:"ResourceProduct,omitempty"`
	// Instance ID of the region where the cloud service resides.
	//
	//
	//
	// > This parameter is required when instance ID of the instance to be onboarded is not synchronized to WAF.
	//
	// > You can call the [SyncProductInstance](https://help.aliyun.com/document_detail/2743902.html) operation to synchronize ECS, CLB, and NLB assets, and call the [DescribeProductInstances](https://help.aliyun.com/document_detail/2743168.html) operation to query the synchronized cloud service assets and their region IDs.
	//
	// example:
	//
	// cn-hangzhou
	ResourceRegionId *string `json:"ResourceRegionId,omitempty" xml:"ResourceRegionId,omitempty"`
	// The TLS version to add. This parameter is used only when **HttpsPorts*	- is not empty, which indicates that the domain name uses HTTPS. Valid values:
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
}

func (s CreateCloudResourceRequestListen) String() string {
	return dara.Prettify(s)
}

func (s CreateCloudResourceRequestListen) GoString() string {
	return s.String()
}

func (s *CreateCloudResourceRequestListen) GetCertificates() []*CreateCloudResourceRequestListenCertificates {
	return s.Certificates
}

func (s *CreateCloudResourceRequestListen) GetCipherSuite() *int32 {
	return s.CipherSuite
}

func (s *CreateCloudResourceRequestListen) GetCustomCiphers() []*string {
	return s.CustomCiphers
}

func (s *CreateCloudResourceRequestListen) GetDomain() *string {
	return s.Domain
}

func (s *CreateCloudResourceRequestListen) GetEnableTLSv3() *bool {
	return s.EnableTLSv3
}

func (s *CreateCloudResourceRequestListen) GetHttp2Enabled() *bool {
	return s.Http2Enabled
}

func (s *CreateCloudResourceRequestListen) GetPort() *int32 {
	return s.Port
}

func (s *CreateCloudResourceRequestListen) GetProtocol() *string {
	return s.Protocol
}

func (s *CreateCloudResourceRequestListen) GetResourceInstanceId() *string {
	return s.ResourceInstanceId
}

func (s *CreateCloudResourceRequestListen) GetResourceProduct() *string {
	return s.ResourceProduct
}

func (s *CreateCloudResourceRequestListen) GetResourceRegionId() *string {
	return s.ResourceRegionId
}

func (s *CreateCloudResourceRequestListen) GetTLSVersion() *string {
	return s.TLSVersion
}

func (s *CreateCloudResourceRequestListen) SetCertificates(v []*CreateCloudResourceRequestListenCertificates) *CreateCloudResourceRequestListen {
	s.Certificates = v
	return s
}

func (s *CreateCloudResourceRequestListen) SetCipherSuite(v int32) *CreateCloudResourceRequestListen {
	s.CipherSuite = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetCustomCiphers(v []*string) *CreateCloudResourceRequestListen {
	s.CustomCiphers = v
	return s
}

func (s *CreateCloudResourceRequestListen) SetDomain(v string) *CreateCloudResourceRequestListen {
	s.Domain = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetEnableTLSv3(v bool) *CreateCloudResourceRequestListen {
	s.EnableTLSv3 = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetHttp2Enabled(v bool) *CreateCloudResourceRequestListen {
	s.Http2Enabled = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetPort(v int32) *CreateCloudResourceRequestListen {
	s.Port = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetProtocol(v string) *CreateCloudResourceRequestListen {
	s.Protocol = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetResourceInstanceId(v string) *CreateCloudResourceRequestListen {
	s.ResourceInstanceId = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetResourceProduct(v string) *CreateCloudResourceRequestListen {
	s.ResourceProduct = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetResourceRegionId(v string) *CreateCloudResourceRequestListen {
	s.ResourceRegionId = &v
	return s
}

func (s *CreateCloudResourceRequestListen) SetTLSVersion(v string) *CreateCloudResourceRequestListen {
	s.TLSVersion = &v
	return s
}

func (s *CreateCloudResourceRequestListen) Validate() error {
	if s.Certificates != nil {
		for _, item := range s.Certificates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCloudResourceRequestListenCertificates struct {
	// The certificate type for HTTPS. Valid values:
	//
	// - **default**: the default certificate.
	//
	// - **extension**: the extension certificate.
	//
	// example:
	//
	// default
	AppliedType *string `json:"AppliedType,omitempty" xml:"AppliedType,omitempty"`
	// The ID of the certificate to add.
	//
	// > You can call the [DescribeResourceInstanceCerts](https://help.aliyun.com/document_detail/2718120.html) operation to query the IDs of all SSL certificates associated with the cloud service instance.
	//
	// example:
	//
	// 123-cn-hangzhou
	CertificateId *string `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
}

func (s CreateCloudResourceRequestListenCertificates) String() string {
	return dara.Prettify(s)
}

func (s CreateCloudResourceRequestListenCertificates) GoString() string {
	return s.String()
}

func (s *CreateCloudResourceRequestListenCertificates) GetAppliedType() *string {
	return s.AppliedType
}

func (s *CreateCloudResourceRequestListenCertificates) GetCertificateId() *string {
	return s.CertificateId
}

func (s *CreateCloudResourceRequestListenCertificates) SetAppliedType(v string) *CreateCloudResourceRequestListenCertificates {
	s.AppliedType = &v
	return s
}

func (s *CreateCloudResourceRequestListenCertificates) SetCertificateId(v string) *CreateCloudResourceRequestListenCertificates {
	s.CertificateId = &v
	return s
}

func (s *CreateCloudResourceRequestListenCertificates) Validate() error {
	return dara.Validate(s)
}

type CreateCloudResourceRequestRedirect struct {
	// Specifies whether to maintain persistent connections. Valid values:
	//
	// - **true*	- (default): maintains persistent connections.
	//
	// - **false**: does not maintain persistent connections.
	//
	// example:
	//
	// true
	Keepalive *bool `json:"Keepalive,omitempty" xml:"Keepalive,omitempty"`
	// The number of requests that reuse a persistent connection. Valid values: 60 to 1000.
	//
	// > The number of requests that can be processed over a single persistent connection after persistent connections are enabled.
	//
	// example:
	//
	// 1000
	KeepaliveRequests *int32 `json:"KeepaliveRequests,omitempty" xml:"KeepaliveRequests,omitempty"`
	// The timeout period for idle persistent connections. Valid values: 10 to 3600. Default value: 3600. Unit: seconds.
	//
	// > The period of time after which an idle persistent connection is released.
	//
	// example:
	//
	// 3600
	KeepaliveTimeout *int32 `json:"KeepaliveTimeout,omitempty" xml:"KeepaliveTimeout,omitempty"`
	// The maximum size of the request body. Valid values: 2 to 10. Default value: 2. Unit: GB.
	//
	// > This parameter is supported only by the Ultimate Edition.
	//
	// example:
	//
	// 2
	MaxBodySize *int32 `json:"MaxBodySize,omitempty" xml:"MaxBodySize,omitempty"`
	// The read timeout period. Unit: seconds.
	//
	// Valid values: 1 to 3600.
	//
	// example:
	//
	// 1
	ReadTimeout *int32 `json:"ReadTimeout,omitempty" xml:"ReadTimeout,omitempty"`
	// The value format of this parameter is [**{"k":"_key_","v":"_value_"}**]. **_key_*	- specifies the custom request header field, and **_value_*	- specifies the value set for the field.
	//
	// > If the custom header field already exists in the request, the system overwrites the value of the custom field in the request with the specified traffic mark value.
	RequestHeaders []*CreateCloudResourceRequestRedirectRequestHeaders `json:"RequestHeaders,omitempty" xml:"RequestHeaders,omitempty" type:"Repeated"`
	// The write timeout period. Unit: seconds.
	//
	// Valid values: 1 to 3600.
	//
	// example:
	//
	// 1
	WriteTimeout *int32 `json:"WriteTimeout,omitempty" xml:"WriteTimeout,omitempty"`
	// The method that WAF uses to obtain the actual IP address of the client. Valid values:
	//
	// - **0**: The client access traffic is not forwarded by other Layer 7 proxies before it reaches WAF.
	//
	// - **1**: WAF reads the first value of the X-Forwarded-For (XFF) field in the request header as the client IP address.
	//
	// - **2**: WAF reads the value of the custom field that you specified in the request header as the client IP address.
	//
	// - **3**: WAF reads the Client IP address in the Proxy Protocol header as the client IP address.
	//
	// example:
	//
	// 1
	XffHeaderMode *int32 `json:"XffHeaderMode,omitempty" xml:"XffHeaderMode,omitempty"`
	// The list of custom fields used to obtain the client IP address. The format is [**"header1","header2",...**].
	//
	// > This parameter is required only when **XffHeaderMode*	- is set to 2, which indicates that WAF reads the value of the custom field that you specified in the request header as the client IP address.
	XffHeaders []*string `json:"XffHeaders,omitempty" xml:"XffHeaders,omitempty" type:"Repeated"`
	// Specifies whether to pass the WAF protocol in the X-Forwarded-Proto header. Valid values:
	//
	// - **true*	- (default): passes the WAF protocol.
	//
	// - **false**: does not pass the WAF protocol.
	//
	// example:
	//
	// true
	XffProto *bool `json:"XffProto,omitempty" xml:"XffProto,omitempty"`
}

func (s CreateCloudResourceRequestRedirect) String() string {
	return dara.Prettify(s)
}

func (s CreateCloudResourceRequestRedirect) GoString() string {
	return s.String()
}

func (s *CreateCloudResourceRequestRedirect) GetKeepalive() *bool {
	return s.Keepalive
}

func (s *CreateCloudResourceRequestRedirect) GetKeepaliveRequests() *int32 {
	return s.KeepaliveRequests
}

func (s *CreateCloudResourceRequestRedirect) GetKeepaliveTimeout() *int32 {
	return s.KeepaliveTimeout
}

func (s *CreateCloudResourceRequestRedirect) GetMaxBodySize() *int32 {
	return s.MaxBodySize
}

func (s *CreateCloudResourceRequestRedirect) GetReadTimeout() *int32 {
	return s.ReadTimeout
}

func (s *CreateCloudResourceRequestRedirect) GetRequestHeaders() []*CreateCloudResourceRequestRedirectRequestHeaders {
	return s.RequestHeaders
}

func (s *CreateCloudResourceRequestRedirect) GetWriteTimeout() *int32 {
	return s.WriteTimeout
}

func (s *CreateCloudResourceRequestRedirect) GetXffHeaderMode() *int32 {
	return s.XffHeaderMode
}

func (s *CreateCloudResourceRequestRedirect) GetXffHeaders() []*string {
	return s.XffHeaders
}

func (s *CreateCloudResourceRequestRedirect) GetXffProto() *bool {
	return s.XffProto
}

func (s *CreateCloudResourceRequestRedirect) SetKeepalive(v bool) *CreateCloudResourceRequestRedirect {
	s.Keepalive = &v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetKeepaliveRequests(v int32) *CreateCloudResourceRequestRedirect {
	s.KeepaliveRequests = &v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetKeepaliveTimeout(v int32) *CreateCloudResourceRequestRedirect {
	s.KeepaliveTimeout = &v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetMaxBodySize(v int32) *CreateCloudResourceRequestRedirect {
	s.MaxBodySize = &v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetReadTimeout(v int32) *CreateCloudResourceRequestRedirect {
	s.ReadTimeout = &v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetRequestHeaders(v []*CreateCloudResourceRequestRedirectRequestHeaders) *CreateCloudResourceRequestRedirect {
	s.RequestHeaders = v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetWriteTimeout(v int32) *CreateCloudResourceRequestRedirect {
	s.WriteTimeout = &v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetXffHeaderMode(v int32) *CreateCloudResourceRequestRedirect {
	s.XffHeaderMode = &v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetXffHeaders(v []*string) *CreateCloudResourceRequestRedirect {
	s.XffHeaders = v
	return s
}

func (s *CreateCloudResourceRequestRedirect) SetXffProto(v bool) *CreateCloudResourceRequestRedirect {
	s.XffProto = &v
	return s
}

func (s *CreateCloudResourceRequestRedirect) Validate() error {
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

type CreateCloudResourceRequestRedirectRequestHeaders struct {
	// The specified custom request header field.
	//
	// example:
	//
	// key1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value set for the custom request header field.
	//
	// example:
	//
	// value1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateCloudResourceRequestRedirectRequestHeaders) String() string {
	return dara.Prettify(s)
}

func (s CreateCloudResourceRequestRedirectRequestHeaders) GoString() string {
	return s.String()
}

func (s *CreateCloudResourceRequestRedirectRequestHeaders) GetKey() *string {
	return s.Key
}

func (s *CreateCloudResourceRequestRedirectRequestHeaders) GetValue() *string {
	return s.Value
}

func (s *CreateCloudResourceRequestRedirectRequestHeaders) SetKey(v string) *CreateCloudResourceRequestRedirectRequestHeaders {
	s.Key = &v
	return s
}

func (s *CreateCloudResourceRequestRedirectRequestHeaders) SetValue(v string) *CreateCloudResourceRequestRedirectRequestHeaders {
	s.Value = &v
	return s
}

func (s *CreateCloudResourceRequestRedirectRequestHeaders) Validate() error {
	return dara.Validate(s)
}

type CreateCloudResourceRequestTag struct {
	// The tag key.
	//
	// example:
	//
	// TagKey1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// TagValue1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateCloudResourceRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateCloudResourceRequestTag) GoString() string {
	return s.String()
}

func (s *CreateCloudResourceRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateCloudResourceRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateCloudResourceRequestTag) SetKey(v string) *CreateCloudResourceRequestTag {
	s.Key = &v
	return s
}

func (s *CreateCloudResourceRequestTag) SetValue(v string) *CreateCloudResourceRequestTag {
	s.Value = &v
	return s
}

func (s *CreateCloudResourceRequestTag) Validate() error {
	return dara.Validate(s)
}
