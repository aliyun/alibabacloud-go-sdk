// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v *DescribeDomainResponseBodyDomain) *DescribeDomainResponseBody
	GetDomain() *DescribeDomainResponseBodyDomain
	SetRequestId(v string) *DescribeDomainResponseBody
	GetRequestId() *string
}

type DescribeDomainResponseBody struct {
	// The configuration information of the domain name.
	Domain *DescribeDomainResponseBodyDomain `json:"Domain,omitempty" xml:"Domain,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// D827FCFE-90A7-4330-9326-D33C8B4C7726
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeDomainResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDomainResponseBody) GetDomain() *DescribeDomainResponseBodyDomain {
	return s.Domain
}

func (s *DescribeDomainResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDomainResponseBody) SetDomain(v *DescribeDomainResponseBodyDomain) *DescribeDomainResponseBody {
	s.Domain = v
	return s
}

func (s *DescribeDomainResponseBody) SetRequestId(v string) *DescribeDomainResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDomainResponseBody) Validate() error {
	if s.Domain != nil {
		if err := s.Domain.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDomainResponseBodyDomain struct {
	// The method that WAF uses to obtain the actual IP address of the client. Valid values:
	//
	// - **0**: WAF reads the first value of the X-Forwarded-For (XFF) field in the request header as the client IP address.
	//
	// - **1**: WAF reads the value of a custom field that you specified in the request header as the client IP address.
	//
	// > This parameter is returned only when **IsAccessProduct*	- is set to **1*	- (which indicates that another Layer 7 proxy service is configured in front of WAF).
	//
	// example:
	//
	// 1
	AccessHeaderMode *int32 `json:"AccessHeaderMode,omitempty" xml:"AccessHeaderMode,omitempty"`
	// The list of custom fields used to obtain the client IP address.
	//
	// > This parameter is returned only when **AccessHeaderMode*	- is set to **1*	- (which indicates that WAF reads the value of a custom field that you specified in the request header as the client IP address).
	AccessHeaders []*string `json:"AccessHeaders,omitempty" xml:"AccessHeaders,omitempty" type:"Repeated"`
	// The Website Config method. Valid values:
	//
	// - **waf-cloud-dns**: CNAME record.
	//
	// - **waf-cloud-native**: transparent proxy mode.
	//
	// example:
	//
	// waf-cloud-dns
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The list of configurations for transparent proxy mode.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-native*	- (which indicates that the domain name is added to WAF in transparent proxy mode).
	CloudNativeInstances []*DescribeDomainResponseBodyDomainCloudNativeInstances `json:"CloudNativeInstances,omitempty" xml:"CloudNativeInstances,omitempty" type:"Repeated"`
	// The type of the cluster that corresponds to the WAF instance. Valid values:
	//
	// - **0**: physical cluster.
	//
	// - **1**: virtual cluster, which is a WAF exclusive cluster.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	//
	// example:
	//
	// 0
	ClusterType *int32 `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	// The CNAME address assigned by WAF to the domain name.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	//
	// example:
	//
	// kdmqyi3ck7xogegxpiyfpb0fj21mgkxn.****.com
	Cname *string `json:"Cname,omitempty" xml:"Cname,omitempty"`
	// The connection timeout period of the WAF cluster. Unit: seconds.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	//
	// example:
	//
	// 5
	ConnectionTime *int32 `json:"ConnectionTime,omitempty" xml:"ConnectionTime,omitempty"`
	// The list of HTTP/2 ports.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record) and **HttpsPort*	- is not empty (which indicates that the domain name uses the HTTPS protocol).
	Http2Port []*int32 `json:"Http2Port,omitempty" xml:"Http2Port,omitempty" type:"Repeated"`
	// The list of HTTP ports.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	HttpPort []*int32 `json:"HttpPort,omitempty" xml:"HttpPort,omitempty" type:"Repeated"`
	// Specifies whether the HTTP back-to-origin feature is enabled. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record) and **HttpsPort*	- is not empty (which indicates that the domain name uses the HTTPS protocol).
	//
	// example:
	//
	// 0
	HttpToUserIp *int32 `json:"HttpToUserIp,omitempty" xml:"HttpToUserIp,omitempty"`
	// The list of HTTPS ports.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	HttpsPort []*int32 `json:"HttpsPort,omitempty" xml:"HttpsPort,omitempty" type:"Repeated"`
	// Specifies whether HTTPS force redirect is enabled. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record) and **HttpsPort*	- is not empty (which indicates that the domain name uses the HTTPS protocol).
	//
	// example:
	//
	// 0
	HttpsRedirect *int32 `json:"HttpsRedirect,omitempty" xml:"HttpsRedirect,omitempty"`
	// Specifies whether protocol follow for IPv4 back-to-origin and origin fetch over IPv6 is enabled. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	//
	// example:
	//
	// 1
	IpFollowStatus *int32 `json:"IpFollowStatus,omitempty" xml:"IpFollowStatus,omitempty"`
	// Specifies whether another Layer 7 proxy, such as Anti-DDoS Pro or CDN, is configured in front of WAF for the domain name. This indicates whether client access traffic is forwarded by another Layer 7 proxy before it reaches WAF. Valid values:
	//
	// - **0**: no.
	//
	// - **1**: yes.
	//
	// example:
	//
	// 1
	IsAccessProduct *int32 `json:"IsAccessProduct,omitempty" xml:"IsAccessProduct,omitempty"`
	// Specifies whether to maintain persistent connections. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// true
	Keepalive *bool `json:"Keepalive,omitempty" xml:"Keepalive,omitempty"`
	// The number of requests that reuse a persistent connection. Valid values: 60 to 1000. Unit: requests.
	//
	// > This parameter specifies the number of requests that can reuse a persistent connection after persistent connections are enabled.
	//
	// example:
	//
	// 1000
	KeepaliveRequests *int32 `json:"KeepaliveRequests,omitempty" xml:"KeepaliveRequests,omitempty"`
	// The timeout period for idle persistent connections. Valid values: 1 to 60. Default value: 15. Unit: seconds.
	//
	// > This parameter specifies the idle time after which a reused persistent connection is released.
	//
	// example:
	//
	// 15
	KeepaliveTimeout *int32 `json:"KeepaliveTimeout,omitempty" xml:"KeepaliveTimeout,omitempty"`
	// The load balancing algorithm used for back-to-origin routing. Valid values:
	//
	// - **0**: IP hash algorithm.
	//
	// - **1**: round-robin algorithm.
	//
	// - **2**: least time algorithm.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	//
	// example:
	//
	// 2
	LoadBalancing *int32 `json:"LoadBalancing,omitempty" xml:"LoadBalancing,omitempty"`
	// The traffic marking field and value of the domain name, which are used to mark the traffic processed by WAF.
	//
	// > This parameter is returned only when the traffic marking feature is enabled for the domain name.
	LogHeaders []*DescribeDomainResponseBodyDomainLogHeaders `json:"LogHeaders,omitempty" xml:"LogHeaders,omitempty" type:"Repeated"`
	// The read connection timeout period of the WAF cluster. Unit: seconds.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	//
	// example:
	//
	// 120
	ReadTime *int32 `json:"ReadTime,omitempty" xml:"ReadTime,omitempty"`
	// The ID of the resource group to which the WAF instance belongs.
	//
	// example:
	//
	// rg-acfm2mkrunv****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// Specifies whether to retry when WAF fails to forward requests to the origin server. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// false
	Retry *bool `json:"Retry,omitempty" xml:"Retry,omitempty"`
	// The custom value of the SNI extension field. An empty value indicates that no custom SNI value is specified, and the value of the **Host*	- field in the request header is used as the value of the SNI extension field by default.
	//
	// > This parameter is returned only when **SniStatus*	- is set to **1*	- (which indicates that back-to-origin SNI is enabled).
	//
	// example:
	//
	// waf.example.com
	SniHost *string `json:"SniHost,omitempty" xml:"SniHost,omitempty"`
	// Specifies whether back-to-origin SNI is enabled. Back-to-origin SNI indicates that when WAF forwards client requests to the origin server and performs a TLS handshake with the origin server, WAF specifies the host to be accessed by using the Server Name Indication (SNI) extension field and establishes an HTTPS connection to the host. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record) and **HttpsPort*	- is not empty (which indicates that the domain name uses the HTTPS protocol).
	//
	// example:
	//
	// 1
	SniStatus *int32 `json:"SniStatus,omitempty" xml:"SniStatus,omitempty"`
	// The address of the origin server.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	SourceIps []*string `json:"SourceIps,omitempty" xml:"SourceIps,omitempty" type:"Repeated"`
	// The version of the current domain name configuration.
	//
	// example:
	//
	// 40
	Version *int64 `json:"Version,omitempty" xml:"Version,omitempty"`
	// The write connection timeout period of the WAF cluster. Unit: seconds.
	//
	// > This parameter is returned only when **AccessType*	- is set to **waf-cloud-dns*	- (which indicates that the domain name is added to WAF by using the CNAME record).
	//
	// example:
	//
	// 120
	WriteTime *int32 `json:"WriteTime,omitempty" xml:"WriteTime,omitempty"`
}

