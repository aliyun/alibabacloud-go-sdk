// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOriginPoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEnabled(v bool) *GetOriginPoolResponseBody
	GetEnabled() *bool
	SetId(v int64) *GetOriginPoolResponseBody
	GetId() *int64
	SetName(v string) *GetOriginPoolResponseBody
	GetName() *string
	SetOrigins(v []*GetOriginPoolResponseBodyOrigins) *GetOriginPoolResponseBody
	GetOrigins() []*GetOriginPoolResponseBodyOrigins
	SetRecordName(v string) *GetOriginPoolResponseBody
	GetRecordName() *string
	SetReferenceLBCount(v int32) *GetOriginPoolResponseBody
	GetReferenceLBCount() *int32
	SetReferences(v *GetOriginPoolResponseBodyReferences) *GetOriginPoolResponseBody
	GetReferences() *GetOriginPoolResponseBodyReferences
	SetRequestId(v string) *GetOriginPoolResponseBody
	GetRequestId() *string
	SetSiteId(v int64) *GetOriginPoolResponseBody
	GetSiteId() *int64
}

type GetOriginPoolResponseBody struct {
	// Indicates whether the origin address pool is enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The origin address pool ID.
	//
	// example:
	//
	// 103852052519****
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the origin address pool. The name must be unique within a site.
	//
	// example:
	//
	// pool1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The information about the origin servers added to the origin address pool.
	Origins []*GetOriginPoolResponseBodyOrigins `json:"Origins,omitempty" xml:"Origins,omitempty" type:"Repeated"`
	// The domain name allocated to the origin IPAM pool, which can be used as the addresses of the origin server for records under the site.
	//
	// example:
	//
	// pool1.example.com
	RecordName *string `json:"RecordName,omitempty" xml:"RecordName,omitempty"`
	// The number of load balancing that reference this origin IPAM pool.
	//
	// example:
	//
	// 5
	ReferenceLBCount *int32 `json:"ReferenceLBCount,omitempty" xml:"ReferenceLBCount,omitempty"`
	// The reference information of the origin IPAM pool. An origin IPAM pool is considered referenced when it is configured in load balancing or configured as an origin server in a record.
	References *GetOriginPoolResponseBodyReferences `json:"References,omitempty" xml:"References,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 04F0F334-1335-436C-A1D7-6C044FE73368
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the site to which the origin address pool belongs.
	//
	// example:
	//
	// 21655860979****
	SiteId *int64 `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
}

func (s GetOriginPoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetOriginPoolResponseBody) GoString() string {
	return s.String()
}

func (s *GetOriginPoolResponseBody) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetOriginPoolResponseBody) GetId() *int64 {
	return s.Id
}

func (s *GetOriginPoolResponseBody) GetName() *string {
	return s.Name
}

func (s *GetOriginPoolResponseBody) GetOrigins() []*GetOriginPoolResponseBodyOrigins {
	return s.Origins
}

func (s *GetOriginPoolResponseBody) GetRecordName() *string {
	return s.RecordName
}

func (s *GetOriginPoolResponseBody) GetReferenceLBCount() *int32 {
	return s.ReferenceLBCount
}

func (s *GetOriginPoolResponseBody) GetReferences() *GetOriginPoolResponseBodyReferences {
	return s.References
}

func (s *GetOriginPoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetOriginPoolResponseBody) GetSiteId() *int64 {
	return s.SiteId
}

func (s *GetOriginPoolResponseBody) SetEnabled(v bool) *GetOriginPoolResponseBody {
	s.Enabled = &v
	return s
}

func (s *GetOriginPoolResponseBody) SetId(v int64) *GetOriginPoolResponseBody {
	s.Id = &v
	return s
}

func (s *GetOriginPoolResponseBody) SetName(v string) *GetOriginPoolResponseBody {
	s.Name = &v
	return s
}

func (s *GetOriginPoolResponseBody) SetOrigins(v []*GetOriginPoolResponseBodyOrigins) *GetOriginPoolResponseBody {
	s.Origins = v
	return s
}

func (s *GetOriginPoolResponseBody) SetRecordName(v string) *GetOriginPoolResponseBody {
	s.RecordName = &v
	return s
}

func (s *GetOriginPoolResponseBody) SetReferenceLBCount(v int32) *GetOriginPoolResponseBody {
	s.ReferenceLBCount = &v
	return s
}

