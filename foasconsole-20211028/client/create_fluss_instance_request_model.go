// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFlussInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoRenew(v string) *CreateFlussInstanceRequest
	GetAutoRenew() *string
	SetDuration(v int32) *CreateFlussInstanceRequest
	GetDuration() *int32
	SetFlussResourceSpec(v *FlussResourceSpec) *CreateFlussInstanceRequest
	GetFlussResourceSpec() *FlussResourceSpec
	SetHa(v string) *CreateFlussInstanceRequest
	GetHa() *string
	SetInstanceName(v string) *CreateFlussInstanceRequest
	GetInstanceName() *string
	SetPricingCycle(v string) *CreateFlussInstanceRequest
	GetPricingCycle() *string
	SetPromotionCode(v string) *CreateFlussInstanceRequest
	GetPromotionCode() *string
	SetRegion(v string) *CreateFlussInstanceRequest
	GetRegion() *string
	SetUsePromotionCode(v bool) *CreateFlussInstanceRequest
	GetUsePromotionCode() *bool
	SetVSwitchIds(v []*string) *CreateFlussInstanceRequest
	GetVSwitchIds() []*string
	SetVpcId(v string) *CreateFlussInstanceRequest
	GetVpcId() *string
}

type CreateFlussInstanceRequest struct {
	// Specifies whether to enable auto-renewal for the instance.
	//
	// example:
	//
	// false
	AutoRenew *string `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// The subscription duration. The unit is specified by `PricingCycle`.
	//
	// This parameter is required.
	//
	// example:
	//
	// 6
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The resource specifications of the Fluss instance, including the specifications and quantity of TabletServers, the cloud disk capacity, and the fixed and elastic compute resources for lake-stream integration synchronization.
	//
	// This parameter is required.
	FlussResourceSpec *FlussResourceSpec `json:"FlussResourceSpec,omitempty" xml:"FlussResourceSpec,omitempty"`
	// Specifies whether to enable cross-zone high-availability deployment.
	//
	// example:
	//
	// false
	Ha *string `json:"Ha,omitempty" xml:"Ha,omitempty"`
	// The name of the Fluss instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// fluss-test
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The unit of the subscription duration. Only `Year` and `Month` are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// Month
	PricingCycle *string `json:"PricingCycle,omitempty" xml:"PricingCycle,omitempty"`
	// The coupon code used for this subscription.
	//
	// example:
	//
	// 500043499350689
	PromotionCode *string `json:"PromotionCode,omitempty" xml:"PromotionCode,omitempty"`
	// The ID of the region where the Fluss instance is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// Specifies whether to use a coupon for this subscription.
	UsePromotionCode *bool `json:"UsePromotionCode,omitempty" xml:"UsePromotionCode,omitempty"`
	// The IDs of the vSwitches used to deploy the Fluss instance. Each vSwitch corresponds to a zone.
	//
	// This parameter is required.
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The ID of the virtual private cloud (VPC) where the Fluss instance is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-2ze9xoh8qyt1rnxfmfcdi
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateFlussInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFlussInstanceRequest) GoString() string {
	return s.String()
}

func (s *CreateFlussInstanceRequest) GetAutoRenew() *string {
	return s.AutoRenew
}

func (s *CreateFlussInstanceRequest) GetDuration() *int32 {
	return s.Duration
}

func (s *CreateFlussInstanceRequest) GetFlussResourceSpec() *FlussResourceSpec {
	return s.FlussResourceSpec
}

func (s *CreateFlussInstanceRequest) GetHa() *string {
	return s.Ha
}

func (s *CreateFlussInstanceRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *CreateFlussInstanceRequest) GetPricingCycle() *string {
	return s.PricingCycle
}

func (s *CreateFlussInstanceRequest) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *CreateFlussInstanceRequest) GetRegion() *string {
	return s.Region
}

func (s *CreateFlussInstanceRequest) GetUsePromotionCode() *bool {
	return s.UsePromotionCode
}

func (s *CreateFlussInstanceRequest) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *CreateFlussInstanceRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateFlussInstanceRequest) SetAutoRenew(v string) *CreateFlussInstanceRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateFlussInstanceRequest) SetDuration(v int32) *CreateFlussInstanceRequest {
	s.Duration = &v
	return s
}

func (s *CreateFlussInstanceRequest) SetFlussResourceSpec(v *FlussResourceSpec) *CreateFlussInstanceRequest {
	s.FlussResourceSpec = v
	return s
}

func (s *CreateFlussInstanceRequest) SetHa(v string) *CreateFlussInstanceRequest {
	s.Ha = &v
	return s
}

func (s *CreateFlussInstanceRequest) SetInstanceName(v string) *CreateFlussInstanceRequest {
	s.InstanceName = &v
	return s
}

func (s *CreateFlussInstanceRequest) SetPricingCycle(v string) *CreateFlussInstanceRequest {
	s.PricingCycle = &v
	return s
}

func (s *CreateFlussInstanceRequest) SetPromotionCode(v string) *CreateFlussInstanceRequest {
	s.PromotionCode = &v
	return s
}

func (s *CreateFlussInstanceRequest) SetRegion(v string) *CreateFlussInstanceRequest {
	s.Region = &v
	return s
}

func (s *CreateFlussInstanceRequest) SetUsePromotionCode(v bool) *CreateFlussInstanceRequest {
	s.UsePromotionCode = &v
	return s
}

func (s *CreateFlussInstanceRequest) SetVSwitchIds(v []*string) *CreateFlussInstanceRequest {
	s.VSwitchIds = v
	return s
}

func (s *CreateFlussInstanceRequest) SetVpcId(v string) *CreateFlussInstanceRequest {
	s.VpcId = &v
	return s
}

func (s *CreateFlussInstanceRequest) Validate() error {
	if s.FlussResourceSpec != nil {
		if err := s.FlussResourceSpec.Validate(); err != nil {
			return err
		}
	}
	return nil
}
