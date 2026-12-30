// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEgressProxyIpPoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressType(v string) *CreateEgressProxyIpPoolRequest
	GetAddressType() *string
	SetClientToken(v string) *CreateEgressProxyIpPoolRequest
	GetClientToken() *string
	SetDescription(v string) *CreateEgressProxyIpPoolRequest
	GetDescription() *string
	SetDryRun(v bool) *CreateEgressProxyIpPoolRequest
	GetDryRun() *bool
	SetEgressProxyGatewayId(v string) *CreateEgressProxyIpPoolRequest
	GetEgressProxyGatewayId() *string
	SetEgressProxyIpPoolName(v string) *CreateEgressProxyIpPoolRequest
	GetEgressProxyIpPoolName() *string
	SetHashFactor(v string) *CreateEgressProxyIpPoolRequest
	GetHashFactor() *string
	SetHashHeaderName(v string) *CreateEgressProxyIpPoolRequest
	GetHashHeaderName() *string
	SetScheduler(v string) *CreateEgressProxyIpPoolRequest
	GetScheduler() *string
	SetTag(v []*CreateEgressProxyIpPoolRequestTag) *CreateEgressProxyIpPoolRequest
	GetTag() []*CreateEgressProxyIpPoolRequestTag
	SetZoneMappings(v []*CreateEgressProxyIpPoolRequestZoneMappings) *CreateEgressProxyIpPoolRequest
	GetZoneMappings() []*CreateEgressProxyIpPoolRequestZoneMappings
}

