// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDomainRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessHeaderMode(v int32) *ModifyDomainRequest
	GetAccessHeaderMode() *int32
	SetAccessHeaders(v string) *ModifyDomainRequest
	GetAccessHeaders() *string
	SetAccessType(v string) *ModifyDomainRequest
	GetAccessType() *string
	SetCloudNativeInstances(v string) *ModifyDomainRequest
	GetCloudNativeInstances() *string
	SetClusterType(v int32) *ModifyDomainRequest
	GetClusterType() *int32
	SetConnectionTime(v int32) *ModifyDomainRequest
	GetConnectionTime() *int32
	SetDomain(v string) *ModifyDomainRequest
	GetDomain() *string
	SetHttp2Port(v string) *ModifyDomainRequest
	GetHttp2Port() *string
	SetHttpPort(v string) *ModifyDomainRequest
	GetHttpPort() *string
	SetHttpToUserIp(v int32) *ModifyDomainRequest
	GetHttpToUserIp() *int32
	SetHttpsPort(v string) *ModifyDomainRequest
	GetHttpsPort() *string
	SetHttpsRedirect(v int32) *ModifyDomainRequest
	GetHttpsRedirect() *int32
	SetInstanceId(v string) *ModifyDomainRequest
	GetInstanceId() *string
	SetIpFollowStatus(v int32) *ModifyDomainRequest
	GetIpFollowStatus() *int32
	SetIsAccessProduct(v int32) *ModifyDomainRequest
	GetIsAccessProduct() *int32
	SetKeepalive(v bool) *ModifyDomainRequest
	GetKeepalive() *bool
	SetKeepaliveRequests(v int32) *ModifyDomainRequest
	GetKeepaliveRequests() *int32
	SetKeepaliveTimeout(v int32) *ModifyDomainRequest
	GetKeepaliveTimeout() *int32
	SetLoadBalancing(v int32) *ModifyDomainRequest
	GetLoadBalancing() *int32
	SetLogHeaders(v string) *ModifyDomainRequest
	GetLogHeaders() *string
	SetReadTime(v int32) *ModifyDomainRequest
	GetReadTime() *int32
	SetRegionId(v string) *ModifyDomainRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ModifyDomainRequest
	GetResourceGroupId() *string
	SetRetry(v bool) *ModifyDomainRequest
	GetRetry() *bool
	SetSniHost(v string) *ModifyDomainRequest
	GetSniHost() *string
	SetSniStatus(v int32) *ModifyDomainRequest
	GetSniStatus() *int32
	SetSourceIps(v string) *ModifyDomainRequest
	GetSourceIps() *string
	SetWriteTime(v int32) *ModifyDomainRequest
	GetWriteTime() *int32
}

