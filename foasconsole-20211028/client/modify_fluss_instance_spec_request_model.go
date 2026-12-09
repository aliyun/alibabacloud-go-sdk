// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyFlussInstanceSpecRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFlussResourceSpec(v *FlussResourceSpec) *ModifyFlussInstanceSpecRequest
	GetFlussResourceSpec() *FlussResourceSpec
	SetInstanceId(v string) *ModifyFlussInstanceSpecRequest
	GetInstanceId() *string
	SetPromotionCode(v string) *ModifyFlussInstanceSpecRequest
	GetPromotionCode() *string
	SetRegion(v string) *ModifyFlussInstanceSpecRequest
	GetRegion() *string
	SetUsePromotionCode(v bool) *ModifyFlussInstanceSpecRequest
	GetUsePromotionCode() *bool
}

type ModifyFlussInstanceSpecRequest struct {
	// The target resource specifications after the modification. Specify the value based on the `FlussResourceSpec` structure. For example, you can specify the node specifications for TabletServer in the target specifications.
	//
	// This parameter is required.
	FlussResourceSpec *FlussResourceSpec `json:"FlussResourceSpec,omitempty" xml:"FlussResourceSpec,omitempty"`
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

func (s ModifyFlussInstanceSpecRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyFlussInstanceSpecRequest) GoString() string {
	return s.String()
}

func (s *ModifyFlussInstanceSpecRequest) GetFlussResourceSpec() *FlussResourceSpec {
	return s.FlussResourceSpec
}

func (s *ModifyFlussInstanceSpecRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyFlussInstanceSpecRequest) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *ModifyFlussInstanceSpecRequest) GetRegion() *string {
	return s.Region
}

func (s *ModifyFlussInstanceSpecRequest) GetUsePromotionCode() *bool {
	return s.UsePromotionCode
}

func (s *ModifyFlussInstanceSpecRequest) SetFlussResourceSpec(v *FlussResourceSpec) *ModifyFlussInstanceSpecRequest {
	s.FlussResourceSpec = v
	return s
}

func (s *ModifyFlussInstanceSpecRequest) SetInstanceId(v string) *ModifyFlussInstanceSpecRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyFlussInstanceSpecRequest) SetPromotionCode(v string) *ModifyFlussInstanceSpecRequest {
	s.PromotionCode = &v
	return s
}

func (s *ModifyFlussInstanceSpecRequest) SetRegion(v string) *ModifyFlussInstanceSpecRequest {
	s.Region = &v
	return s
}

func (s *ModifyFlussInstanceSpecRequest) SetUsePromotionCode(v bool) *ModifyFlussInstanceSpecRequest {
	s.UsePromotionCode = &v
	return s
}

func (s *ModifyFlussInstanceSpecRequest) Validate() error {
	if s.FlussResourceSpec != nil {
		if err := s.FlussResourceSpec.Validate(); err != nil {
			return err
		}
	}
	return nil
}
