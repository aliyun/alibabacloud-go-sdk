// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChargeType(v string) *CreateGatewayRequest
	GetChargeType() *string
	SetGatewayEdition(v string) *CreateGatewayRequest
	GetGatewayEdition() *string
	SetGatewayMode(v string) *CreateGatewayRequest
	GetGatewayMode() *string
	SetGatewayType(v string) *CreateGatewayRequest
	GetGatewayType() *string
	SetLogConfig(v *CreateGatewayRequestLogConfig) *CreateGatewayRequest
	GetLogConfig() *CreateGatewayRequestLogConfig
	SetName(v string) *CreateGatewayRequest
	GetName() *string
	SetNetworkAccessConfig(v *CreateGatewayRequestNetworkAccessConfig) *CreateGatewayRequest
	GetNetworkAccessConfig() *CreateGatewayRequestNetworkAccessConfig
	SetResourceGroupId(v string) *CreateGatewayRequest
	GetResourceGroupId() *string
	SetSpec(v string) *CreateGatewayRequest
	GetSpec() *string
	SetTag(v []*CreateGatewayRequestTag) *CreateGatewayRequest
	GetTag() []*CreateGatewayRequestTag
	SetVpcId(v string) *CreateGatewayRequest
	GetVpcId() *string
	SetZoneConfig(v *CreateGatewayRequestZoneConfig) *CreateGatewayRequest
	GetZoneConfig() *CreateGatewayRequestZoneConfig
}

type CreateGatewayRequest struct {
	// The billing method. This parameter is required for Serverless instances and must be set to POSTPAY.
	//
	// example:
	//
	// POSTPAY
	ChargeType *string `json:"chargeType,omitempty" xml:"chargeType,omitempty"`
	// The gateway instance edition. Valid values:
	//
	// - Professional: Standard instance.
	//
	// - Serverless: Serverless instance.
	//
	// - MultiTenantServerless: Multi-tenant Serverless instance.
	//
	// - Unknown: Unknown.
	//
	// example:
	//
	// Professional
	GatewayEdition *string `json:"gatewayEdition,omitempty" xml:"gatewayEdition,omitempty"`
	// The running mode for AI multi-tenant V2. The default value is ENTERPRISE. This parameter is only allowed for AI and MultiTenantServerless gateways.
	//
	// example:
	//
	// ENTERPRISE
	GatewayMode *string `json:"gatewayMode,omitempty" xml:"gatewayMode,omitempty"`
	// The gateway type. This parameter must be explicitly set to AI for AI Serverless or multi-tenant gateways.
	//
	// example:
	//
	// API
	GatewayType *string `json:"gatewayType,omitempty" xml:"gatewayType,omitempty"`
	// The log configuration of the gateway.
	LogConfig *CreateGatewayRequestLogConfig `json:"logConfig,omitempty" xml:"logConfig,omitempty" type:"Struct"`
	// The name of the gateway. This parameter is required for all instance types.
	//
	// example:
	//
	// test-ceshi
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network access configuration. This parameter is required. If it is not provided, the service returns an InvalidParameter.IsEmpty (400) error.
	NetworkAccessConfig *CreateGatewayRequestNetworkAccessConfig `json:"networkAccessConfig,omitempty" xml:"networkAccessConfig,omitempty" type:"Struct"`
	// The ID of the resource group to which the gateway belongs.
	//
	// example:
	//
	// rg-ahr5uil8raz0rq3b
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The node specifications. This parameter is required for Serverless instances.
	//
	// example:
	//
	// apigw.dev.x1
	Spec *string `json:"spec,omitempty" xml:"spec,omitempty"`
	// The list of tags for the gateway.
	Tag []*CreateGatewayRequestTag `json:"tag,omitempty" xml:"tag,omitempty" type:"Repeated"`
	// The VPC ID. This parameter is required for all instance types.
	//
	// example:
	//
	// vpc-zm0x16tomfiat1mk9f6rs
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
	// The zone configuration. This parameter is required for all instance types.
	ZoneConfig *CreateGatewayRequestZoneConfig `json:"zoneConfig,omitempty" xml:"zoneConfig,omitempty" type:"Struct"`
}

func (s CreateGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *CreateGatewayRequest) GetGatewayEdition() *string {
	return s.GatewayEdition
}

func (s *CreateGatewayRequest) GetGatewayMode() *string {
	return s.GatewayMode
}