func (s *GetOriginPoolResponseBody) SetReferences(v *GetOriginPoolResponseBodyReferences) *GetOriginPoolResponseBody {
	s.References = v
	return s
}

func (s *GetOriginPoolResponseBody) SetRequestId(v string) *GetOriginPoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetOriginPoolResponseBody) SetSiteId(v int64) *GetOriginPoolResponseBody {
	s.SiteId = &v
	return s
}

func (s *GetOriginPoolResponseBody) Validate() error {
	if s.Origins != nil {
		for _, item := range s.Origins {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.References != nil {
		if err := s.References.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetOriginPoolResponseBodyOrigins struct {
	// The addresses of the origin server, such as www.example.com. If Type is set to tunnel_route, this parameter indicates the ID of the referenced tunnel routing.
	//
	// example:
	//
	// www.example.com
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// The authentication information. If the origin server is OSS or S3 and requires authentication, you must pass the authentication configuration information.
	AuthConf *GetOriginPoolResponseBodyOriginsAuthConf `json:"AuthConf,omitempty" xml:"AuthConf,omitempty" type:"Struct"`
	// Indicates whether the origin server is enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The request header included in back-to-origin requests. Only Host is supported.
	//
	// example:
	//
	// {
	//
	//         "Host": [
	//
	//           "example.com"
	//
	//         ]
	//
	//       }
	Header interface{} `json:"Header,omitempty" xml:"Header,omitempty"`
	// The ID of the origin server.
	//
	// example:
	//
	// 99750209487****
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The internal type of the origin server. This parameter is read-only and generated by the server. If Type is set to tunnel_route, tunnel_route is returned.
	//
	// example:
	//
	// tunnel_route
	InnerType *string `json:"InnerType,omitempty" xml:"InnerType,omitempty"`
	// The IP protocol version used for back-to-origin requests. Valid values:
	//
	// - round_robin: Default policy. Randomly polls IPv4 or IPv6 origin servers.
	//
	// - ipv4_first: Prioritizes IPv4 origin servers.
	//
	// - ipv6_first: Prioritizes IPv6 origin servers.
	//
	// - follow: Prioritizes the IP version used by the client.
	//
	// example:
	//
	// round_robin
	IpVersionPolicy *string `json:"IpVersionPolicy,omitempty" xml:"IpVersionPolicy,omitempty"`
	// The name of the origin server.
	//
	// example:
	//
	// origin1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The source information of the origin server. This parameter is read-only. If Type is set to tunnel_route, the server queries and populates this parameter based on the tunnel route ID in Address. You do not need to specify this parameter when creating or updating an origin server.
	SourceInfo *GetOriginPoolResponseBodyOriginsSourceInfo `json:"SourceInfo,omitempty" xml:"SourceInfo,omitempty" type:"Struct"`
	// The type of the origin server. Valid values:
	//
	// - ip_domain: IP address or domain name origin server.
	//
	// - OSS: OSS address origin server.
	//
	// - S3: AWS S3 origin server.
	//
	// - tunnel_route: Tunnel route origin server. For the actual cloud resource type, see SourceInfo.Type.
	//
	// example:
	//
	// ip_domain
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The weight. Valid values: integers from 0 to 100.
	//
	// example:
	//
	// 50
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
}

func (s GetOriginPoolResponseBodyOrigins) String() string {
	return dara.Prettify(s)
}

func (s GetOriginPoolResponseBodyOrigins) GoString() string {
	return s.String()
}

func (s *GetOriginPoolResponseBodyOrigins) GetAddress() *string {
	return s.Address
}

func (s *GetOriginPoolResponseBodyOrigins) GetAuthConf() *GetOriginPoolResponseBodyOriginsAuthConf {
	return s.AuthConf
}

func (s *GetOriginPoolResponseBodyOrigins) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetOriginPoolResponseBodyOrigins) GetHeader() interface{} {
	return s.Header
}

func (s *GetOriginPoolResponseBodyOrigins) GetId() *int64 {
	return s.Id
}

func (s *GetOriginPoolResponseBodyOrigins) GetInnerType() *string {
	return s.InnerType
}

func (s *GetOriginPoolResponseBodyOrigins) GetIpVersionPolicy() *string {
	return s.IpVersionPolicy
}

func (s *GetOriginPoolResponseBodyOrigins) GetName() *string {
	return s.Name
}

func (s *GetOriginPoolResponseBodyOrigins) GetSourceInfo() *GetOriginPoolResponseBodyOriginsSourceInfo {
	return s.SourceInfo
}

func (s *GetOriginPoolResponseBodyOrigins) GetType() *string {
	return s.Type
}

func (s *GetOriginPoolResponseBodyOrigins) GetWeight() *int32 {
	return s.Weight
}

func (s *GetOriginPoolResponseBodyOrigins) SetAddress(v string) *GetOriginPoolResponseBodyOrigins {
	s.Address = &v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetAuthConf(v *GetOriginPoolResponseBodyOriginsAuthConf) *GetOriginPoolResponseBodyOrigins {
	s.AuthConf = v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetEnabled(v bool) *GetOriginPoolResponseBodyOrigins {
	s.Enabled = &v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetHeader(v interface{}) *GetOriginPoolResponseBodyOrigins {
	s.Header = v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetId(v int64) *GetOriginPoolResponseBodyOrigins {
	s.Id = &v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetInnerType(v string) *GetOriginPoolResponseBodyOrigins {
	s.InnerType = &v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetIpVersionPolicy(v string) *GetOriginPoolResponseBodyOrigins {
	s.IpVersionPolicy = &v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetName(v string) *GetOriginPoolResponseBodyOrigins {
	s.Name = &v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetSourceInfo(v *GetOriginPoolResponseBodyOriginsSourceInfo) *GetOriginPoolResponseBodyOrigins {
	s.SourceInfo = v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetType(v string) *GetOriginPoolResponseBodyOrigins {
	s.Type = &v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) SetWeight(v int32) *GetOriginPoolResponseBodyOrigins {
	s.Weight = &v
	return s
}

func (s *GetOriginPoolResponseBodyOrigins) Validate() error {
	if s.AuthConf != nil {
		if err := s.AuthConf.Validate(); err != nil {
			return err
		}
	}
	if s.SourceInfo != nil {
		if err := s.SourceInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetOriginPoolResponseBodyOriginsAuthConf struct {
	// The AccessKey required when AuthType is set to private_cross_account or private.
	//
	// example:
	//
	// yourAccessKeyID
	AccessKey *string `json:"AccessKey,omitempty" xml:"AccessKey,omitempty"`
	// The authentication type. Valid values:
	//
	// - public: Public read/write. Used when the origin server is OSS or S3 and has public read/write permissions.
	//
	// - private_same_account: Private same-account. Used when the origin server is OSS and the authentication type is same-account private authentication.
	//
	// - private_cross_account: Private cross-account. Used when the origin server is OSS and the authentication type is cross-account private authentication.
	//
	// - private: Private. Used when the origin server is S3 and the authentication type is private.
	//
	// example:
	//
	// public
	AuthType *string `json:"AuthType,omitempty" xml:"AuthType,omitempty"`
	// The region of the origin server required when the origin server is AWS S3.
	//
	// example:
	//
	// us-east-1
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The SecretKey required when AuthType is set to private_cross_account or private.
	//
	// example:
	//
	// yourAccessKeySecret
	SecretKey *string `json:"SecretKey,omitempty" xml:"SecretKey,omitempty"`
	// The signature version required when the origin server is AWS S3.
	//
	// example:
	//
	// v4
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetOriginPoolResponseBodyOriginsAuthConf) String() string {
	return dara.Prettify(s)
}

func (s GetOriginPoolResponseBodyOriginsAuthConf) GoString() string {
	return s.String()
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) GetAuthType() *string {
	return s.AuthType
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) GetRegion() *string {
	return s.Region
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) GetSecretKey() *string {
	return s.SecretKey
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) GetVersion() *string {
	return s.Version
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) SetAccessKey(v string) *GetOriginPoolResponseBodyOriginsAuthConf {
	s.AccessKey = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) SetAuthType(v string) *GetOriginPoolResponseBodyOriginsAuthConf {
	s.AuthType = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) SetRegion(v string) *GetOriginPoolResponseBodyOriginsAuthConf {
	s.Region = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) SetSecretKey(v string) *GetOriginPoolResponseBodyOriginsAuthConf {
	s.SecretKey = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) SetVersion(v string) *GetOriginPoolResponseBodyOriginsAuthConf {
	s.Version = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsAuthConf) Validate() error {
	return dara.Validate(s)
}

type GetOriginPoolResponseBodyOriginsSourceInfo struct {
	// The identifier of the cloud resource of the tunnel route, such as the instance ID, bucket name, IP address, or domain name.
	//
	// example:
	//
	// i-bp1xxxxxxxx
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The region where the cloud resource of the tunnel route is located.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The ID of the referenced tunnel route.
	//
	// example:
	//
	// 1234567891
	TunnelRouteId *int64 `json:"TunnelRouteId,omitempty" xml:"TunnelRouteId,omitempty"`
	// The cloud resource type of the tunnel route, such as ECS or NLB. This is different from the tunnel_route value of the origin server Type.
	//
	// example:
	//
	// ECS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The list of vSwitch IDs specified for the tunnel route. This parameter is empty if not specified.
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The instance ID of the VPC-connected instance specified for the tunnel routing. This parameter is empty if not specified.
	//
	// example:
	//
	// vpc-bp1xxxxxxxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The ID of the VPC tunnel to which the tunnel route belongs.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s GetOriginPoolResponseBodyOriginsSourceInfo) String() string {
	return dara.Prettify(s)
}

func (s GetOriginPoolResponseBodyOriginsSourceInfo) GoString() string {
	return s.String()
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) GetEndpoint() *string {
	return s.Endpoint
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) GetRegion() *string {
	return s.Region
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) GetType() *string {
	return s.Type
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) GetVpcId() *string {
	return s.VpcId
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) SetEndpoint(v string) *GetOriginPoolResponseBodyOriginsSourceInfo {
	s.Endpoint = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) SetRegion(v string) *GetOriginPoolResponseBodyOriginsSourceInfo {
	s.Region = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) SetTunnelRouteId(v int64) *GetOriginPoolResponseBodyOriginsSourceInfo {
	s.TunnelRouteId = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) SetType(v string) *GetOriginPoolResponseBodyOriginsSourceInfo {
	s.Type = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) SetVSwitchIds(v []*string) *GetOriginPoolResponseBodyOriginsSourceInfo {
	s.VSwitchIds = v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) SetVpcId(v string) *GetOriginPoolResponseBodyOriginsSourceInfo {
	s.VpcId = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) SetVpcTunnelId(v int64) *GetOriginPoolResponseBodyOriginsSourceInfo {
	s.VpcTunnelId = &v
	return s
}

func (s *GetOriginPoolResponseBodyOriginsSourceInfo) Validate() error {
	return dara.Validate(s)
}

type GetOriginPoolResponseBodyReferences struct {
	// The list of Layer 7 records that use this origin address pool as the origin server.
	DnsRecords []*GetOriginPoolResponseBodyReferencesDnsRecords `json:"DnsRecords,omitempty" xml:"DnsRecords,omitempty" type:"Repeated"`
	// The list of Layer 4 records that use this origin address pool as the origin server.
	IPARecords []*GetOriginPoolResponseBodyReferencesIPARecords `json:"IPARecords,omitempty" xml:"IPARecords,omitempty" type:"Repeated"`
	// The list of load balancing that use this origin IPAM pool.
	LoadBalancers []*GetOriginPoolResponseBodyReferencesLoadBalancers `json:"LoadBalancers,omitempty" xml:"LoadBalancers,omitempty" type:"Repeated"`
}

func (s GetOriginPoolResponseBodyReferences) String() string {
	return dara.Prettify(s)
}

func (s GetOriginPoolResponseBodyReferences) GoString() string {
	return s.String()
}

func (s *GetOriginPoolResponseBodyReferences) GetDnsRecords() []*GetOriginPoolResponseBodyReferencesDnsRecords {
	return s.DnsRecords
}

func (s *GetOriginPoolResponseBodyReferences) GetIPARecords() []*GetOriginPoolResponseBodyReferencesIPARecords {
	return s.IPARecords
}

func (s *GetOriginPoolResponseBodyReferences) GetLoadBalancers() []*GetOriginPoolResponseBodyReferencesLoadBalancers {
	return s.LoadBalancers
}

func (s *GetOriginPoolResponseBodyReferences) SetDnsRecords(v []*GetOriginPoolResponseBodyReferencesDnsRecords) *GetOriginPoolResponseBodyReferences {
	s.DnsRecords = v
	return s
}

func (s *GetOriginPoolResponseBodyReferences) SetIPARecords(v []*GetOriginPoolResponseBodyReferencesIPARecords) *GetOriginPoolResponseBodyReferences {
	s.IPARecords = v
	return s
}

func (s *GetOriginPoolResponseBodyReferences) SetLoadBalancers(v []*GetOriginPoolResponseBodyReferencesLoadBalancers) *GetOriginPoolResponseBodyReferences {
	s.LoadBalancers = v
	return s
}

func (s *GetOriginPoolResponseBodyReferences) Validate() error {
	if s.DnsRecords != nil {
		for _, item := range s.DnsRecords {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.IPARecords != nil {
		for _, item := range s.IPARecords {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.LoadBalancers != nil {
		for _, item := range s.LoadBalancers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetOriginPoolResponseBodyReferencesDnsRecords struct {
	// The ID of the record.
	//
	// example:
	//
	// 104285288635****
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the record.
	//
	// example:
	//
	// www.example.com
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetOriginPoolResponseBodyReferencesDnsRecords) String() string {
	return dara.Prettify(s)
}

func (s GetOriginPoolResponseBodyReferencesDnsRecords) GoString() string {
	return s.String()
}

func (s *GetOriginPoolResponseBodyReferencesDnsRecords) GetId() *int64 {
	return s.Id
}

func (s *GetOriginPoolResponseBodyReferencesDnsRecords) GetName() *string {
	return s.Name
}

func (s *GetOriginPoolResponseBodyReferencesDnsRecords) SetId(v int64) *GetOriginPoolResponseBodyReferencesDnsRecords {
	s.Id = &v
	return s
}

func (s *GetOriginPoolResponseBodyReferencesDnsRecords) SetName(v string) *GetOriginPoolResponseBodyReferencesDnsRecords {
	s.Name = &v
	return s
}

func (s *GetOriginPoolResponseBodyReferencesDnsRecords) Validate() error {
	return dara.Validate(s)
}

type GetOriginPoolResponseBodyReferencesIPARecords struct {
	// The ID of the record.
	//
	// example:
	//
	// 104285288635****
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the record.
	//
	// example:
	//
	// ipa.example.com
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetOriginPoolResponseBodyReferencesIPARecords) String() string {
	return dara.Prettify(s)
}

func (s GetOriginPoolResponseBodyReferencesIPARecords) GoString() string {
	return s.String()
}

func (s *GetOriginPoolResponseBodyReferencesIPARecords) GetId() *int64 {
	return s.Id
}

func (s *GetOriginPoolResponseBodyReferencesIPARecords) GetName() *string {
	return s.Name
}

func (s *GetOriginPoolResponseBodyReferencesIPARecords) SetId(v int64) *GetOriginPoolResponseBodyReferencesIPARecords {
	s.Id = &v
	return s
}

func (s *GetOriginPoolResponseBodyReferencesIPARecords) SetName(v string) *GetOriginPoolResponseBodyReferencesIPARecords {
	s.Name = &v
	return s
}

func (s *GetOriginPoolResponseBodyReferencesIPARecords) Validate() error {
	return dara.Validate(s)
}

type GetOriginPoolResponseBodyReferencesLoadBalancers struct {
	// The load balancing ID.
	//
	// example:
	//
	// 99874066052****
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The load balancing name.
	//
	// example:
	//
	// lb1.example.com
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetOriginPoolResponseBodyReferencesLoadBalancers) String() string {
	return dara.Prettify(s)
}

func (s GetOriginPoolResponseBodyReferencesLoadBalancers) GoString() string {
	return s.String()
}

func (s *GetOriginPoolResponseBodyReferencesLoadBalancers) GetId() *int64 {
	return s.Id
}

func (s *GetOriginPoolResponseBodyReferencesLoadBalancers) GetName() *string {
	return s.Name
}

func (s *GetOriginPoolResponseBodyReferencesLoadBalancers) SetId(v int64) *GetOriginPoolResponseBodyReferencesLoadBalancers {
	s.Id = &v
	return s
}

func (s *GetOriginPoolResponseBodyReferencesLoadBalancers) SetName(v string) *GetOriginPoolResponseBodyReferencesLoadBalancers {
	s.Name = &v
	return s
}

func (s *GetOriginPoolResponseBodyReferencesLoadBalancers) Validate() error {
	return dara.Validate(s)
}