func (s DescribeDomainResponseBodyDomain) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainResponseBodyDomain) GoString() string {
	return s.String()
}

func (s *DescribeDomainResponseBodyDomain) GetAccessHeaderMode() *int32 {
	return s.AccessHeaderMode
}

func (s *DescribeDomainResponseBodyDomain) GetAccessHeaders() []*string {
	return s.AccessHeaders
}

func (s *DescribeDomainResponseBodyDomain) GetAccessType() *string {
	return s.AccessType
}

func (s *DescribeDomainResponseBodyDomain) GetCloudNativeInstances() []*DescribeDomainResponseBodyDomainCloudNativeInstances {
	return s.CloudNativeInstances
}

func (s *DescribeDomainResponseBodyDomain) GetClusterType() *int32 {
	return s.ClusterType
}

func (s *DescribeDomainResponseBodyDomain) GetCname() *string {
	return s.Cname
}

func (s *DescribeDomainResponseBodyDomain) GetConnectionTime() *int32 {
	return s.ConnectionTime
}

func (s *DescribeDomainResponseBodyDomain) GetHttp2Port() []*int32 {
	return s.Http2Port
}

func (s *DescribeDomainResponseBodyDomain) GetHttpPort() []*int32 {
	return s.HttpPort
}

func (s *DescribeDomainResponseBodyDomain) GetHttpToUserIp() *int32 {
	return s.HttpToUserIp
}

