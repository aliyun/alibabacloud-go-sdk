// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddIpAddressesToEgressProxyIpPoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *AddIpAddressesToEgressProxyIpPoolRequest
	GetClientToken() *string
	SetDryRun(v bool) *AddIpAddressesToEgressProxyIpPoolRequest
	GetDryRun() *bool
	SetEgressProxyIpPoolId(v string) *AddIpAddressesToEgressProxyIpPoolRequest
	GetEgressProxyIpPoolId() *string
	SetZoneMappings(v []*AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) *AddIpAddressesToEgressProxyIpPoolRequest
	GetZoneMappings() []*AddIpAddressesToEgressProxyIpPoolRequestZoneMappings
}

type AddIpAddressesToEgressProxyIpPoolRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > Note: If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request is unique.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - true: Sends a precheck request. The system does not add IP addresses to the egress IP address pool. The system checks items such as whether the required parameters are specified, the request format, and the service limits. If the request fails the precheck, the corresponding error is returned. If the request passes the precheck, the DryRunOperation error code is returned.
	//
	// - false (default): Sends a regular request. If the request passes the precheck, the HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the egress proxy IP address pool to which you want to add IP addresses.
	//
	// This parameter is required.
	//
	// example:
	//
	// eppool-gw80606a59ecc10****
	EgressProxyIpPoolId *string `json:"EgressProxyIpPoolId,omitempty" xml:"EgressProxyIpPoolId,omitempty"`
	// The zone mappings, which are used to specify the zones in which you want to add IP addresses and the IP addresses to be added. The zones must be existing zones of the egress proxy IP address pool.
	//
	// This parameter is required.
	ZoneMappings []*AddIpAddressesToEgressProxyIpPoolRequestZoneMappings `json:"ZoneMappings,omitempty" xml:"ZoneMappings,omitempty" type:"Repeated"`
}

func (s AddIpAddressesToEgressProxyIpPoolRequest) String() string {
	return dara.Prettify(s)
}

func (s AddIpAddressesToEgressProxyIpPoolRequest) GoString() string {
	return s.String()
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) GetEgressProxyIpPoolId() *string {
	return s.EgressProxyIpPoolId
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) GetZoneMappings() []*AddIpAddressesToEgressProxyIpPoolRequestZoneMappings {
	return s.ZoneMappings
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) SetClientToken(v string) *AddIpAddressesToEgressProxyIpPoolRequest {
	s.ClientToken = &v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) SetDryRun(v bool) *AddIpAddressesToEgressProxyIpPoolRequest {
	s.DryRun = &v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) SetEgressProxyIpPoolId(v string) *AddIpAddressesToEgressProxyIpPoolRequest {
	s.EgressProxyIpPoolId = &v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) SetZoneMappings(v []*AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) *AddIpAddressesToEgressProxyIpPoolRequest {
	s.ZoneMappings = v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequest) Validate() error {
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

type AddIpAddressesToEgressProxyIpPoolRequestZoneMappings struct {
	// The list of IP addresses to be added.
	IpAddresses []*AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses `json:"IpAddresses,omitempty" xml:"IpAddresses,omitempty" type:"Repeated"`
	// The number of private IPv4 addresses to be automatically allocated. This parameter takes effect only when the address type (AddressType) of the IP address pool is Intranet. The system automatically allocates the specified number of active private IPv4 addresses in the vSwitch that corresponds to the zone.
	//
	// > Note: For each zone mapping of a private IP address pool, you must specify at least one of PrivateIpv4Address in IpAddresses and IpCount. If you specify both PrivateIpv4Address in IpAddresses and IpCount, the number of specified PrivateIpv4Address values cannot exceed the value of IpCount.
	//
	// example:
	//
	// 2
	IpCount *int32 `json:"IpCount,omitempty" xml:"IpCount,omitempty"`
	// The zone ID. The zone must be an existing zone of the egress proxy IP address pool.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou-g
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) String() string {
	return dara.Prettify(s)
}

func (s AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) GoString() string {
	return s.String()
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) GetIpAddresses() []*AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	return s.IpAddresses
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) GetIpCount() *int32 {
	return s.IpCount
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) GetZoneId() *string {
	return s.ZoneId
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) SetIpAddresses(v []*AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses) *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings {
	s.IpAddresses = v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) SetIpCount(v int32) *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings {
	s.IpCount = &v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) SetZoneId(v string) *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings {
	s.ZoneId = &v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappings) Validate() error {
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

type AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses struct {
	// The ID of the elastic IP address (EIP). Specify this parameter only when the address type (AddressType) of the IP address pool is Internet.
	//
	// example:
	//
	// eip-2zep1zbmxnvoyt1vsj****
	EipAllocationId *string `json:"EipAllocationId,omitempty" xml:"EipAllocationId,omitempty"`
	// The private IPv4 address. The address must be an active address within the vSwitch CIDR block. Specify this parameter only when the address type (AddressType) of the IP address pool is Intranet.
	//
	// example:
	//
	// 172.16.1.1
	PrivateIpv4Address *string `json:"PrivateIpv4Address,omitempty" xml:"PrivateIpv4Address,omitempty"`
}

func (s AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses) String() string {
	return dara.Prettify(s)
}

func (s AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses) GoString() string {
	return s.String()
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses) GetEipAllocationId() *string {
	return s.EipAllocationId
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses) GetPrivateIpv4Address() *string {
	return s.PrivateIpv4Address
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses) SetEipAllocationId(v string) *AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	s.EipAllocationId = &v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses) SetPrivateIpv4Address(v string) *AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	s.PrivateIpv4Address = &v
	return s
}

func (s *AddIpAddressesToEgressProxyIpPoolRequestZoneMappingsIpAddresses) Validate() error {
	return dara.Validate(s)
}