type ModifyDomainRequest struct {
	// The method that WAF uses to obtain the actual IP address of the client. Valid values:
	//
	// - **0*	- (default): WAF reads the first value of the X-Forwarded-For (XFF) header field as the client IP address.
	//
	// - **1**: WAF reads the value of a custom header field that you specify as the client IP address.
	//
	// > This parameter is required only when **IsAccessProduct*	- is set to **1**, which indicates that a Layer 7 proxy is configured in front of WAF.
	//
	// example:
	//
	// 0
	AccessHeaderMode *int32 `json:"AccessHeaderMode,omitempty" xml:"AccessHeaderMode,omitempty"`
	// The list of custom header fields used to obtain the client IP address. Specify the fields in the `["header1","header2",...]` format.
	//
	// > This parameter is required only when **AccessHeaderMode*	- is set to **1**, which indicates that WAF reads the value of a custom header field that you specify as the client IP address.
	//
	// example:
	//
	// ["X-Client-IP"]
	AccessHeaders *string `json:"AccessHeaders,omitempty" xml:"AccessHeaders,omitempty"`
	// The access mode of the domain name. Valid values:
	//
	// - **waf-cloud-dns*	- (default): CNAME record mode.
	//
	// - **waf-cloud-native**: transparent proxy mode.
	//
	// example:
	//
	// waf-cloud-dns
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The list of server and port configurations for transparent proxy mode. The value is a string that represents a JSON array. Each element in the JSON array is a struct that contains the following fields:
	//
	// - **ProtocolPortConfigs**: JSON array | Required | The list of protocol and port configurations. Each element in the JSON array is a struct that contains the following fields:
	//
	//     - **Ports**: Array | Required | The list of ports. Specify the ports in the `[port1,port2,...]` format.
	//
	//     - **Protocol**: String | Required | The protocol type. Valid values: **http*	- and **https**.
	//
	// - **CloudNativeProductName**: String | Required | The type of the cloud service instance. Valid values: **ECS**, **SLB**, and **ALB**.
	//
	// - **RedirectionTypeName**: String | Required | The type of the traffic redirection port. Valid values: **ECS*	- (ECS port), **SLB-L4*	- (Layer 4 SLB port), **SLB-L7*	- (Layer 7 SLB port), and **ALB*	- (ALB port).
	//
	// - **InstanceId**: String | Required | The ID of the cloud service instance.
	//
	// - **IPAddressList**: Array | Required | The list of public IP addresses of the cloud service instance. Specify the IP addresses in the `["ip1","ip2",...]` format.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-native**, which indicates that the domain name is added to WAF in transparent proxy mode.
	//
	// example:
	//
	// [{"ProtocolPortConfigs":[{"Ports":[80],"Protocol":"http"}],"RedirectionTypeName":"ALB","InstanceId":"alb-s65nua68wdedsp****","IPAddressList":["182.XX.XX.113"],"CloudNativeProductName":"ALB"}]
	CloudNativeInstances *string `json:"CloudNativeInstances,omitempty" xml:"CloudNativeInstances,omitempty"`
	// The type of the WAF protection cluster. Valid values:
	//
	// - **0*	- (default): physical cluster.
	//
	// - **1**: virtual cluster, which is a WAF exclusive cluster.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode.
	//
	// example:
	//
	// 0
	ClusterType *int32 `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	// The connection timeout period for the WAF exclusive cluster. Unit: seconds.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode, and **ClusterType*	- is set to **1**, which indicates that a WAF exclusive cluster is used.
	//
	// example:
	//
	// 5
	ConnectionTime *int32 `json:"ConnectionTime,omitempty" xml:"ConnectionTime,omitempty"`
	// The domain name to be managed.
	//
	// > You can call the [DescribeDomainNames](https://help.aliyun.com/document_detail/86373.html) operation to query all domain names that are added to WAF for protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The list of HTTP/2 ports. Specify the ports in the `[port1,port2,...]` format.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode, and **HttpsPort*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// example:
	//
	// [443]
	Http2Port *string `json:"Http2Port,omitempty" xml:"Http2Port,omitempty"`
	// The list of HTTP ports. Specify the ports in the `[port1,port2,...]` format.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode. If you specify this parameter, the domain name uses the HTTP protocol. **HttpPort*	- and **HttpsPort*	- cannot be left empty at the same time.
	//
	// example:
	//
	// [80]
	HttpPort *string `json:"HttpPort,omitempty" xml:"HttpPort,omitempty"`
	// Specifies whether to enable HTTP back-to-origin routing. After this feature is enabled, HTTPS requests are forwarded to the origin server over HTTP. The default back-to-origin port is 80. Valid values:
	//
	// - **0*	- (default): disables HTTP back-to-origin routing.
	//
	// - **1**: enables HTTP back-to-origin routing.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode, and **HttpsPort*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// example:
	//
	// 0
	HttpToUserIp *int32 `json:"HttpToUserIp,omitempty" xml:"HttpToUserIp,omitempty"`
	// The list of HTTPS ports. Specify the ports in the `[port1,port2,...]` format.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode. If you specify this parameter, the domain name uses the HTTPS protocol. **HttpPort*	- and **HttpsPort*	- cannot be left empty at the same time.
	//
	// example:
	//
	// [443]
	HttpsPort *string `json:"HttpsPort,omitempty" xml:"HttpsPort,omitempty"`
	// Specifies whether to enable forced HTTPS redirection. After this feature is enabled, HTTP requests from clients are forcibly redirected to HTTPS requests. The default redirection port is 443. Valid values:
	//
	// - **0*	- (default): disables forced HTTPS redirection.
	//
	// - **1**: enables forced HTTPS redirection.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode, and **HttpsPort*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// example:
	//
	// 0
	HttpsRedirect *int32 `json:"HttpsRedirect,omitempty" xml:"HttpsRedirect,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-7pp26f1****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// Specifies whether to enable the IPv4/IPv6 back-to-origin protocol follow feature when the origin server addresses include both IPv4 and IPv6 addresses. After this feature is enabled, WAF forwards requests from IPv4 addresses to IPv4 origin servers and requests from IPv6 addresses to IPv6 origin servers. Valid values:
	//
	// - **0*	- (default): disabled.
	//
	// - **1**: enabled.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode.
	//
	// example:
	//
	// 0
	IpFollowStatus *int32 `json:"IpFollowStatus,omitempty" xml:"IpFollowStatus,omitempty"`
	// Specifies whether a Layer 7 proxy, such as Anti-DDoS Pro or CDN, is configured in front of WAF for the domain name. This indicates whether client traffic is forwarded by another Layer 7 proxy before it reaches WAF. Valid values:
	//
	// - **0**: no.
	//
	// - **1**: yes.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	IsAccessProduct *int32 `json:"IsAccessProduct,omitempty" xml:"IsAccessProduct,omitempty"`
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
	// The number of requests that can be reused over a persistent connection. Valid values: 60 to 1000. Unit: requests.
	//
	// > This parameter specifies the number of requests that can be reused over a persistent connection after persistent connections are enabled.
	//
	// example:
	//
	// 1000
	KeepaliveRequests *int32 `json:"KeepaliveRequests,omitempty" xml:"KeepaliveRequests,omitempty"`
	// The timeout period for idle persistent connections. Valid values: 1 to 60. Default value: 15. Unit: seconds.
	//
	// > This parameter specifies the period of time after which an idle persistent connection is released.
	//
	// example:
	//
	// 60
	KeepaliveTimeout *int32 `json:"KeepaliveTimeout,omitempty" xml:"KeepaliveTimeout,omitempty"`
	// The load balancing algorithm used for back-to-origin routing. Valid values:
	//
	// - **0**: IP hash.
	//
	// - **1**: Round-robin.
	//
	// - **2**: Least time.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode.
	//
	// example:
	//
	// 0
	LoadBalancing *int32 `json:"LoadBalancing,omitempty" xml:"LoadBalancing,omitempty"`
	// The traffic marking field and value for the domain name, which are used to mark the traffic processed by WAF.
	//
	// The value of this parameter is in the `[{"k":"_key_","v":"_value_"}]` format. `_key_` specifies the custom request header field, and `_value_` specifies the value of the field.
	//
	// By specifying a custom request header field and its value, WAF automatically adds the specified custom field and value to the request header as a traffic mark when the access traffic of the domain name passes through WAF. This facilitates statistics collection by backend services.
	//
	// > If the custom header field already exists in the request, the system overwrites the value of the custom field in the request with the specified traffic mark value.
	//
	// example:
	//
	// [{"k":"ALIWAF-TAG","v":"Yes"}]
	LogHeaders *string `json:"LogHeaders,omitempty" xml:"LogHeaders,omitempty"`
	// The read connection timeout period for the WAF exclusive cluster. Unit: seconds.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode, and **ClusterType*	- is set to **1**, which indicates that a WAF exclusive cluster is used.
	//
	// example:
	//
	// 120
	ReadTime *int32 `json:"ReadTime,omitempty" xml:"ReadTime,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland.
	//
	// - **ap-southeast-1**: outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the WAF instance belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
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
	// The custom value of the SNI extension field. If you do not specify this parameter, the value of the **Host*	- field in the request header is used as the value of the SNI extension field by default.
	//
	// In most cases, you do not need to customize the SNI value unless your business has special configuration requirements and you want WAF to use an SNI value that is different from the actual request host in back-to-origin requests. This parameter specifies the custom SNI value.
	//
	// > This parameter is required only when **SniStatus*	- is set to **1**, which indicates that back-to-origin SNI is enabled.
	//
	// example:
	//
	// waf.example.com
	SniHost *string `json:"SniHost,omitempty" xml:"SniHost,omitempty"`
	// Specifies whether to enable back-to-origin SNI. Back-to-origin SNI means that when WAF forwards client requests to the origin server and performs a TLS handshake with the origin server, WAF specifies the host to be accessed by using the Server Name Indication (SNI) extension field and establishes an HTTPS connection to the host. If your origin server has multiple virtual hosts that correspond to different domain names, you must enable back-to-origin SNI. Valid values:
	//
	// - **0**: disables back-to-origin SNI.
	//
	// - **1**: enables back-to-origin SNI.
	//
	// By default, back-to-origin SNI is disabled for WAF instances in the Chinese mainland and enabled for WAF instances outside the Chinese mainland.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode, and **HttpsPort*	- is not empty, which indicates that the domain name uses the HTTPS protocol.
	//
	// example:
	//
	// 1
	SniStatus *int32 `json:"SniStatus,omitempty" xml:"SniStatus,omitempty"`
	// The IP addresses of the origin server or the back-to-origin domain name for the domain name. You can specify only one of the following items:
	//
	// - To specify the IP addresses of the origin server, use the `["ip1","ip2",...]` format. You can add up to 20 IP addresses.
	//
	// - To specify the back-to-origin domain name, use the `["domain"]` format. You can specify only one domain name.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode.
	//
	// example:
	//
	// ["39.XX.XX.197"]
	SourceIps *string `json:"SourceIps,omitempty" xml:"SourceIps,omitempty"`
	// The write connection timeout period for the WAF exclusive cluster. Unit: seconds.
	//
	// > This parameter is required only when **AccessType*	- is set to **waf-cloud-dns**, which indicates that the domain name is added to WAF in CNAME record mode, and **ClusterType*	- is set to **1**, which indicates that a WAF exclusive cluster is used.
	//
	// example:
	//
	// 120
	WriteTime *int32 `json:"WriteTime,omitempty" xml:"WriteTime,omitempty"`
}

func (s ModifyDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDomainRequest) GoString() string {
	return s.String()
}

func (s *ModifyDomainRequest) GetAccessHeaderMode() *int32 {
	return s.AccessHeaderMode
}

func (s *ModifyDomainRequest) GetAccessHeaders() *string {
	return s.AccessHeaders
}

func (s *ModifyDomainRequest) GetAccessType() *string {
	return s.AccessType
}

func (s *ModifyDomainRequest) GetCloudNativeInstances() *string {
	return s.CloudNativeInstances
}

func (s *ModifyDomainRequest) GetClusterType() *int32 {
	return s.ClusterType
}

func (s *ModifyDomainRequest) GetConnectionTime() *int32 {
	return s.ConnectionTime
}

func (s *ModifyDomainRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyDomainRequest) GetHttp2Port() *string {
	return s.Http2Port
}

func (s *ModifyDomainRequest) GetHttpPort() *string {
	return s.HttpPort
}

func (s *ModifyDomainRequest) GetHttpToUserIp() *int32 {
	return s.HttpToUserIp
}

func (s *ModifyDomainRequest) GetHttpsPort() *string {
	return s.HttpsPort
}

func (s *ModifyDomainRequest) GetHttpsRedirect() *int32 {
	return s.HttpsRedirect
}

func (s *ModifyDomainRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDomainRequest) GetIpFollowStatus() *int32 {
	return s.IpFollowStatus
}

func (s *ModifyDomainRequest) GetIsAccessProduct() *int32 {
	return s.IsAccessProduct
}

func (s *ModifyDomainRequest) GetKeepalive() *bool {
	return s.Keepalive
}

func (s *ModifyDomainRequest) GetKeepaliveRequests() *int32 {
	return s.KeepaliveRequests
}

func (s *ModifyDomainRequest) GetKeepaliveTimeout() *int32 {
	return s.KeepaliveTimeout
}

func (s *ModifyDomainRequest) GetLoadBalancing() *int32 {
	return s.LoadBalancing
}

func (s *ModifyDomainRequest) GetLogHeaders() *string {
	return s.LogHeaders
}

func (s *ModifyDomainRequest) GetReadTime() *int32 {
	return s.ReadTime
}

func (s *ModifyDomainRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDomainRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModifyDomainRequest) GetRetry() *bool {
	return s.Retry
}

func (s *ModifyDomainRequest) GetSniHost() *string {
	return s.SniHost
}

func (s *ModifyDomainRequest) GetSniStatus() *int32 {
	return s.SniStatus
}

func (s *ModifyDomainRequest) GetSourceIps() *string {
	return s.SourceIps
}

func (s *ModifyDomainRequest) GetWriteTime() *int32 {
	return s.WriteTime
}

func (s *ModifyDomainRequest) SetAccessHeaderMode(v int32) *ModifyDomainRequest {
	s.AccessHeaderMode = &v
	return s
}

func (s *ModifyDomainRequest) SetAccessHeaders(v string) *ModifyDomainRequest {
	s.AccessHeaders = &v
	return s
}

func (s *ModifyDomainRequest) SetAccessType(v string) *ModifyDomainRequest {
	s.AccessType = &v
	return s
}

func (s *ModifyDomainRequest) SetCloudNativeInstances(v string) *ModifyDomainRequest {
	s.CloudNativeInstances = &v
	return s
}

func (s *ModifyDomainRequest) SetClusterType(v int32) *ModifyDomainRequest {
	s.ClusterType = &v
	return s
}

func (s *ModifyDomainRequest) SetConnectionTime(v int32) *ModifyDomainRequest {
	s.ConnectionTime = &v
	return s
}

func (s *ModifyDomainRequest) SetDomain(v string) *ModifyDomainRequest {
	s.Domain = &v
	return s
}

func (s *ModifyDomainRequest) SetHttp2Port(v string) *ModifyDomainRequest {
	s.Http2Port = &v
	return s
}

func (s *ModifyDomainRequest) SetHttpPort(v string) *ModifyDomainRequest {
	s.HttpPort = &v
	return s
}

func (s *ModifyDomainRequest) SetHttpToUserIp(v int32) *ModifyDomainRequest {
	s.HttpToUserIp = &v
	return s
}

func (s *ModifyDomainRequest) SetHttpsPort(v string) *ModifyDomainRequest {
	s.HttpsPort = &v
	return s
}

func (s *ModifyDomainRequest) SetHttpsRedirect(v int32) *ModifyDomainRequest {
	s.HttpsRedirect = &v
	return s
}

func (s *ModifyDomainRequest) SetInstanceId(v string) *ModifyDomainRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDomainRequest) SetIpFollowStatus(v int32) *ModifyDomainRequest {
	s.IpFollowStatus = &v
	return s
}

func (s *ModifyDomainRequest) SetIsAccessProduct(v int32) *ModifyDomainRequest {
	s.IsAccessProduct = &v
	return s
}

func (s *ModifyDomainRequest) SetKeepalive(v bool) *ModifyDomainRequest {
	s.Keepalive = &v
	return s
}

func (s *ModifyDomainRequest) SetKeepaliveRequests(v int32) *ModifyDomainRequest {
	s.KeepaliveRequests = &v
	return s
}

func (s *ModifyDomainRequest) SetKeepaliveTimeout(v int32) *ModifyDomainRequest {
	s.KeepaliveTimeout = &v
	return s
}

func (s *ModifyDomainRequest) SetLoadBalancing(v int32) *ModifyDomainRequest {
	s.LoadBalancing = &v
	return s
}

func (s *ModifyDomainRequest) SetLogHeaders(v string) *ModifyDomainRequest {
	s.LogHeaders = &v
	return s
}

func (s *ModifyDomainRequest) SetReadTime(v int32) *ModifyDomainRequest {
	s.ReadTime = &v
	return s
}

func (s *ModifyDomainRequest) SetRegionId(v string) *ModifyDomainRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDomainRequest) SetResourceGroupId(v string) *ModifyDomainRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ModifyDomainRequest) SetRetry(v bool) *ModifyDomainRequest {
	s.Retry = &v
	return s
}

func (s *ModifyDomainRequest) SetSniHost(v string) *ModifyDomainRequest {
	s.SniHost = &v
	return s
}

func (s *ModifyDomainRequest) SetSniStatus(v int32) *ModifyDomainRequest {
	s.SniStatus = &v
	return s
}

func (s *ModifyDomainRequest) SetSourceIps(v string) *ModifyDomainRequest {
	s.SourceIps = &v
	return s
}

func (s *ModifyDomainRequest) SetWriteTime(v int32) *ModifyDomainRequest {
	s.WriteTime = &v
	return s
}

func (s *ModifyDomainRequest) Validate() error {
	return dara.Validate(s)
}
