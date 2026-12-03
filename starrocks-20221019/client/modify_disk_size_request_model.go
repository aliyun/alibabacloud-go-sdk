// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDiskSizeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoPay(v bool) *ModifyDiskSizeRequest
	GetAutoPay() *bool
	SetDiskRole(v string) *ModifyDiskSizeRequest
	GetDiskRole() *string
	SetFastMode(v bool) *ModifyDiskSizeRequest
	GetFastMode() *bool
	SetInstanceId(v string) *ModifyDiskSizeRequest
	GetInstanceId() *string
	SetNodeGroupId(v string) *ModifyDiskSizeRequest
	GetNodeGroupId() *string
	SetPromotionOptionNo(v string) *ModifyDiskSizeRequest
	GetPromotionOptionNo() *string
	SetTarget(v int32) *ModifyDiskSizeRequest
	GetTarget() *int32
	SetWalTarget(v int32) *ModifyDiskSizeRequest
	GetWalTarget() *int32
}

type ModifyDiskSizeRequest struct {
	// Specifies whether to automatically pay for all products specified in the Products parameter.
	//
	// - true: Enables automatic payment.
	//
	// - false: Disables automatic payment.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// false
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// The disk role to be adjusted for a dual-disk KV compute group. DATA indicates the data disk, and WAL indicates the write-ahead log (WAL) disk. Omit this parameter for a single-disk compute group.
	//
	// example:
	//
	// DATA
	DiskRole *string `json:"DiskRole,omitempty" xml:"DiskRole,omitempty"`
	// Specifies whether to restart in fast restart mode. Default value: false.
	//
	// - true: Restarts the compute nodes in fast restart mode. The compute nodes are restarted in multiple batches. Nodes within a batch are restarted in parallel, and batches are executed sequentially.
	//
	// - false: Restarts the compute nodes in rolling restart mode.
	//
	// example:
	//
	// false
	FastMode *bool `json:"FastMode,omitempty" xml:"FastMode,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// c-b25e21e24388****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The compute group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ng-3d5ce6454354****
	NodeGroupId *string `json:"NodeGroupId,omitempty" xml:"NodeGroupId,omitempty"`
	// The coupon ID.
	//
	// example:
	//
	// 2345
	PromotionOptionNo *string `json:"PromotionOptionNo,omitempty" xml:"PromotionOptionNo,omitempty"`
	// The target disk size. Unit: GB.
	//
	// This parameter is required.
	//
	// example:
	//
	// 500
	Target *int32 `json:"Target,omitempty" xml:"Target,omitempty"`
	// The target capacity of a single WAL disk when you expand both the data disk and the WAL disk of a dual-disk KV compute group at the same time. Unit: GiB. In this case, set DiskRole to DATA and specify Target as the target capacity of the data disk. Both target capacities must be greater than the current capacities.
	//
	// example:
	//
	// 100
	WalTarget *int32 `json:"WalTarget,omitempty" xml:"WalTarget,omitempty"`
}

func (s ModifyDiskSizeRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDiskSizeRequest) GoString() string {
	return s.String()
}

func (s *ModifyDiskSizeRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *ModifyDiskSizeRequest) GetDiskRole() *string {
	return s.DiskRole
}

func (s *ModifyDiskSizeRequest) GetFastMode() *bool {
	return s.FastMode
}

func (s *ModifyDiskSizeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDiskSizeRequest) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *ModifyDiskSizeRequest) GetPromotionOptionNo() *string {
	return s.PromotionOptionNo
}

func (s *ModifyDiskSizeRequest) GetTarget() *int32 {
	return s.Target
}

func (s *ModifyDiskSizeRequest) GetWalTarget() *int32 {
	return s.WalTarget
}

func (s *ModifyDiskSizeRequest) SetAutoPay(v bool) *ModifyDiskSizeRequest {
	s.AutoPay = &v
	return s
}

func (s *ModifyDiskSizeRequest) SetDiskRole(v string) *ModifyDiskSizeRequest {
	s.DiskRole = &v
	return s
}

func (s *ModifyDiskSizeRequest) SetFastMode(v bool) *ModifyDiskSizeRequest {
	s.FastMode = &v
	return s
}

func (s *ModifyDiskSizeRequest) SetInstanceId(v string) *ModifyDiskSizeRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDiskSizeRequest) SetNodeGroupId(v string) *ModifyDiskSizeRequest {
	s.NodeGroupId = &v
	return s
}

func (s *ModifyDiskSizeRequest) SetPromotionOptionNo(v string) *ModifyDiskSizeRequest {
	s.PromotionOptionNo = &v
	return s
}

func (s *ModifyDiskSizeRequest) SetTarget(v int32) *ModifyDiskSizeRequest {
	s.Target = &v
	return s
}

func (s *ModifyDiskSizeRequest) SetWalTarget(v int32) *ModifyDiskSizeRequest {
	s.WalTarget = &v
	return s
}

func (s *ModifyDiskSizeRequest) Validate() error {
	return dara.Validate(s)
}
