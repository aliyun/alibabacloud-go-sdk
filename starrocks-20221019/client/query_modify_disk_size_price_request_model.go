// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryModifyDiskSizePriceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDiskRole(v string) *QueryModifyDiskSizePriceRequest
	GetDiskRole() *string
	SetInstanceId(v string) *QueryModifyDiskSizePriceRequest
	GetInstanceId() *string
	SetNodeGroupId(v string) *QueryModifyDiskSizePriceRequest
	GetNodeGroupId() *string
	SetPromotionOptionNo(v string) *QueryModifyDiskSizePriceRequest
	GetPromotionOptionNo() *string
	SetTarget(v int32) *QueryModifyDiskSizePriceRequest
	GetTarget() *int32
	SetWalTarget(v int32) *QueryModifyDiskSizePriceRequest
	GetWalTarget() *int32
}

type QueryModifyDiskSizePriceRequest struct {
	// The disk role for which you want to query the price in a dual-disk KV compute group. DATA indicates the data disk, and WAL indicates the write-ahead log (WAL) disk. Omit this parameter for a single-disk compute group.
	//
	// example:
	//
	// DATA
	DiskRole *string `json:"DiskRole,omitempty" xml:"DiskRole,omitempty"`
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
	// youhuiquan_12378dfj6
	PromotionOptionNo *string `json:"PromotionOptionNo,omitempty" xml:"PromotionOptionNo,omitempty"`
	// The target disk size. Unit: GB.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1000
	Target *int32 `json:"Target,omitempty" xml:"Target,omitempty"`
	// The target capacity of a single WAL disk when you query the price for expanding both the data disk and the WAL disk of a dual-disk KV compute group at the same time. Unit: GiB. In this case, set DiskRole to DATA and specify Target as the target capacity of the data disk. Both target capacities must be greater than the current capacities.
	//
	// example:
	//
	// 100
	WalTarget *int32 `json:"WalTarget,omitempty" xml:"WalTarget,omitempty"`
}

func (s QueryModifyDiskSizePriceRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryModifyDiskSizePriceRequest) GoString() string {
	return s.String()
}

func (s *QueryModifyDiskSizePriceRequest) GetDiskRole() *string {
	return s.DiskRole
}

func (s *QueryModifyDiskSizePriceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *QueryModifyDiskSizePriceRequest) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *QueryModifyDiskSizePriceRequest) GetPromotionOptionNo() *string {
	return s.PromotionOptionNo
}

func (s *QueryModifyDiskSizePriceRequest) GetTarget() *int32 {
	return s.Target
}

func (s *QueryModifyDiskSizePriceRequest) GetWalTarget() *int32 {
	return s.WalTarget
}

func (s *QueryModifyDiskSizePriceRequest) SetDiskRole(v string) *QueryModifyDiskSizePriceRequest {
	s.DiskRole = &v
	return s
}

func (s *QueryModifyDiskSizePriceRequest) SetInstanceId(v string) *QueryModifyDiskSizePriceRequest {
	s.InstanceId = &v
	return s
}

func (s *QueryModifyDiskSizePriceRequest) SetNodeGroupId(v string) *QueryModifyDiskSizePriceRequest {
	s.NodeGroupId = &v
	return s
}

func (s *QueryModifyDiskSizePriceRequest) SetPromotionOptionNo(v string) *QueryModifyDiskSizePriceRequest {
	s.PromotionOptionNo = &v
	return s
}

func (s *QueryModifyDiskSizePriceRequest) SetTarget(v int32) *QueryModifyDiskSizePriceRequest {
	s.Target = &v
	return s
}

func (s *QueryModifyDiskSizePriceRequest) SetWalTarget(v int32) *QueryModifyDiskSizePriceRequest {
	s.WalTarget = &v
	return s
}

func (s *QueryModifyDiskSizePriceRequest) Validate() error {
	return dara.Validate(s)
}
