// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyFlussInstanceSpecShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFlussResourceSpecShrink(v string) *ModifyFlussInstanceSpecShrinkRequest
	GetFlussResourceSpecShrink() *string
	SetInstanceId(v string) *ModifyFlussInstanceSpecShrinkRequest
	GetInstanceId() *string
	SetPromotionCode(v string) *ModifyFlussInstanceSpecShrinkRequest
	GetPromotionCode() *string
	SetRegion(v string) *ModifyFlussInstanceSpecShrinkRequest
	GetRegion() *string
	SetUsePromotionCode(v bool) *ModifyFlussInstanceSpecShrinkRequest
	GetUsePromotionCode() *bool
}

type ModifyFlussInstanceSpecShrinkRequest struct {
	// The target resource specifications after the modification. Specify the value based on the `FlussResourceSpec` structure. For example, you can specify the node specifications for TabletServer in the target specifications.
	//
	// This parameter is required.
	FlussResourceSpecShrink *string `json:"FlussResourceSpec,omitempty" xml:"FlussResourceSpec,omitempty"`
	// The ID of the Apache Fluss instance whose resource specifications you want to modify.
	//
	// This parameter is required.
	//
	// example:
	//
	// fluss-cn-gyj4k2tbg01
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The coupon code used for this specification change.
	//
	// example:
	//
	// 500011220010099
	PromotionCode *string `json:"PromotionCode,omitempty" xml:"PromotionCode,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// Specifies whether to use a coupon for this specification change.
	UsePromotionCode *bool `json:"UsePromotionCode,omitempty" xml:"UsePromotionCode,omitempty"`
}

func (s ModifyFlussInstanceSpecShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyFlussInstanceSpecShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyFlussInstanceSpecShrinkRequest) GetFlussResourceSpecShrink() *string {
	return s.FlussResourceSpecShrink
}

func (s *ModifyFlussInstanceSpecShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyFlussInstanceSpecShrinkRequest) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *ModifyFlussInstanceSpecShrinkRequest) GetRegion() *string {
	return s.Region
}

func (s *ModifyFlussInstanceSpecShrinkRequest) GetUsePromotionCode() *bool {
	return s.UsePromotionCode
}

func (s *ModifyFlussInstanceSpecShrinkRequest) SetFlussResourceSpecShrink(v string) *ModifyFlussInstanceSpecShrinkRequest {
	s.FlussResourceSpecShrink = &v
	return s
}

func (s *ModifyFlussInstanceSpecShrinkRequest) SetInstanceId(v string) *ModifyFlussInstanceSpecShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyFlussInstanceSpecShrinkRequest) SetPromotionCode(v string) *ModifyFlussInstanceSpecShrinkRequest {
	s.PromotionCode = &v
	return s
}

func (s *ModifyFlussInstanceSpecShrinkRequest) SetRegion(v string) *ModifyFlussInstanceSpecShrinkRequest {
	s.Region = &v
	return s
}

func (s *ModifyFlussInstanceSpecShrinkRequest) SetUsePromotionCode(v bool) *ModifyFlussInstanceSpecShrinkRequest {
	s.UsePromotionCode = &v
	return s
}

func (s *ModifyFlussInstanceSpecShrinkRequest) Validate() error {
	return dara.Validate(s)
}