type CreateEgressProxyIpPoolRequest struct {
	// The address type of the egress proxy IP pool. The address type cannot be modified after creation. Valid values:
	//
	// - **Intranet**: private network address. Only private network IPv4 addresses (PrivateIpv4Address) in a vSwitch are supported.
	//
	// - **Internet**: public IP address. Only elastic IP addresses (EipAllocationId) are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// Intranet
	AddressType *string `json:"AddressType,omitempty" xml:"AddressType,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The ClientToken parameter supports only ASCII characters.
	//
	// > Note If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request is different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the egress proxy address pool. The description must be 2 to 256 characters in length and can contain Chinese characters, letters, digits, commas (,), periods (.), semicolons (;), forward slashes (/), at signs (@), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testIpPool
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to perform only a dry run on the request. Valid values:
	//
	// - **true**: performs a dry run and does not create the egress proxy IP pool. The system checks whether the required parameters are specified, the request format is valid, and the service limits are met. If the request fails the dry run, an error message is returned. If the request passes the dry run, the DryRunOperation error code is returned.
	//
	// - **false*	- (default): performs a dry run and sends the request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the egress proxy gateway to which the egress proxy IP pool belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// epg-gw80bb6a94f835db****
	EgressProxyGatewayId *string `json:"EgressProxyGatewayId,omitempty" xml:"EgressProxyGatewayId,omitempty"`
	// The name of the egress proxy address pool. The name must be 2 to 128 characters in length. It must start with a letter or a Chinese character and can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// testIpPool
	EgressProxyIpPoolName *string `json:"EgressProxyIpPoolName,omitempty" xml:"EgressProxyIpPoolName,omitempty"`
	// The hash factor used for consistent hash scheduling. This parameter is required when the Scheduler parameter is set to ConsistentHash. Valid values:
	//
	// - **SourceIP**: source IP address.
	//
	// - **FiveTuple**: 5-tuple.
	//
	// - **HttpHeader**: HTTP request header. If this value is used, you must also specify the corresponding HTTP request header name.
	//
	// example:
	//
	// SourceIP
	HashFactor *string `json:"HashFactor,omitempty" xml:"HashFactor,omitempty"`
	// The name of the custom hash request header. This parameter is required when the HashFactor parameter is set to HttpHeader. The name must be 1 to 128 characters in length.
	//
	// example:
	//
	// X-Forwarded-For
	HashHeaderName *string `json:"HashHeaderName,omitempty" xml:"HashHeaderName,omitempty"`
	// The scheduling algorithm for egress IP addresses, which specifies how an egress IP address is selected from the IP pool. Valid values:
	//
	// - **Random*	- (default): random scheduling.
	//
	// - **ConsistentHash**: consistent hashing. If this value is used, you must specify the HashFactor parameter.
	//
	// example:
	//
	// Random
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The list of tags.
	Tag []*CreateEgressProxyIpPoolRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The mappings between zones and vSwitches, which are used to specify the zones, vSwitches, and IP addresses for the deployment of the egress proxy IP pool.
	//
	// This parameter is required.
	ZoneMappings []*CreateEgressProxyIpPoolRequestZoneMappings `json:"ZoneMappings,omitempty" xml:"ZoneMappings,omitempty" type:"Repeated"`
}

func (s CreateEgressProxyIpPoolRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateEgressProxyIpPoolRequest) GoString() string {
	return s.String()
}

func (s *CreateEgressProxyIpPoolRequest) GetAddressType() *string {
	return s.AddressType
}

func (s *CreateEgressProxyIpPoolRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateEgressProxyIpPoolRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateEgressProxyIpPoolRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateEgressProxyIpPoolRequest) GetEgressProxyGatewayId() *string {
	return s.EgressProxyGatewayId
}

func (s *CreateEgressProxyIpPoolRequest) GetEgressProxyIpPoolName() *string {
	return s.EgressProxyIpPoolName
}

func (s *CreateEgressProxyIpPoolRequest) GetHashFactor() *string {
	return s.HashFactor
}

func (s *CreateEgressProxyIpPoolRequest) GetHashHeaderName() *string {
	return s.HashHeaderName
}

func (s *CreateEgressProxyIpPoolRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *CreateEgressProxyIpPoolRequest) GetTag() []*CreateEgressProxyIpPoolRequestTag {
	return s.Tag
}

func (s *CreateEgressProxyIpPoolRequest) GetZoneMappings() []*CreateEgressProxyIpPoolRequestZoneMappings {
	return s.ZoneMappings
}

func (s *CreateEgressProxyIpPoolRequest) SetAddressType(v string) *CreateEgressProxyIpPoolRequest {
	s.AddressType = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetClientToken(v string) *CreateEgressProxyIpPoolRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetDescription(v string) *CreateEgressProxyIpPoolRequest {
	s.Description = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetDryRun(v bool) *CreateEgressProxyIpPoolRequest {
	s.DryRun = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetEgressProxyGatewayId(v string) *CreateEgressProxyIpPoolRequest {
	s.EgressProxyGatewayId = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetEgressProxyIpPoolName(v string) *CreateEgressProxyIpPoolRequest {
	s.EgressProxyIpPoolName = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetHashFactor(v string) *CreateEgressProxyIpPoolRequest {
	s.HashFactor = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetHashHeaderName(v string) *CreateEgressProxyIpPoolRequest {
	s.HashHeaderName = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetScheduler(v string) *CreateEgressProxyIpPoolRequest {
	s.Scheduler = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetTag(v []*CreateEgressProxyIpPoolRequestTag) *CreateEgressProxyIpPoolRequest {
	s.Tag = v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) SetZoneMappings(v []*CreateEgressProxyIpPoolRequestZoneMappings) *CreateEgressProxyIpPoolRequest {
	s.ZoneMappings = v
	return s
}

func (s *CreateEgressProxyIpPoolRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ZoneMappings != nil {
		for _, item := range s.ZoneMappings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateEgressProxyIpPoolRequestTag struct {
	// The tag key. The key can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// epg
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The value can be up to 256 characters in length, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateEgressProxyIpPoolRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateEgressProxyIpPoolRequestTag) GoString() string {
	return s.String()
}

func (s *CreateEgressProxyIpPoolRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateEgressProxyIpPoolRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateEgressProxyIpPoolRequestTag) SetKey(v string) *CreateEgressProxyIpPoolRequestTag {
	s.Key = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequestTag) SetValue(v string) *CreateEgressProxyIpPoolRequestTag {
	s.Value = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequestTag) Validate() error {
	return dara.Validate(s)
}

type CreateEgressProxyIpPoolRequestZoneMappings struct {
	// The list of IP addresses. You can specify up to 100 IP addresses for each zone.
	//
	// - If the AddressType parameter is set to Internet (public IP address), specify EipAllocationId.
	//
	// - If the AddressType parameter is set to Intranet (private network address), specify PrivateIpv4Address.
	IpAddresses []*CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses `json:"IpAddresses,omitempty" xml:"IpAddresses,omitempty" type:"Repeated"`
	// The number of private IPv4 addresses to be automatically allocated. This parameter takes effect only when the AddressType parameter is set to Intranet. The system automatically allocates the specified number of private IPv4 addresses in the vSwitch corresponding to the zone.
	//
	// > Note If you specify both PrivateIpv4Address in IpAddresses and IpCount, the number of specified PrivateIpv4Address values cannot exceed the value of IpCount.
	//
	// example:
	//
	// 12
	IpCount *int32 `json:"IpCount,omitempty" xml:"IpCount,omitempty"`
	// The ID of the vSwitch corresponding to the zone. Private IPv4 addresses are allocated from the CIDR block of the vSwitch.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-0jl8x3ridfqbikax5o****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone ID. You can call the DescribeZones operation to query the zone information corresponding to the zone ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai-b
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateEgressProxyIpPoolRequestZoneMappings) String() string {
	return dara.Prettify(s)
}

func (s CreateEgressProxyIpPoolRequestZoneMappings) GoString() string {
	return s.String()
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) GetIpAddresses() []*CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	return s.IpAddresses
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) GetIpCount() *int32 {
	return s.IpCount
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) SetIpAddresses(v []*CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses) *CreateEgressProxyIpPoolRequestZoneMappings {
	s.IpAddresses = v
	return s
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) SetIpCount(v int32) *CreateEgressProxyIpPoolRequestZoneMappings {
	s.IpCount = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) SetVSwitchId(v string) *CreateEgressProxyIpPoolRequestZoneMappings {
	s.VSwitchId = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) SetZoneId(v string) *CreateEgressProxyIpPoolRequestZoneMappings {
	s.ZoneId = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequestZoneMappings) Validate() error {
	if s.IpAddresses != nil {
		for _, item := range s.IpAddresses {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses struct {
	// The ID of the elastic IP address (EIP) instance. Specify this parameter only when the AddressType parameter is set to Internet.
	//
	// example:
	//
	// eip-2zep1zbmxnvoyt1vs****
	EipAllocationId *string `json:"EipAllocationId,omitempty" xml:"EipAllocationId,omitempty"`
	// The private network IPv4 address. The address must be an active address in the vSwitch CIDR block. Specify this parameter only when the AddressType parameter is set to Intranet.
	//
	// example:
	//
	// 192.168.10.1
	PrivateIpv4Address *string `json:"PrivateIpv4Address,omitempty" xml:"PrivateIpv4Address,omitempty"`
}

func (s CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses) String() string {
	return dara.Prettify(s)
}

func (s CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses) GoString() string {
	return s.String()
}

func (s *CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses) GetEipAllocationId() *string {
	return s.EipAllocationId
}

func (s *CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses) GetPrivateIpv4Address() *string {
	return s.PrivateIpv4Address
}

func (s *CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses) SetEipAllocationId(v string) *CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	s.EipAllocationId = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses) SetPrivateIpv4Address(v string) *CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	s.PrivateIpv4Address = &v
	return s
}

func (s *CreateEgressProxyIpPoolRequestZoneMappingsIpAddresses) Validate() error {
	return dara.Validate(s)
}
