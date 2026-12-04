// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLoadBalancerAddressTypeConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressType(v string) *UpdateLoadBalancerAddressTypeConfigRequest
	GetAddressType() *string
	SetClientToken(v string) *UpdateLoadBalancerAddressTypeConfigRequest
	GetClientToken() *string
	SetDryRun(v string) *UpdateLoadBalancerAddressTypeConfigRequest
	GetDryRun() *string
	SetLoadBalancerId(v string) *UpdateLoadBalancerAddressTypeConfigRequest
	GetLoadBalancerId() *string
	SetRetainResourceType(v []*string) *UpdateLoadBalancerAddressTypeConfigRequest
	GetRetainResourceType() []*string
	SetZoneMappings(v []*UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) *UpdateLoadBalancerAddressTypeConfigRequest
	GetZoneMappings() []*UpdateLoadBalancerAddressTypeConfigRequestZoneMappings
}

type UpdateLoadBalancerAddressTypeConfigRequest struct {
	// The target network type. Valid values:
	//
	// - **Internet**: The load balancing instance has a public IP address, and its DNS domain name is resolved to the public IP address. The load balancing instance can be accessed over the Internet.
	//
	// - **Intranet**: The load balancing instance has only a private IP address, and its DNS domain name is resolved to the private IP address. The load balancing instance can be accessed only within the internal network environment of the VPC where it resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// Internet
	AddressType *string `json:"AddressType,omitempty" xml:"AddressType,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// Generate a unique value from your client for this parameter. ClientToken supports only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request may be different.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665544****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: Sends a dry run request. The network type of the instance is not changed. The system checks whether the required parameters are specified, the request format is valid, and the business limits are met. If the check fails, the corresponding error is returned. If the check passes, the error code `DryRunOperation` is returned.
	//
	// - **false*	- (default): Sends a regular request. If the check passes, the system returns an HTTP 2xx status code and performs the operation.
	//
	// example:
	//
	// false
	DryRun *string `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance ID of the load balancing instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// alb-bp1o94dp5i6ea****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The types of resources that are automatically created by ALB and need to be retained. Settings can currently be configured as eip, which indicates EIPs. Automatic creation and attach operations apply to these resource types.
	RetainResourceType []*string `json:"RetainResourceType,omitempty" xml:"RetainResourceType,omitempty" type:"Repeated"`
	// The list of zone and vSwitch mappings. You can add up to 10 zones. If the current region supports two or more zones, you must add at least two zones.
	ZoneMappings []*UpdateLoadBalancerAddressTypeConfigRequestZoneMappings `json:"ZoneMappings,omitempty" xml:"ZoneMappings,omitempty" type:"Repeated"`
}

func (s UpdateLoadBalancerAddressTypeConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateLoadBalancerAddressTypeConfigRequest) GoString() string {
	return s.String()
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) GetAddressType() *string {
	return s.AddressType
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) GetDryRun() *string {
	return s.DryRun
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) GetRetainResourceType() []*string {
	return s.RetainResourceType
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) GetZoneMappings() []*UpdateLoadBalancerAddressTypeConfigRequestZoneMappings {
	return s.ZoneMappings
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) SetAddressType(v string) *UpdateLoadBalancerAddressTypeConfigRequest {
	s.AddressType = &v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) SetClientToken(v string) *UpdateLoadBalancerAddressTypeConfigRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) SetDryRun(v string) *UpdateLoadBalancerAddressTypeConfigRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) SetLoadBalancerId(v string) *UpdateLoadBalancerAddressTypeConfigRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) SetRetainResourceType(v []*string) *UpdateLoadBalancerAddressTypeConfigRequest {
	s.RetainResourceType = v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) SetZoneMappings(v []*UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) *UpdateLoadBalancerAddressTypeConfigRequest {
	s.ZoneMappings = v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequest) Validate() error {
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

type UpdateLoadBalancerAddressTypeConfigRequestZoneMappings struct {
	// The instance ID of the EIP. You can add up to 10 active zones.
	//
	// > This parameter is required when you invoke this operation to transform the network type from private network to public network.
	//
	// example:
	//
	// eip-bp1aedxso6u80u0qf****
	AllocationId *string `json:"AllocationId,omitempty" xml:"AllocationId,omitempty"`
	// The type of the EIP. Valid values:
	//
	// - Common (default): a standard EIP.
	//
	// - Anycast: an Anycast EIP.
	//
	// > For the regions that support binding Anycast EIPs to ALB instances, see [Limits](https://help.aliyun.com/document_detail/460727.html).
	//
	// example:
	//
	// Common
	EipType *string `json:"EipType,omitempty" xml:"EipType,omitempty"`
	// The vSwitch that corresponds to the zone. Each zone can use only one vSwitch and one subnet. You can add up to 10 zones. If the current region supports two or more zones, you must add at least two zones.
	//
	// example:
	//
	// vsw-bp10ttov87felojcn****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone ID of the load balancing instance. You can add up to 10 zones. If the current region supports two or more zones, you must add at least two zones.
	//
	// You can invoke [DescribeZones](https://help.aliyun.com/document_detail/189196.html) to query the active zone information that corresponds to a zone ID.
	//
	// example:
	//
	// cn-hangzhou-a
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) String() string {
	return dara.Prettify(s)
}

func (s UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) GoString() string {
	return s.String()
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) GetAllocationId() *string {
	return s.AllocationId
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) GetEipType() *string {
	return s.EipType
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) GetZoneId() *string {
	return s.ZoneId
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) SetAllocationId(v string) *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings {
	s.AllocationId = &v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) SetEipType(v string) *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings {
	s.EipType = &v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) SetVSwitchId(v string) *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings {
	s.VSwitchId = &v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) SetZoneId(v string) *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings {
	s.ZoneId = &v
	return s
}

func (s *UpdateLoadBalancerAddressTypeConfigRequestZoneMappings) Validate() error {
	return dara.Validate(s)
}
