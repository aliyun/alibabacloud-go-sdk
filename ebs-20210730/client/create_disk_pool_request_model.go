// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDiskPoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCapacityGb(v int64) *CreateDiskPoolRequest
	GetCapacityGb() *int64
	SetClientToken(v string) *CreateDiskPoolRequest
	GetClientToken() *string
	SetDiskPoolName(v string) *CreateDiskPoolRequest
	GetDiskPoolName() *string
	SetEnableAutoExpand(v bool) *CreateDiskPoolRequest
	GetEnableAutoExpand() *bool
	SetExpandTargetThreshold(v float64) *CreateDiskPoolRequest
	GetExpandTargetThreshold() *float64
	SetExpandTriggerFreeThreshold(v float64) *CreateDiskPoolRequest
	GetExpandTriggerFreeThreshold() *float64
	SetPaymentType(v string) *CreateDiskPoolRequest
	GetPaymentType() *string
	SetRegionId(v string) *CreateDiskPoolRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateDiskPoolRequest
	GetResourceGroupId() *string
	SetTag(v []*CreateDiskPoolRequestTag) *CreateDiskPoolRequest
	GetTag() []*CreateDiskPoolRequestTag
	SetType(v string) *CreateDiskPoolRequest
	GetType() *string
	SetZoneId(v string) *CreateDiskPoolRequest
	GetZoneId() *string
}

type CreateDiskPoolRequest struct {
	// The capacity of the disk pool in GiB.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10240
	CapacityGb *int64 `json:"CapacityGb,omitempty" xml:"CapacityGb,omitempty"`
	// The client token that is used to identify the request.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665544****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The name of the disk pool.
	//
	// example:
	//
	// test
	DiskPoolName *string `json:"DiskPoolName,omitempty" xml:"DiskPoolName,omitempty"`
	// Specifies whether to enable automatic capacity expansion. Default value: false.
	//
	// example:
	//
	// true
	EnableAutoExpand *bool `json:"EnableAutoExpand,omitempty" xml:"EnableAutoExpand,omitempty"`
	// The expansion step used to calculate the automatically expanded capacity. The expanded capacity equals the total capacity of the disk pool multiplied by the expansion step. Valid values: 0.1 to 1, which corresponds to 10% to 100%. Default value: 0.1.
	//
	// example:
	//
	// 0.1
	ExpandTargetThreshold *float64 `json:"ExpandTargetThreshold,omitempty" xml:"ExpandTargetThreshold,omitempty"`
	// The percentage of remaining capacity in the disk pool that triggers capacity expansion. When the percentage of remaining capacity in the disk pool is less than or equal to the trigger threshold, automatic capacity expansion is triggered. Valid values: 0.1 to 0.5, which corresponds to 10% to 50%. Default value: 0.4.
	//
	// example:
	//
	// 0.2
	ExpandTriggerFreeThreshold *float64 `json:"ExpandTriggerFreeThreshold,omitempty" xml:"ExpandTriggerFreeThreshold,omitempty"`
	// The billing method. Only pay-as-you-go is supported. Default value: POSTPAY.
	//
	// example:
	//
	// POSTPAY
	PaymentType *string `json:"PaymentType,omitempty" xml:"PaymentType,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group. This parameter is not supported.
	//
	// example:
	//
	// rg-aekz*****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The tag key-value pairs of the resource. This parameter is not supported.
	//
	// example:
	//
	// []
	Tag []*CreateDiskPoolRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The type of the disk pool. Valid values:
	//
	// - Standard: Basic.
	//
	// This parameter is required.
	//
	// example:
	//
	// Standard
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The zone ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai-f
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateDiskPoolRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDiskPoolRequest) GoString() string {
	return s.String()
}

func (s *CreateDiskPoolRequest) GetCapacityGb() *int64 {
	return s.CapacityGb
}

func (s *CreateDiskPoolRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateDiskPoolRequest) GetDiskPoolName() *string {
	return s.DiskPoolName
}

func (s *CreateDiskPoolRequest) GetEnableAutoExpand() *bool {
	return s.EnableAutoExpand
}

func (s *CreateDiskPoolRequest) GetExpandTargetThreshold() *float64 {
	return s.ExpandTargetThreshold
}

func (s *CreateDiskPoolRequest) GetExpandTriggerFreeThreshold() *float64 {
	return s.ExpandTriggerFreeThreshold
}

func (s *CreateDiskPoolRequest) GetPaymentType() *string {
	return s.PaymentType
}

func (s *CreateDiskPoolRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDiskPoolRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateDiskPoolRequest) GetTag() []*CreateDiskPoolRequestTag {
	return s.Tag
}

func (s *CreateDiskPoolRequest) GetType() *string {
	return s.Type
}

func (s *CreateDiskPoolRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateDiskPoolRequest) SetCapacityGb(v int64) *CreateDiskPoolRequest {
	s.CapacityGb = &v
	return s
}

func (s *CreateDiskPoolRequest) SetClientToken(v string) *CreateDiskPoolRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateDiskPoolRequest) SetDiskPoolName(v string) *CreateDiskPoolRequest {
	s.DiskPoolName = &v
	return s
}

func (s *CreateDiskPoolRequest) SetEnableAutoExpand(v bool) *CreateDiskPoolRequest {
	s.EnableAutoExpand = &v
	return s
}

func (s *CreateDiskPoolRequest) SetExpandTargetThreshold(v float64) *CreateDiskPoolRequest {
	s.ExpandTargetThreshold = &v
	return s
}

func (s *CreateDiskPoolRequest) SetExpandTriggerFreeThreshold(v float64) *CreateDiskPoolRequest {
	s.ExpandTriggerFreeThreshold = &v
	return s
}

func (s *CreateDiskPoolRequest) SetPaymentType(v string) *CreateDiskPoolRequest {
	s.PaymentType = &v
	return s
}

func (s *CreateDiskPoolRequest) SetRegionId(v string) *CreateDiskPoolRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDiskPoolRequest) SetResourceGroupId(v string) *CreateDiskPoolRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateDiskPoolRequest) SetTag(v []*CreateDiskPoolRequestTag) *CreateDiskPoolRequest {
	s.Tag = v
	return s
}

func (s *CreateDiskPoolRequest) SetType(v string) *CreateDiskPoolRequest {
	s.Type = &v
	return s
}

func (s *CreateDiskPoolRequest) SetZoneId(v string) *CreateDiskPoolRequest {
	s.ZoneId = &v
	return s
}

func (s *CreateDiskPoolRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateDiskPoolRequestTag struct {
	// The tag key of the resource. Valid values of N: 1 to 20. The tag key cannot be an empty string. It can be up to 128 characters in length and cannot start with aliyun or acs:. It cannot contain http:// or https://.
	//
	// example:
	//
	// tag-key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the resource. Valid values of N: 1 to 20. The tag value can be an empty string. It can be up to 128 characters in length and cannot start with acs:. It cannot contain http:// or https://.
	//
	// example:
	//
	// tag-value
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateDiskPoolRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateDiskPoolRequestTag) GoString() string {
	return s.String()
}

func (s *CreateDiskPoolRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateDiskPoolRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateDiskPoolRequestTag) SetKey(v string) *CreateDiskPoolRequestTag {
	s.Key = &v
	return s
}

func (s *CreateDiskPoolRequestTag) SetValue(v string) *CreateDiskPoolRequestTag {
	s.Value = &v
	return s
}

func (s *CreateDiskPoolRequestTag) Validate() error {
	return dara.Validate(s)
}
