// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveIpAddressesFromEgressProxyIpPoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *RemoveIpAddressesFromEgressProxyIpPoolRequest
	GetClientToken() *string
	SetDryRun(v bool) *RemoveIpAddressesFromEgressProxyIpPoolRequest
	GetDryRun() *bool
	SetEgressProxyIpPoolId(v string) *RemoveIpAddressesFromEgressProxyIpPoolRequest
	GetEgressProxyIpPoolId() *string
	SetZoneMappings(v []*RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) *RemoveIpAddressesFromEgressProxyIpPoolRequest
	GetZoneMappings() []*RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings
}

type RemoveIpAddressesFromEgressProxyIpPoolRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > Note If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request is different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - true: prechecks the request without removing addresses from the IP address pool. The system checks whether required parameters are specified, the request format is valid, and the service limits are met. If the request fails the precheck, the corresponding error is returned. If the request passes the precheck, the DryRunOperation error code is returned.
	//
	// - false (default): sends the request. If the request passes the precheck, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the egress proxy IP address pool from which you want to remove IP addresses.
	//
	// This parameter is required.
	//
	// example:
	//
	// eppool-gw80606a59ecc10****
	EgressProxyIpPoolId *string `json:"EgressProxyIpPoolId,omitempty" xml:"EgressProxyIpPoolId,omitempty"`
	// The zone mappings, which are used to specify the zones from which you want to remove IP addresses and the addresses to be removed.
	//
	// This parameter is required.
	ZoneMappings []*RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings `json:"ZoneMappings,omitempty" xml:"ZoneMappings,omitempty" type:"Repeated"`
}

func (s RemoveIpAddressesFromEgressProxyIpPoolRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveIpAddressesFromEgressProxyIpPoolRequest) GoString() string {
	return s.String()
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) GetEgressProxyIpPoolId() *string {
	return s.EgressProxyIpPoolId
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) GetZoneMappings() []*RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings {
	return s.ZoneMappings
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) SetClientToken(v string) *RemoveIpAddressesFromEgressProxyIpPoolRequest {
	s.ClientToken = &v
	return s
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) SetDryRun(v bool) *RemoveIpAddressesFromEgressProxyIpPoolRequest {
	s.DryRun = &v
	return s
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) SetEgressProxyIpPoolId(v string) *RemoveIpAddressesFromEgressProxyIpPoolRequest {
	s.EgressProxyIpPoolId = &v
	return s
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) SetZoneMappings(v []*RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) *RemoveIpAddressesFromEgressProxyIpPoolRequest {
	s.ZoneMappings = v
	return s
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequest) Validate() error {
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

type RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings struct {
	// The list of IP addresses to be removed.
	//
	// This parameter is required.
	IpAddresses []*RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses `json:"IpAddresses,omitempty" xml:"IpAddresses,omitempty" type:"Repeated"`
	// The zone ID. The zone must already exist in the egress proxy IP address pool.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai-a
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) String() string {
	return dara.Prettify(s)
}

func (s RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) GoString() string {
	return s.String()
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) GetIpAddresses() []*RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	return s.IpAddresses
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) GetZoneId() *string {
	return s.ZoneId
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) SetIpAddresses(v []*RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses) *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings {
	s.IpAddresses = v
	return s
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) SetZoneId(v string) *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings {
	s.ZoneId = &v
	return s
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappings) Validate() error {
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

type RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses struct {
	// The ID of the elastic IP address (EIP) to be removed. Specify this parameter only when the address type (AddressType) of the IP address pool is Internet.
	//
	// example:
	//
	// eip-2zep1zbmxnvoyt1vs****
	EipAllocationId *string `json:"EipAllocationId,omitempty" xml:"EipAllocationId,omitempty"`
	// The private IPv4 address to be removed. Specify this parameter only when the address type (AddressType) of the IP address pool is Intranet.
	//
	// example:
	//
	// 192.168.10.1
	PrivateIpv4Address *string `json:"PrivateIpv4Address,omitempty" xml:"PrivateIpv4Address,omitempty"`
}

func (s RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses) String() string {
	return dara.Prettify(s)
}

func (s RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses) GoString() string {
	return s.String()
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses) GetEipAllocationId() *string {
	return s.EipAllocationId
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses) GetPrivateIpv4Address() *string {
	return s.PrivateIpv4Address
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses) SetEipAllocationId(v string) *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	s.EipAllocationId = &v
	return s
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses) SetPrivateIpv4Address(v string) *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses {
	s.PrivateIpv4Address = &v
	return s
}

func (s *RemoveIpAddressesFromEgressProxyIpPoolRequestZoneMappingsIpAddresses) Validate() error {
	return dara.Validate(s)
}