func (s *DescribeDomainResponseBodyDomain) GetHttpsPort() []*int32 {
	return s.HttpsPort
}

func (s *DescribeDomainResponseBodyDomain) GetHttpsRedirect() *int32 {
	return s.HttpsRedirect
}

func (s *DescribeDomainResponseBodyDomain) GetIpFollowStatus() *int32 {
	return s.IpFollowStatus
}

func (s *DescribeDomainResponseBodyDomain) GetIsAccessProduct() *int32 {
	return s.IsAccessProduct
}

func (s *DescribeDomainResponseBodyDomain) GetKeepalive() *bool {
	return s.Keepalive
}

func (s *DescribeDomainResponseBodyDomain) GetKeepaliveRequests() *int32 {
	return s.KeepaliveRequests
}

func (s *DescribeDomainResponseBodyDomain) GetKeepaliveTimeout() *int32 {
	return s.KeepaliveTimeout
}

func (s *DescribeDomainResponseBodyDomain) GetLoadBalancing() *int32 {
	return s.LoadBalancing
}

func (s *DescribeDomainResponseBodyDomain) GetLogHeaders() []*DescribeDomainResponseBodyDomainLogHeaders {
	return s.LogHeaders
}

func (s *DescribeDomainResponseBodyDomain) GetReadTime() *int32 {
	return s.ReadTime
}

func (s *DescribeDomainResponseBodyDomain) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDomainResponseBodyDomain) GetRetry() *bool {
	return s.Retry
}

func (s *DescribeDomainResponseBodyDomain) GetSniHost() *string {
	return s.SniHost
}

func (s *DescribeDomainResponseBodyDomain) GetSniStatus() *int32 {
	return s.SniStatus
}

func (s *DescribeDomainResponseBodyDomain) GetSourceIps() []*string {
	return s.SourceIps
}

func (s *DescribeDomainResponseBodyDomain) GetVersion() *int64 {
	return s.Version
}

func (s *DescribeDomainResponseBodyDomain) GetWriteTime() *int32 {
	return s.WriteTime
}

