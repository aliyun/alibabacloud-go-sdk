// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddInboundEndpointRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *AddInboundEndpointRequest
	GetClientToken() *string
	SetIpConfig(v []*AddInboundEndpointRequestIpConfig) *AddInboundEndpointRequest
	GetIpConfig() []*AddInboundEndpointRequestIpConfig
	SetLang(v string) *AddInboundEndpointRequest
	GetLang() *string
	SetName(v string) *AddInboundEndpointRequest
	GetName() *string
	SetSecurityGroupId(v string) *AddInboundEndpointRequest
	GetSecurityGroupId() *string
	SetSpecVersion(v string) *AddInboundEndpointRequest
	GetSpecVersion() *string
	SetVpcId(v string) *AddInboundEndpointRequest
	GetVpcId() *string
	SetVpcRegionId(v string) *AddInboundEndpointRequest
	GetVpcRegionId() *string
}

type AddInboundEndpointRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 6447728c8578e66aacf062d2df4446dc
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The list of IP configurations.
	//
	// This parameter is required.
	IpConfig []*AddInboundEndpointRequestIpConfig `json:"IpConfig,omitempty" xml:"IpConfig,omitempty" type:"Repeated"`
	// The language.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The name of the endpoint.
	//
	// This parameter is required.
	//
	// example:
	//
	// Test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the security group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sg-8vb3sigz86xc-group-test
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The specification version.
	//
	// Valid values:
	//
	// - standard: Standard Edition.
	//
	// This parameter is required.
	//
	// example:
	//
	// standard
	SpecVersion *string `json:"SpecVersion,omitempty" xml:"SpecVersion,omitempty"`
	// The ID of the inbound VPC.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-1111
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The region ID of the inbound VPC.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	VpcRegionId *string `json:"VpcRegionId,omitempty" xml:"VpcRegionId,omitempty"`
}

func (s AddInboundEndpointRequest) String() string {
	return dara.Prettify(s)
}

func (s AddInboundEndpointRequest) GoString() string {
	return s.String()
}

func (s *AddInboundEndpointRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddInboundEndpointRequest) GetIpConfig() []*AddInboundEndpointRequestIpConfig {
	return s.IpConfig
}

func (s *AddInboundEndpointRequest) GetLang() *string {
	return s.Lang
}

func (s *AddInboundEndpointRequest) GetName() *string {
	return s.Name
}

func (s *AddInboundEndpointRequest) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *AddInboundEndpointRequest) GetSpecVersion() *string {
	return s.SpecVersion
}

func (s *AddInboundEndpointRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *AddInboundEndpointRequest) GetVpcRegionId() *string {
	return s.VpcRegionId
}

func (s *AddInboundEndpointRequest) SetClientToken(v string) *AddInboundEndpointRequest {
	s.ClientToken = &v
	return s
}

func (s *AddInboundEndpointRequest) SetIpConfig(v []*AddInboundEndpointRequestIpConfig) *AddInboundEndpointRequest {
	s.IpConfig = v
	return s
}

func (s *AddInboundEndpointRequest) SetLang(v string) *AddInboundEndpointRequest {
	s.Lang = &v
	return s
}

func (s *AddInboundEndpointRequest) SetName(v string) *AddInboundEndpointRequest {
	s.Name = &v
	return s
}

func (s *AddInboundEndpointRequest) SetSecurityGroupId(v string) *AddInboundEndpointRequest {
	s.SecurityGroupId = &v
	return s
}

func (s *AddInboundEndpointRequest) SetSpecVersion(v string) *AddInboundEndpointRequest {
	s.SpecVersion = &v
	return s
}

func (s *AddInboundEndpointRequest) SetVpcId(v string) *AddInboundEndpointRequest {
	s.VpcId = &v
	return s
}

func (s *AddInboundEndpointRequest) SetVpcRegionId(v string) *AddInboundEndpointRequest {
	s.VpcRegionId = &v
	return s
}

func (s *AddInboundEndpointRequest) Validate() error {
	if s.IpConfig != nil {
		for _, item := range s.IpConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AddInboundEndpointRequestIpConfig struct {
	// The zone ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou-a
	AzId *string `json:"AzId,omitempty" xml:"AzId,omitempty"`
	// The subnet mask, which is the IPv4 CIDR block of the vSwitch.
	//
	// This parameter is required.
	//
	// example:
	//
	// 172.16.0.0/24
	CidrBlock *string `json:"CidrBlock,omitempty" xml:"CidrBlock,omitempty"`
	// An IP address within the range specified by the subnet mask.
	//
	// example:
	//
	// 172.16.xx.xx
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The vSwitch ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-uf6977mmldnp52nrdcoc7
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
}

func (s AddInboundEndpointRequestIpConfig) String() string {
	return dara.Prettify(s)
}

func (s AddInboundEndpointRequestIpConfig) GoString() string {
	return s.String()
}

func (s *AddInboundEndpointRequestIpConfig) GetAzId() *string {
	return s.AzId
}

func (s *AddInboundEndpointRequestIpConfig) GetCidrBlock() *string {
	return s.CidrBlock
}

func (s *AddInboundEndpointRequestIpConfig) GetIp() *string {
	return s.Ip
}

func (s *AddInboundEndpointRequestIpConfig) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *AddInboundEndpointRequestIpConfig) SetAzId(v string) *AddInboundEndpointRequestIpConfig {
	s.AzId = &v
	return s
}

func (s *AddInboundEndpointRequestIpConfig) SetCidrBlock(v string) *AddInboundEndpointRequestIpConfig {
	s.CidrBlock = &v
	return s
}

func (s *AddInboundEndpointRequestIpConfig) SetIp(v string) *AddInboundEndpointRequestIpConfig {
	s.Ip = &v
	return s
}

func (s *AddInboundEndpointRequestIpConfig) SetVSwitchId(v string) *AddInboundEndpointRequestIpConfig {
	s.VSwitchId = &v
	return s
}

func (s *AddInboundEndpointRequestIpConfig) Validate() error {
	return dara.Validate(s)
}
