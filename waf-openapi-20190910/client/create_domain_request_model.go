// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDomainRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessHeaderMode(v int32) *CreateDomainRequest
	GetAccessHeaderMode() *int32
	SetAccessHeaders(v string) *CreateDomainRequest
	GetAccessHeaders() *string
	SetAccessType(v string) *CreateDomainRequest
	GetAccessType() *string
	SetCloudNativeInstances(v string) *CreateDomainRequest
	GetCloudNativeInstances() *string
	SetClusterType(v int32) *CreateDomainRequest
	GetClusterType() *int32
	SetConnectionTime(v int32) *CreateDomainRequest
	GetConnectionTime() *int32
	SetDomain(v string) *CreateDomainRequest
	GetDomain() *string
	SetHttp2Port(v string) *CreateDomainRequest
	GetHttp2Port() *string
	SetHttpPort(v string) *CreateDomainRequest
	GetHttpPort() *string
	SetHttpToUserIp(v int32) *CreateDomainRequest
	GetHttpToUserIp() *int32
	SetHttpsPort(v string) *CreateDomainRequest
	GetHttpsPort() *string
	SetHttpsRedirect(v int32) *CreateDomainRequest
	GetHttpsRedirect() *int32
	SetInstanceId(v string) *CreateDomainRequest
	GetInstanceId() *string
	SetIpFollowStatus(v int32) *CreateDomainRequest
	GetIpFollowStatus() *int32
	SetIsAccessProduct(v int32) *CreateDomainRequest
	GetIsAccessProduct() *int32
	SetKeepalive(v bool) *CreateDomainRequest
	GetKeepalive() *bool
	SetKeepaliveRequests(v int32) *CreateDomainRequest
	GetKeepaliveRequests() *int32
	SetKeepaliveTimeout(v int32) *CreateDomainRequest
	GetKeepaliveTimeout() *int32
	SetLoadBalancing(v int32) *CreateDomainRequest
	GetLoadBalancing() *int32
	SetLogHeaders(v string) *CreateDomainRequest
	GetLogHeaders() *string
	SetReadTime(v int32) *CreateDomainRequest
	GetReadTime() *int32
	SetRegionId(v string) *CreateDomainRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateDomainRequest
	GetResourceGroupId() *string
	SetRetry(v bool) *CreateDomainRequest
	GetRetry() *bool
	SetSniHost(v string) *CreateDomainRequest
	GetSniHost() *string
	SetSniStatus(v int32) *CreateDomainRequest
	GetSniStatus() *int32
	SetSourceIps(v string) *CreateDomainRequest
	GetSourceIps() *string
	SetWriteTime(v int32) *CreateDomainRequest
	GetWriteTime() *int32
}

