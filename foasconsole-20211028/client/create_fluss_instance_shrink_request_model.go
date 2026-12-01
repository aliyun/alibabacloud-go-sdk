// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFlussInstanceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoRenew(v string) *CreateFlussInstanceShrinkRequest
	GetAutoRenew() *string
	SetDuration(v int32) *CreateFlussInstanceShrinkRequest
	GetDuration() *int32
	SetFlussResourceSpecShrink(v string) *CreateFlussInstanceShrinkRequest
	GetFlussResourceSpecShrink() *string
	SetHa(v string) *CreateFlussInstanceShrinkRequest
	GetHa() *string
	SetInstanceName(v string) *CreateFlussInstanceShrinkRequest
	GetInstanceName() *string
	SetPricingCycle(v string) *CreateFlussInstanceShrinkRequest
	GetPricingCycle() *string
	SetPromotionCode(v string) *CreateFlussInstanceShrinkRequest
	GetPromotionCode() *string
	SetRegion(v string) *CreateFlussInstanceShrinkRequest
	GetRegion() *string
	SetUsePromotionCode(v bool) *CreateFlussInstanceShrinkRequest
	GetUsePromotionCode() *bool
	SetVSwitchIdsShrink(v string) *CreateFlussInstanceShrinkRequest
	GetVSwitchIdsShrink() *string
	SetVpcId(v string) *CreateFlussInstanceShrinkRequest
	GetVpcId() *string
}

type CreateFlussInstanceShrinkRequest struct {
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
	FlussResourceSpecShrink *string `json:"FlussResourceSpec,omitempty" xml:"FlussResourceSpec,omitempty"`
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
	VSwitchIdsShrink *string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty"`
	// The ID of the virtual private cloud (VPC) where the Fluss instance is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-2ze9xoh8qyt1rnxfmfcdi
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateFlussInstanceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFlussInstanceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateFlussInstanceShrinkRequest) GetAutoRenew() *string {
	return s.AutoRenew
}

func (s *CreateFlussInstanceShrinkRequest) GetDuration() *int32 {
	return s.Duration
}

func (s *CreateFlussInstanceShrinkRequest) GetFlussResourceSpecShrink() *string {
	return s.FlussResourceSpecShrink
}

func (s *CreateFlussInstanceShrinkRequest) GetHa() *string {
	return s.Ha
}

func (s *CreateFlussInstanceShrinkRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *CreateFlussInstanceShrinkRequest) GetPricingCycle() *string {
	return s.PricingCycle
}

func (s *CreateFlussInstanceShrinkRequest) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *CreateFlussInstanceShrinkRequest) GetRegion() *string {
	return s.Region
}

func (s *CreateFlussInstanceShrinkRequest) GetUsePromotionCode() *bool {
	return s.UsePromotionCode
}

func (s *CreateFlussInstanceShrinkRequest) GetVSwitchIdsShrink() *string {
	return s.VSwitchIdsShrink
}

func (s *CreateFlussInstanceShrinkRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateFlussInstanceShrinkRequest) SetAutoRenew(v string) *CreateFlussInstanceShrinkRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetDuration(v int32) *CreateFlussInstanceShrinkRequest {
	s.Duration = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetFlussResourceSpecShrink(v string) *CreateFlussInstanceShrinkRequest {
	s.FlussResourceSpecShrink = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetHa(v string) *CreateFlussInstanceShrinkRequest {
	s.Ha = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetInstanceName(v string) *CreateFlussInstanceShrinkRequest {
	s.InstanceName = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetPricingCycle(v string) *CreateFlussInstanceShrinkRequest {
	s.PricingCycle = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetPromotionCode(v string) *CreateFlussInstanceShrinkRequest {
	s.PromotionCode = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetRegion(v string) *CreateFlussInstanceShrinkRequest {
	s.Region = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetUsePromotionCode(v bool) *CreateFlussInstanceShrinkRequest {
	s.UsePromotionCode = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetVSwitchIdsShrink(v string) *CreateFlussInstanceShrinkRequest {
	s.VSwitchIdsShrink = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) SetVpcId(v string) *CreateFlussInstanceShrinkRequest {
	s.VpcId = &v
	return s
}

func (s *CreateFlussInstanceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
