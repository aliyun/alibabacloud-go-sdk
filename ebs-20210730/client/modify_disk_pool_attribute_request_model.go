// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDiskPoolAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyDiskPoolAttributeRequest
	GetClientToken() *string
	SetDiskPoolId(v string) *ModifyDiskPoolAttributeRequest
	GetDiskPoolId() *string
	SetDiskPoolName(v string) *ModifyDiskPoolAttributeRequest
	GetDiskPoolName() *string
	SetEnableAutoExpand(v bool) *ModifyDiskPoolAttributeRequest
	GetEnableAutoExpand() *bool
	SetExpandTargetThreshold(v float64) *ModifyDiskPoolAttributeRequest
	GetExpandTargetThreshold() *float64
	SetExpandTriggerFreeThreshold(v float64) *ModifyDiskPoolAttributeRequest
	GetExpandTriggerFreeThreshold() *float64
	SetRegionId(v string) *ModifyDiskPoolAttributeRequest
	GetRegionId() *string
}

type ModifyDiskPoolAttributeRequest struct {
	// The client token that uniquely identifies the request.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665544****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the disk pool.
	//
	// This parameter is required.
	//
	// example:
	//
	// dp-xxxx
	DiskPoolId *string `json:"DiskPoolId,omitempty" xml:"DiskPoolId,omitempty"`
	// The name of the disk pool.
	//
	// example:
	//
	// test
	DiskPoolName *string `json:"DiskPoolName,omitempty" xml:"DiskPoolName,omitempty"`
	// Specifies whether to enable automatic capacity expansion.
	//
	// example:
	//
	// true
	EnableAutoExpand *bool `json:"EnableAutoExpand,omitempty" xml:"EnableAutoExpand,omitempty"`
	// The expansion step for automatic capacity expansion. The expanded capacity equals the total capacity of the disk pool multiplied by the expansion step. Valid values: 0.1 to 1, which indicates 10% to 100%.
	//
	// example:
	//
	// 0.1
	ExpandTargetThreshold *float64 `json:"ExpandTargetThreshold,omitempty" xml:"ExpandTargetThreshold,omitempty"`
	// The percentage of remaining capacity in the disk pool that triggers automatic expansion. When the remaining capacity percentage is less than or equal to this threshold, automatic expansion is triggered. Valid values: 0.1 to 0.5, which indicates 10% to 50%.
	//
	// example:
	//
	// 0.2
	ExpandTriggerFreeThreshold *float64 `json:"ExpandTriggerFreeThreshold,omitempty" xml:"ExpandTriggerFreeThreshold,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyDiskPoolAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDiskPoolAttributeRequest) GoString() string {
	return s.String()
}

func (s *ModifyDiskPoolAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDiskPoolAttributeRequest) GetDiskPoolId() *string {
	return s.DiskPoolId
}

func (s *ModifyDiskPoolAttributeRequest) GetDiskPoolName() *string {
	return s.DiskPoolName
}

func (s *ModifyDiskPoolAttributeRequest) GetEnableAutoExpand() *bool {
	return s.EnableAutoExpand
}

func (s *ModifyDiskPoolAttributeRequest) GetExpandTargetThreshold() *float64 {
	return s.ExpandTargetThreshold
}

func (s *ModifyDiskPoolAttributeRequest) GetExpandTriggerFreeThreshold() *float64 {
	return s.ExpandTriggerFreeThreshold
}

func (s *ModifyDiskPoolAttributeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDiskPoolAttributeRequest) SetClientToken(v string) *ModifyDiskPoolAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDiskPoolAttributeRequest) SetDiskPoolId(v string) *ModifyDiskPoolAttributeRequest {
	s.DiskPoolId = &v
	return s
}

func (s *ModifyDiskPoolAttributeRequest) SetDiskPoolName(v string) *ModifyDiskPoolAttributeRequest {
	s.DiskPoolName = &v
	return s
}

func (s *ModifyDiskPoolAttributeRequest) SetEnableAutoExpand(v bool) *ModifyDiskPoolAttributeRequest {
	s.EnableAutoExpand = &v
	return s
}

func (s *ModifyDiskPoolAttributeRequest) SetExpandTargetThreshold(v float64) *ModifyDiskPoolAttributeRequest {
	s.ExpandTargetThreshold = &v
	return s
}

func (s *ModifyDiskPoolAttributeRequest) SetExpandTriggerFreeThreshold(v float64) *ModifyDiskPoolAttributeRequest {
	s.ExpandTriggerFreeThreshold = &v
	return s
}

func (s *ModifyDiskPoolAttributeRequest) SetRegionId(v string) *ModifyDiskPoolAttributeRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDiskPoolAttributeRequest) Validate() error {
	return dara.Validate(s)
}