type CreateDomainRequest struct {
	// The method that WAF uses to obtain the actual IP address of the client. Valid values:
	//
	// - **0*	- (default): WAF reads the first value of the X-Forwarded-For (XFF) header field as the client IP address.
	//
	// - **1**: WAF reads the value of a custom header field that you specify as the client IP address.
	//
	// > This parameter is required only when **IsAccessProduct*	- is set to **1**, which indicates that another Layer 7 proxy is configured in front of WAF.
	//
	// example:
	//
	// 0
	AccessHeaderMode *int32 `json:"AccessHeaderMode,omitempty" xml:"AccessHeaderMode,omitempty"`
	// The list of custom header fields used to obtain the client IP address. Specify the value in the format of `["header1","header2",...]`.
	//
	// > This parameter is required only when **AccessHeaderMode*	- is set to **1**, which indicates that WAF reads the value of a custom header field that you specify as the client IP address.
	//
	// example:
	//
	// ["X-Client-IP"]
	AccessHeaders *string `json:"AccessHeaders,omitempty" xml:"AccessHeaders,omitempty"`
	// The domain name access mode. Valid values:
	//
	// - **waf-cloud-dns*	- (default): CNAME mode.
	//
	// - **waf-cloud-native**: Transparent proxy mode.
	//
	// example:
	//
	// waf-cloud-dns
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The list of server and port configurations for transparent proxy mode. The value is a string converted from a JSON array. Each element in the JSON array is a struct that contains the following fields:
	//
	// - **ProtocolPortConfigs**: JSON array | Required | The list of protocol and port configurations. Each element in the JSON array is a struct that contains the following fields:
	//
	//     - **Ports**: Array | Required | The list of ports, in the format of `[port1,port2,...]`.
	//
	//     - **Protocol**: String | Required | The protocol type. Valid values: **http*	- and **https**.
	//
	// - **CloudNativeProductName**: String | Required | The type of the cloud service instance. Valid values: **ECS**, **SLB**, and **ALB**.
	//
	// - **RedirectionTypeName**: String | Required | The type of the traffic redirection port. Valid values: **ECS*	- (ECS port), **SLB-L4*	- (Layer 4 SLB port), **SLB-L7*	- (Layer 7 SLB port), and **ALB*	- (ALB port).
	//
	// - **InstanceId**: String | Required | The ID of the cloud service instance.
	//
	// - **IPAddressList**: Array | Required | The list of public IP addresses of the cloud service instance, in the format of `["ip1","ip2",...]`.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-native**, which indicates that the domain name is added to WAF in transparent proxy mode.
	//
	// example:
	//
	// [{"ProtocolPortConfigs":[{"Ports":[80],"Protocol":"http"}],"RedirectionTypeName":"ALB","InstanceId":"alb-s65nua68wdedsp****","IPAddressList":["182.XX.XX.113"],"CloudNativeProductName":"ALB"}]
	CloudNativeInstances *string `json:"CloudNativeInstances,omitempty" xml:"CloudNativeInstances,omitempty"`
	// The type of the WAF protection cluster. Valid values:
	//
	// - **0*	- (default): Physical cluster.
	//
	// - **1**: Virtual cluster, which refers to a WAF exclusive cluster.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode.
	//
	// example:
	//
	// 0
	ClusterType *int32 `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	// The connection timeout period for the WAF exclusive cluster. Unit: seconds.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode, and **ClusterType*	- is set to **1**, which indicates that the domain name uses a WAF exclusive cluster.
	//
	// example:
	//
	// 5
	ConnectionTime *int32 `json:"ConnectionTime,omitempty" xml:"ConnectionTime,omitempty"`
	// The domain name to be added to WAF for protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The list of HTTP/2 ports. Specify the value in the format of `[port1,port2,...]`.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode, and **HttpsPort*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// example:
	//
	// [443]
	Http2Port *string `json:"Http2Port,omitempty" xml:"Http2Port,omitempty"`
	// The list of HTTP ports. Specify the value in the format of `[port1,port2,...]`.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode. Setting this parameter indicates that the domain name uses the HTTP protocol. **HttpPort*	- and **HttpsPort*	- cannot be empty at the same time.
	//
	// example:
	//
	// [80]
	HttpPort *string `json:"HttpPort,omitempty" xml:"HttpPort,omitempty"`
	// Specifies whether to enable HTTP back-to-origin routing. After HTTP back-to-origin routing is enabled, HTTPS requests are forwarded to the origin server over HTTP. The default back-to-origin port is 80. Valid values:
	//
	// - **0*	- (default): Disabled.
	//
	// - **1**: Enabled.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode, and **HttpsPort*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// example:
	//
	// 0
	HttpToUserIp *int32 `json:"HttpToUserIp,omitempty" xml:"HttpToUserIp,omitempty"`
	// The list of HTTPS ports. Specify the value in the format of `[port1,port2,...]`.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode. Setting this parameter indicates that the domain name uses the HTTPS protocol. **HttpPort*	- and **HttpsPort*	- cannot be empty at the same time.
	//
	// example:
	//
	// [443]
	HttpsPort *string `json:"HttpsPort,omitempty" xml:"HttpsPort,omitempty"`
	// Specifies whether to enable forced HTTPS redirection. After forced redirection is enabled, HTTP requests from clients are forcibly redirected to HTTPS requests. The default redirection port is 443. Valid values:
	//
	// - **0*	- (default): Disabled.
	//
	// - **1**: Enabled.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode, and **HttpsPort*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// example:
	//
	// 0
	HttpsRedirect *int32 `json:"HttpsRedirect,omitempty" xml:"HttpsRedirect,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-7pp26f1****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// Specifies whether to enable the IPv4/IPv6 back-to-origin protocol follow feature when the origin server addresses include both IPv4 and IPv6 addresses. After this feature is enabled, WAF forwards requests from IPv4 addresses to IPv4 origin servers and requests from IPv6 addresses to IPv6 origin servers. Valid values:
	//
	// - **0*	- (default): Disabled.
	//
	// - **1**: Enabled.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode.
	//
	// example:
	//
	// 1
	IpFollowStatus *int32 `json:"IpFollowStatus,omitempty" xml:"IpFollowStatus,omitempty"`
	// Specifies whether a Layer 7 proxy, such as Anti-DDoS or CDN, is configured in front of WAF for the domain name. This parameter specifies whether client traffic is forwarded by another Layer 7 proxy before reaching WAF. Valid values:
	//
	// - **0**: No.
	//
	// - **1**: Yes.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	IsAccessProduct *int32 `json:"IsAccessProduct,omitempty" xml:"IsAccessProduct,omitempty"`
	// Specifies whether to keep persistent connections alive. Valid values:
	//
	// - **true*	- (default): Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	Keepalive *bool `json:"Keepalive,omitempty" xml:"Keepalive,omitempty"`
	// The number of requests that reuse a persistent connection. Valid values: 60 to 1000.
	//
	// > This parameter specifies the number of requests that can reuse a persistent connection after persistent connections are enabled.
	//
	// example:
	//
	// 1000
	KeepaliveRequests *int32 `json:"KeepaliveRequests,omitempty" xml:"KeepaliveRequests,omitempty"`
	// The timeout period for idle persistent connections. Valid values: 1 to 60. Default value: 15. Unit: seconds.
	//
	// > This parameter specifies the duration after which an idle persistent connection is released.
	//
	// example:
	//
	// 15
	KeepaliveTimeout *int32 `json:"KeepaliveTimeout,omitempty" xml:"KeepaliveTimeout,omitempty"`
	// The load balancing algorithm used for back-to-origin routing. Valid values:
	//
	// - **0**: IP hash.
	//
	// - **1**: Round-robin.
	//
	// - **2**: Least time.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode.
	//
	// example:
	//
	// 0
	LoadBalancing *int32 `json:"LoadBalancing,omitempty" xml:"LoadBalancing,omitempty"`
	// The traffic marking field and value for the domain name, which are used to mark traffic processed by WAF.
	//
	// The value of this parameter is in the format of `[{"k":"_key_","v":"_value_"}]`. `_key_` specifies the custom request header field, and `_value_` specifies the value of the field.
	//
	// By specifying a custom request header field and its value, WAF automatically adds the specified custom field and value to the request header as a traffic mark when the traffic of the domain name passes through WAF. This facilitates statistics collection by backend services.
	//
	// > If the custom header field already exists in the request, the system overwrites the value of the custom field in the request with the specified traffic mark value.
	//
	// example:
	//
	// [{"k":"ALIWAF-TAG","v":"Yes"}]
	LogHeaders *string `json:"LogHeaders,omitempty" xml:"LogHeaders,omitempty"`
	// The read connection timeout period for the WAF exclusive cluster. Unit: seconds.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode, and **ClusterType*	- is set to **1**, which indicates that the domain name uses a WAF exclusive cluster.
	//
	// example:
	//
	// 120
	ReadTime *int32 `json:"ReadTime,omitempty" xml:"ReadTime,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: The Chinese mainland.
	//
	// - **ap-southeast-1**: Outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the WAF instance belongs in Resource Management. Default value: empty, which indicates the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// Specifies whether to retry when WAF fails to forward requests to the origin server. Valid values:
	//
	// - **true*	- (default): Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	Retry *bool `json:"Retry,omitempty" xml:"Retry,omitempty"`
	// The custom value of the SNI extension field. If you do not set this parameter, the value of the **Host*	- field in the request header is used as the value of the SNI extension field by default.
	//
	// In most cases, you do not need to customize the SNI unless your business has special configuration requirements and you want WAF to use an SNI that is different from the actual request host in back-to-origin requests.
	//
	// > This parameter is required only when **SniStatus*	- is set to **1**, which indicates that back-to-origin SNI is enabled.
	//
	// example:
	//
	// waf.example.com
	SniHost *string `json:"SniHost,omitempty" xml:"SniHost,omitempty"`
	// Specifies whether to enable back-to-origin SNI. Back-to-origin SNI allows WAF to specify the host to be accessed through the Server Name Indication (SNI) extension field during the TLS handshake with the origin server when forwarding client requests, and establish an HTTPS connection with the host. If your origin server has multiple virtual hosts that correspond to different domain names, you must enable back-to-origin SNI. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// Back-to-origin SNI is disabled by default for WAF instances in the Chinese mainland and enabled by default for WAF instances outside the Chinese mainland.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode, and **HttpsPort*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// example:
	//
	// 1
	SniStatus *int32 `json:"SniStatus,omitempty" xml:"SniStatus,omitempty"`
	// The IP addresses of the origin server or the back-to-origin domain name for the domain name. You can specify only one of the following:
	//
	// - IP addresses of the origin server: Specify the value in the format of `["ip1","ip2",...]`. You can add up to 20 IP addresses.
	//
	// - Back-to-origin domain name: Specify the value in the format of `["domain"]`. You can specify only one domain name.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode.
	//
	// example:
	//
	// ["39.XX.XX.197"]
	SourceIps *string `json:"SourceIps,omitempty" xml:"SourceIps,omitempty"`
	// The write connection timeout period for the WAF exclusive cluster. Unit: seconds.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME mode, and **ClusterType*	- is set to **1**, which indicates that the domain name uses a WAF exclusive cluster.
	//
	// example:
	//
	// 120
	WriteTime *int32 `json:"WriteTime,omitempty" xml:"WriteTime,omitempty"`
}

func (s CreateDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequest) GoString() string {
	return s.String()
}

func (s *CreateDomainRequest) GetAccessHeaderMode() *int32 {
	return s.AccessHeaderMode
}

func (s *CreateDomainRequest) GetAccessHeaders() *string {
	return s.AccessHeaders
}

func (s *CreateDomainRequest) GetAccessType() *string {
	return s.AccessType
}

func (s *CreateDomainRequest) GetCloudNativeInstances() *string {
	return s.CloudNativeInstances
}

func (s *CreateDomainRequest) GetClusterType() *int32 {
	return s.ClusterType
}

func (s *CreateDomainRequest) GetConnectionTime() *int32 {
	return s.ConnectionTime
}

func (s *CreateDomainRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateDomainRequest) GetHttp2Port() *string {
	return s.Http2Port
}

func (s *CreateDomainRequest) GetHttpPort() *string {
	return s.HttpPort
}

func (s *CreateDomainRequest) GetHttpToUserIp() *int32 {
	return s.HttpToUserIp
}

func (s *CreateDomainRequest) GetHttpsPort() *string {
	return s.HttpsPort
}

func (s *CreateDomainRequest) GetHttpsRedirect() *int32 {
	return s.HttpsRedirect
}

func (s *CreateDomainRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateDomainRequest) GetIpFollowStatus() *int32 {
	return s.IpFollowStatus
}

func (s *CreateDomainRequest) GetIsAccessProduct() *int32 {
	return s.IsAccessProduct
}

func (s *CreateDomainRequest) GetKeepalive() *bool {
	return s.Keepalive
}

func (s *CreateDomainRequest) GetKeepaliveRequests() *int32 {
	return s.KeepaliveRequests
}

func (s *CreateDomainRequest) GetKeepaliveTimeout() *int32 {
	return s.KeepaliveTimeout
}

func (s *CreateDomainRequest) GetLoadBalancing() *int32 {
	return s.LoadBalancing
}

func (s *CreateDomainRequest) GetLogHeaders() *string {
	return s.LogHeaders
}

func (s *CreateDomainRequest) GetReadTime() *int32 {
	return s.ReadTime
}

func (s *CreateDomainRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDomainRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateDomainRequest) GetRetry() *bool {
	return s.Retry
}

func (s *CreateDomainRequest) GetSniHost() *string {
	return s.SniHost
}

func (s *CreateDomainRequest) GetSniStatus() *int32 {
	return s.SniStatus
}

func (s *CreateDomainRequest) GetSourceIps() *string {
	return s.SourceIps
}

func (s *CreateDomainRequest) GetWriteTime() *int32 {
	return s.WriteTime
}

func (s *CreateDomainRequest) SetAccessHeaderMode(v int32) *CreateDomainRequest {
	s.AccessHeaderMode = &v
	return s
}

func (s *CreateDomainRequest) SetAccessHeaders(v string) *CreateDomainRequest {
	s.AccessHeaders = &v
	return s
}

func (s *CreateDomainRequest) SetAccessType(v string) *CreateDomainRequest {
	s.AccessType = &v
	return s
}

func (s *CreateDomainRequest) SetCloudNativeInstances(v string) *CreateDomainRequest {
	s.CloudNativeInstances = &v
	return s
}

func (s *CreateDomainRequest) SetClusterType(v int32) *CreateDomainRequest {
	s.ClusterType = &v
	return s
}

func (s *CreateDomainRequest) SetConnectionTime(v int32) *CreateDomainRequest {
	s.ConnectionTime = &v
	return s
}

func (s *CreateDomainRequest) SetDomain(v string) *CreateDomainRequest {
	s.Domain = &v
	return s
}

func (s *CreateDomainRequest) SetHttp2Port(v string) *CreateDomainRequest {
	s.Http2Port = &v
	return s
}

func (s *CreateDomainRequest) SetHttpPort(v string) *CreateDomainRequest {
	s.HttpPort = &v
	return s
}

func (s *CreateDomainRequest) SetHttpToUserIp(v int32) *CreateDomainRequest {
	s.HttpToUserIp = &v
	return s
}

func (s *CreateDomainRequest) SetHttpsPort(v string) *CreateDomainRequest {
	s.HttpsPort = &v
	return s
}

func (s *CreateDomainRequest) SetHttpsRedirect(v int32) *CreateDomainRequest {
	s.HttpsRedirect = &v
	return s
}

func (s *CreateDomainRequest) SetInstanceId(v string) *CreateDomainRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateDomainRequest) SetIpFollowStatus(v int32) *CreateDomainRequest {
	s.IpFollowStatus = &v
	return s
}

func (s *CreateDomainRequest) SetIsAccessProduct(v int32) *CreateDomainRequest {
	s.IsAccessProduct = &v
	return s
}

func (s *CreateDomainRequest) SetKeepalive(v bool) *CreateDomainRequest {
	s.Keepalive = &v
	return s
}

func (s *CreateDomainRequest) SetKeepaliveRequests(v int32) *CreateDomainRequest {
	s.KeepaliveRequests = &v
	return s
}

func (s *CreateDomainRequest) SetKeepaliveTimeout(v int32) *CreateDomainRequest {
	s.KeepaliveTimeout = &v
	return s
}

func (s *CreateDomainRequest) SetLoadBalancing(v int32) *CreateDomainRequest {
	s.LoadBalancing = &v
	return s
}

func (s *CreateDomainRequest) SetLogHeaders(v string) *CreateDomainRequest {
	s.LogHeaders = &v
	return s
}

func (s *CreateDomainRequest) SetReadTime(v int32) *CreateDomainRequest {
	s.ReadTime = &v
	return s
}

func (s *CreateDomainRequest) SetRegionId(v string) *CreateDomainRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDomainRequest) SetResourceGroupId(v string) *CreateDomainRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateDomainRequest) SetRetry(v bool) *CreateDomainRequest {
	s.Retry = &v
	return s
}

func (s *CreateDomainRequest) SetSniHost(v string) *CreateDomainRequest {
	s.SniHost = &v
	return s
}

func (s *CreateDomainRequest) SetSniStatus(v int32) *CreateDomainRequest {
	s.SniStatus = &v
	return s
}

func (s *CreateDomainRequest) SetSourceIps(v string) *CreateDomainRequest {
	s.SourceIps = &v
	return s
}

func (s *CreateDomainRequest) SetWriteTime(v int32) *CreateDomainRequest {
	s.WriteTime = &v
	return s
}

func (s *CreateDomainRequest) Validate() error {
	return dara.Validate(s)
}