func (s *CreateGatewayRequest) GetGatewayType() *string {
	return s.GatewayType
}

func (s *CreateGatewayRequest) GetLogConfig() *CreateGatewayRequestLogConfig {
	return s.LogConfig
}

func (s *CreateGatewayRequest) GetName() *string {
	return s.Name
}

func (s *CreateGatewayRequest) GetNetworkAccessConfig() *CreateGatewayRequestNetworkAccessConfig {
	return s.NetworkAccessConfig
}

func (s *CreateGatewayRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateGatewayRequest) GetSpec() *string {
	return s.Spec
}

func (s *CreateGatewayRequest) GetTag() []*CreateGatewayRequestTag {
	return s.Tag
}

func (s *CreateGatewayRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateGatewayRequest) GetZoneConfig() *CreateGatewayRequestZoneConfig {
	return s.ZoneConfig
}

func (s *CreateGatewayRequest) SetChargeType(v string) *CreateGatewayRequest {
	s.ChargeType = &v
	return s
}

func (s *CreateGatewayRequest) SetGatewayEdition(v string) *CreateGatewayRequest {
	s.GatewayEdition = &v
	return s
}

func (s *CreateGatewayRequest) SetGatewayMode(v string) *CreateGatewayRequest {
	s.GatewayMode = &v
	return s
}

func (s *CreateGatewayRequest) SetGatewayType(v string) *CreateGatewayRequest {
	s.GatewayType = &v
	return s
}

func (s *CreateGatewayRequest) SetLogConfig(v *CreateGatewayRequestLogConfig) *CreateGatewayRequest {
	s.LogConfig = v
	return s
}

func (s *CreateGatewayRequest) SetName(v string) *CreateGatewayRequest {
	s.Name = &v
	return s
}

func (s *CreateGatewayRequest) SetNetworkAccessConfig(v *CreateGatewayRequestNetworkAccessConfig) *CreateGatewayRequest {
	s.NetworkAccessConfig = v
	return s
}

func (s *CreateGatewayRequest) SetResourceGroupId(v string) *CreateGatewayRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateGatewayRequest) SetSpec(v string) *CreateGatewayRequest {
	s.Spec = &v
	return s
}

func (s *CreateGatewayRequest) SetTag(v []*CreateGatewayRequestTag) *CreateGatewayRequest {
	s.Tag = v
	return s
}

func (s *CreateGatewayRequest) SetVpcId(v string) *CreateGatewayRequest {
	s.VpcId = &v
	return s
}

func (s *CreateGatewayRequest) SetZoneConfig(v *CreateGatewayRequestZoneConfig) *CreateGatewayRequest {
	s.ZoneConfig = v
	return s
}