func (s *DescribeDomainResponseBodyDomain) SetAccessHeaderMode(v int32) *DescribeDomainResponseBodyDomain {
	s.AccessHeaderMode = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetAccessHeaders(v []*string) *DescribeDomainResponseBodyDomain {
	s.AccessHeaders = v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetAccessType(v string) *DescribeDomainResponseBodyDomain {
	s.AccessType = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetCloudNativeInstances(v []*DescribeDomainResponseBodyDomainCloudNativeInstances) *DescribeDomainResponseBodyDomain {
	s.CloudNativeInstances = v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetClusterType(v int32) *DescribeDomainResponseBodyDomain {
	s.ClusterType = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetCname(v string) *DescribeDomainResponseBodyDomain {
	s.Cname = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetConnectionTime(v int32) *DescribeDomainResponseBodyDomain {
	s.ConnectionTime = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetHttp2Port(v []*int32) *DescribeDomainResponseBodyDomain {
	s.Http2Port = v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetHttpPort(v []*int32) *DescribeDomainResponseBodyDomain {
	s.HttpPort = v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetHttpToUserIp(v int32) *DescribeDomainResponseBodyDomain {
	s.HttpToUserIp = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetHttpsPort(v []*int32) *DescribeDomainResponseBodyDomain {
	s.HttpsPort = v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetHttpsRedirect(v int32) *DescribeDomainResponseBodyDomain {
	s.HttpsRedirect = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetIpFollowStatus(v int32) *DescribeDomainResponseBodyDomain {
	s.IpFollowStatus = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetIsAccessProduct(v int32) *DescribeDomainResponseBodyDomain {
	s.IsAccessProduct = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetKeepalive(v bool) *DescribeDomainResponseBodyDomain {
	s.Keepalive = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetKeepaliveRequests(v int32) *DescribeDomainResponseBodyDomain {
	s.KeepaliveRequests = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetKeepaliveTimeout(v int32) *DescribeDomainResponseBodyDomain {
	s.KeepaliveTimeout = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetLoadBalancing(v int32) *DescribeDomainResponseBodyDomain {
	s.LoadBalancing = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetLogHeaders(v []*DescribeDomainResponseBodyDomainLogHeaders) *DescribeDomainResponseBodyDomain {
	s.LogHeaders = v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetReadTime(v int32) *DescribeDomainResponseBodyDomain {
	s.ReadTime = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetResourceGroupId(v string) *DescribeDomainResponseBodyDomain {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetRetry(v bool) *DescribeDomainResponseBodyDomain {
	s.Retry = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetSniHost(v string) *DescribeDomainResponseBodyDomain {
	s.SniHost = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetSniStatus(v int32) *DescribeDomainResponseBodyDomain {
	s.SniStatus = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetSourceIps(v []*string) *DescribeDomainResponseBodyDomain {
	s.SourceIps = v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetVersion(v int64) *DescribeDomainResponseBodyDomain {
	s.Version = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) SetWriteTime(v int32) *DescribeDomainResponseBodyDomain {
	s.WriteTime = &v
	return s
}

func (s *DescribeDomainResponseBodyDomain) Validate() error {
	if s.CloudNativeInstances != nil {
		for _, item := range s.CloudNativeInstances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.LogHeaders != nil {
		for _, item := range s.LogHeaders {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDomainResponseBodyDomainCloudNativeInstances struct {
	// The type of the cloud service instance. Valid values:
	//
	// - **SLB**: Classic Load Balancing (CLB) instance.
	//
	// - **ECS**: cloud server ECS instance.
	//
	// - **ALB**: Application Load Balancing (ALB) instance.
	//
	// example:
	//
	// ALB
	CloudNativeProductName *string `json:"CloudNativeProductName,omitempty" xml:"CloudNativeProductName,omitempty"`
	// The list of public IP addresses of the cloud service instance.
	//
	// example:
	//
	// ["39.XX.XX.197"]
	IPAddressList []*string `json:"IPAddressList,omitempty" xml:"IPAddressList,omitempty" type:"Repeated"`
	// The ID of the cloud service instance.
	//
	// example:
	//
	// alb-s65nua68wdedsp****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The list of protocol and port configurations.
	ProtocolPortConfigs []*DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs `json:"ProtocolPortConfigs,omitempty" xml:"ProtocolPortConfigs,omitempty" type:"Repeated"`
	// The type of the traffic redirection port. Valid values:
	//
	// - **SLB-L4**: traffic is redirected from a Layer 4 listening port of a Classic Load Balancing (CLB) instance to WAF for protection.
	//
	// - **SLB-L7**: traffic is redirected from a Layer 7 listening port of a CLB instance to WAF for protection.
	//
	// - **ECS**: traffic is redirected from a listening port of a cloud server ECS instance to WAF for protection.
	//
	// - **ALB**: traffic is redirected from an HTTP or HTTPS listening port of an Application Load Balancing (ALB) instance to WAF for protection.
	//
	// example:
	//
	// ALB
	RedirectionTypeName *string `json:"RedirectionTypeName,omitempty" xml:"RedirectionTypeName,omitempty"`
}

func (s DescribeDomainResponseBodyDomainCloudNativeInstances) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainResponseBodyDomainCloudNativeInstances) GoString() string {
	return s.String()
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) GetCloudNativeProductName() *string {
	return s.CloudNativeProductName
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) GetIPAddressList() []*string {
	return s.IPAddressList
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) GetProtocolPortConfigs() []*DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs {
	return s.ProtocolPortConfigs
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) GetRedirectionTypeName() *string {
	return s.RedirectionTypeName
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) SetCloudNativeProductName(v string) *DescribeDomainResponseBodyDomainCloudNativeInstances {
	s.CloudNativeProductName = &v
	return s
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) SetIPAddressList(v []*string) *DescribeDomainResponseBodyDomainCloudNativeInstances {
	s.IPAddressList = v
	return s
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) SetInstanceId(v string) *DescribeDomainResponseBodyDomainCloudNativeInstances {
	s.InstanceId = &v
	return s
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) SetProtocolPortConfigs(v []*DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs) *DescribeDomainResponseBodyDomainCloudNativeInstances {
	s.ProtocolPortConfigs = v
	return s
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) SetRedirectionTypeName(v string) *DescribeDomainResponseBodyDomainCloudNativeInstances {
	s.RedirectionTypeName = &v
	return s
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstances) Validate() error {
	if s.ProtocolPortConfigs != nil {
		for _, item := range s.ProtocolPortConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs struct {
	// The list of ports.
	//
	// example:
	//
	// [80]
	Ports []*int32 `json:"Ports,omitempty" xml:"Ports,omitempty" type:"Repeated"`
	// The protocol type. Valid values:
	//
	// - **http**: HTTP.
	//
	// - **https**: HTTPS.
	//
	// example:
	//
	// http
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
}

func (s DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs) GoString() string {
	return s.String()
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs) GetPorts() []*int32 {
	return s.Ports
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs) GetProtocol() *string {
	return s.Protocol
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs) SetPorts(v []*int32) *DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs {
	s.Ports = v
	return s
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs) SetProtocol(v string) *DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs {
	s.Protocol = &v
	return s
}

func (s *DescribeDomainResponseBodyDomainCloudNativeInstancesProtocolPortConfigs) Validate() error {
	return dara.Validate(s)
}

type DescribeDomainResponseBodyDomainLogHeaders struct {
	// The name of the traffic marking field.
	//
	// example:
	//
	// ALIWAF-TAG
	K *string `json:"k,omitempty" xml:"k,omitempty"`
	// The value of the traffic marking field.
	//
	// example:
	//
	// Yes
	V *string `json:"v,omitempty" xml:"v,omitempty"`
}

func (s DescribeDomainResponseBodyDomainLogHeaders) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainResponseBodyDomainLogHeaders) GoString() string {
	return s.String()
}

func (s *DescribeDomainResponseBodyDomainLogHeaders) GetK() *string {
	return s.K
}

func (s *DescribeDomainResponseBodyDomainLogHeaders) GetV() *string {
	return s.V
}

func (s *DescribeDomainResponseBodyDomainLogHeaders) SetK(v string) *DescribeDomainResponseBodyDomainLogHeaders {
	s.K = &v
	return s
}

func (s *DescribeDomainResponseBodyDomainLogHeaders) SetV(v string) *DescribeDomainResponseBodyDomainLogHeaders {
	s.V = &v
	return s
}

func (s *DescribeDomainResponseBodyDomainLogHeaders) Validate() error {
	return dara.Validate(s)
}