func (s *CreateGatewayRequest) Validate() error {
	if s.LogConfig != nil {
		if err := s.LogConfig.Validate(); err != nil {
			return err
		}
	}
	if s.NetworkAccessConfig != nil {
		if err := s.NetworkAccessConfig.Validate(); err != nil {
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
	if s.ZoneConfig != nil {
		if err := s.ZoneConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateGatewayRequestLogConfig struct {
	// The Simple Log Service (SLS) configuration used to control gateway log collection.
	Sls *CreateGatewayRequestLogConfigSls `json:"sls,omitempty" xml:"sls,omitempty" type:"Struct"`
}

func (s CreateGatewayRequestLogConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequestLogConfig) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequestLogConfig) GetSls() *CreateGatewayRequestLogConfigSls {
	return s.Sls
}

func (s *CreateGatewayRequestLogConfig) SetSls(v *CreateGatewayRequestLogConfigSls) *CreateGatewayRequestLogConfig {
	s.Sls = v
	return s
}

func (s *CreateGatewayRequestLogConfig) Validate() error {
	if s.Sls != nil {
		if err := s.Sls.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateGatewayRequestLogConfigSls struct {
	// Specifies whether to enable SLS log collection.
	//
	// example:
	//
	// false
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
}

func (s CreateGatewayRequestLogConfigSls) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequestLogConfigSls) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequestLogConfigSls) GetEnable() *bool {
	return s.Enable
}

func (s *CreateGatewayRequestLogConfigSls) SetEnable(v bool) *CreateGatewayRequestLogConfigSls {
	s.Enable = &v
	return s
}

func (s *CreateGatewayRequestLogConfigSls) Validate() error {
	return dara.Validate(s)
}

type CreateGatewayRequestNetworkAccessConfig struct {
	// The endpoint security group ID. This parameter is required when a multi-tenant API gateway or multi-tenant AI gateway Enterprise Edition uses private network or dual-entry access. It must be an unmanaged security group in the user VPC. Do not pass this parameter for public network requests.
	//
	// example:
	//
	// sg-bp1example123456789
	EndpointSecurityGroupId *string `json:"endpointSecurityGroupId,omitempty" xml:"endpointSecurityGroupId,omitempty"`
	// The network access type, such as Internet.
	//
	// example:
	//
	// Internet
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateGatewayRequestNetworkAccessConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequestNetworkAccessConfig) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequestNetworkAccessConfig) GetEndpointSecurityGroupId() *string {
	return s.EndpointSecurityGroupId
}

func (s *CreateGatewayRequestNetworkAccessConfig) GetType() *string {
	return s.Type
}

func (s *CreateGatewayRequestNetworkAccessConfig) SetEndpointSecurityGroupId(v string) *CreateGatewayRequestNetworkAccessConfig {
	s.EndpointSecurityGroupId = &v
	return s
}

func (s *CreateGatewayRequestNetworkAccessConfig) SetType(v string) *CreateGatewayRequestNetworkAccessConfig {
	s.Type = &v
	return s
}

func (s *CreateGatewayRequestNetworkAccessConfig) Validate() error {
	return dara.Validate(s)
}

type CreateGatewayRequestTag struct {
	// The key of the tag.
	//
	// example:
	//
	// key
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The value of the tag.
	//
	// example:
	//
	// value
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateGatewayRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequestTag) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateGatewayRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateGatewayRequestTag) SetKey(v string) *CreateGatewayRequestTag {
	s.Key = &v
	return s
}

func (s *CreateGatewayRequestTag) SetValue(v string) *CreateGatewayRequestTag {
	s.Value = &v
	return s
}

func (s *CreateGatewayRequestTag) Validate() error {
	return dara.Validate(s)
}

type CreateGatewayRequestZoneConfig struct {
	// The zone selection method, such as Manual.
	//
	// example:
	//
	// Manual
	SelectOption *string `json:"selectOption,omitempty" xml:"selectOption,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-xxx
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The list of supported zones. At least two zones are required.
	Zones []*CreateGatewayRequestZoneConfigZones `json:"zones,omitempty" xml:"zones,omitempty" type:"Repeated"`
}

func (s CreateGatewayRequestZoneConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequestZoneConfig) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequestZoneConfig) GetSelectOption() *string {
	return s.SelectOption
}

func (s *CreateGatewayRequestZoneConfig) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateGatewayRequestZoneConfig) GetZones() []*CreateGatewayRequestZoneConfigZones {
	return s.Zones
}

func (s *CreateGatewayRequestZoneConfig) SetSelectOption(v string) *CreateGatewayRequestZoneConfig {
	s.SelectOption = &v
	return s
}

func (s *CreateGatewayRequestZoneConfig) SetVSwitchId(v string) *CreateGatewayRequestZoneConfig {
	s.VSwitchId = &v
	return s
}

func (s *CreateGatewayRequestZoneConfig) SetZones(v []*CreateGatewayRequestZoneConfigZones) *CreateGatewayRequestZoneConfig {
	s.Zones = v
	return s
}

func (s *CreateGatewayRequestZoneConfig) Validate() error {
	if s.Zones != nil {
		for _, item := range s.Zones {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateGatewayRequestZoneConfigZones struct {
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-xx
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The zone ID, such as cn-hangzhou-j.
	//
	// example:
	//
	// cn-hangzhou-j
	ZoneId *string `json:"zoneId,omitempty" xml:"zoneId,omitempty"`
}

func (s CreateGatewayRequestZoneConfigZones) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayRequestZoneConfigZones) GoString() string {
	return s.String()
}

func (s *CreateGatewayRequestZoneConfigZones) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateGatewayRequestZoneConfigZones) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateGatewayRequestZoneConfigZones) SetVSwitchId(v string) *CreateGatewayRequestZoneConfigZones {
	s.VSwitchId = &v
	return s
}

func (s *CreateGatewayRequestZoneConfigZones) SetZoneId(v string) *CreateGatewayRequestZoneConfigZones {
	s.ZoneId = &v
	return s
}

func (s *CreateGatewayRequestZoneConfigZones) Validate() error {
	return dara.Validate(s)
}
