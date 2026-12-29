// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDiskPoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDiskPool(v *GetDiskPoolResponseBodyDiskPool) *GetDiskPoolResponseBody
	GetDiskPool() *GetDiskPoolResponseBodyDiskPool
	SetRequestId(v string) *GetDiskPoolResponseBody
	GetRequestId() *string
}

type GetDiskPoolResponseBody struct {
	// The disk pool instances.
	//
	// example:
	//
	// {}
	DiskPool *GetDiskPoolResponseBodyDiskPool `json:"DiskPool,omitempty" xml:"DiskPool,omitempty" type:"Struct"`
	// The request ID. This ID is returned regardless of whether the API call is successful.
	//
	// example:
	//
	// C123F94F-4E38-19AE-942A-A8D6F44F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetDiskPoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDiskPoolResponseBody) GoString() string {
	return s.String()
}

func (s *GetDiskPoolResponseBody) GetDiskPool() *GetDiskPoolResponseBodyDiskPool {
	return s.DiskPool
}

func (s *GetDiskPoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDiskPoolResponseBody) SetDiskPool(v *GetDiskPoolResponseBodyDiskPool) *GetDiskPoolResponseBody {
	s.DiskPool = v
	return s
}

func (s *GetDiskPoolResponseBody) SetRequestId(v string) *GetDiskPoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDiskPoolResponseBody) Validate() error {
	if s.DiskPool != nil {
		if err := s.DiskPool.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDiskPoolResponseBodyDiskPool struct {
	// The user ID.
	//
	// example:
	//
	// 1587697898****
	AliUid *string `json:"AliUid,omitempty" xml:"AliUid,omitempty"`
	// The automatic expansion policy.
	//
	// example:
	//
	// {"enableAutoExpand":true,"enableAutoShrink":false,"expandTargetThreshold":0.1,"expandTriggerFreeThreshold":0.2}
	AutoResizePolicy *string `json:"AutoResizePolicy,omitempty" xml:"AutoResizePolicy,omitempty"`
	// The performance density, which is the throughput delivered per GiB.
	//
	// example:
	//
	// 0.1
	BpsPerGb *float64 `json:"BpsPerGb,omitempty" xml:"BpsPerGb,omitempty"`
	// The capacity of the disk pool in GiB.
	//
	// example:
	//
	// 10240
	CapacityGb *int64 `json:"CapacityGb,omitempty" xml:"CapacityGb,omitempty"`
	// The creation timestamp.
	//
	// example:
	//
	// 1797584227
	CreateAt *int64 `json:"CreateAt,omitempty" xml:"CreateAt,omitempty"`
	// The release timestamp.
	//
	// example:
	//
	// 1797584227
	DeleteAt *int64 `json:"DeleteAt,omitempty" xml:"DeleteAt,omitempty"`
	// The number of created cloud disks.
	//
	// example:
	//
	// 1
	DeviceCreatedCount *int64 `json:"DeviceCreatedCount,omitempty" xml:"DeviceCreatedCount,omitempty"`
	// The total capacity of the created cloud disks.
	//
	// example:
	//
	// 1024
	DeviceCreatedSizeGb *int64 `json:"DeviceCreatedSizeGb,omitempty" xml:"DeviceCreatedSizeGb,omitempty"`
	// The cloud disk category. Valid values:
	//
	// - cloud_agentic_disk: Agentic Disk.
	//
	// example:
	//
	// cloud_agentic_disk
	DiskCategory *string `json:"DiskCategory,omitempty" xml:"DiskCategory,omitempty"`
	// The ID of the disk pool instance.
	//
	// example:
	//
	// dp-xxxxx
	DiskPoolId *string `json:"DiskPoolId,omitempty" xml:"DiskPoolId,omitempty"`
	// The name of the disk pool.
	//
	// example:
	//
	// test
	DiskPoolName *string `json:"DiskPoolName,omitempty" xml:"DiskPoolName,omitempty"`
	// Specifies whether automatic capacity expansion is enabled. Default value: false.
	//
	// example:
	//
	// true
	EnableAutoExpand *bool `json:"EnableAutoExpand,omitempty" xml:"EnableAutoExpand,omitempty"`
	// Specifies whether automatic scale-in is enabled for the cluster. Default value: false. This parameter cannot be modified.
	//
	// example:
	//
	// false
	EnableAutoShrink *bool `json:"EnableAutoShrink,omitempty" xml:"EnableAutoShrink,omitempty"`
	// The automatic expansion capacity is calculated by multiplying the total capacity of the disk pool by the expansion step. Valid values for the expansion step range from 0.1 to 1, which corresponds to 10% to 100%. Default value: 0.1. This field is currently returned in the AutoResizePolicy field and is not returned separately.
	//
	// example:
	//
	// 20
	ExpandTargetThreshold *float64 `json:"ExpandTargetThreshold,omitempty" xml:"ExpandTargetThreshold,omitempty"`
	// The percentage of remaining capacity in the disk pool that triggers expansion. Automatic expansion is triggered when the percentage of remaining capacity in the disk pool is less than or equal to this threshold. Valid values range from 0.1 to 0.5, which corresponds to 10% to 50%. Default value: 0.4. This field is currently returned in the AutoResizePolicy field and is not returned separately.
	//
	// example:
	//
	// 10
	ExpandTriggerFreeThreshold *float64 `json:"ExpandTriggerFreeThreshold,omitempty" xml:"ExpandTriggerFreeThreshold,omitempty"`
	// The timestamp of the last expansion.
	//
	// example:
	//
	// 1797584227
	LastResizeAt *int64 `json:"LastResizeAt,omitempty" xml:"LastResizeAt,omitempty"`
	// The modification timestamp.
	//
	// example:
	//
	// 1797584227
	ModifyAt *int64 `json:"ModifyAt,omitempty" xml:"ModifyAt,omitempty"`
	// The billing method. Only pay-as-you-go is currently supported. Default value: POSTPAY. This field is currently not returned.
	//
	// example:
	//
	// POSTPAY
	PaymentType *string `json:"PaymentType,omitempty" xml:"PaymentType,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the enterprise resource group to which the disk pool belongs.
	//
	// example:
	//
	// rg-aek3lwgiiepiijq
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The status of the disk pool.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of tags, which contains up to 20 sub-items.
	//
	// example:
	//
	// []
	Tag []*GetDiskPoolResponseBodyDiskPoolTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The disk pool type. Valid values:
	//
	// - Standard: Basic.
	//
	// Default value: Standard.
	//
	// example:
	//
	// Standard
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The timestamp of the type change.
	//
	// example:
	//
	// 1797584227
	TypeChangedAt *int64 `json:"TypeChangedAt,omitempty" xml:"TypeChangedAt,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-k
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s GetDiskPoolResponseBodyDiskPool) String() string {
	return dara.Prettify(s)
}

func (s GetDiskPoolResponseBodyDiskPool) GoString() string {
	return s.String()
}

func (s *GetDiskPoolResponseBodyDiskPool) GetAliUid() *string {
	return s.AliUid
}

func (s *GetDiskPoolResponseBodyDiskPool) GetAutoResizePolicy() *string {
	return s.AutoResizePolicy
}

func (s *GetDiskPoolResponseBodyDiskPool) GetBpsPerGb() *float64 {
	return s.BpsPerGb
}

func (s *GetDiskPoolResponseBodyDiskPool) GetCapacityGb() *int64 {
	return s.CapacityGb
}

func (s *GetDiskPoolResponseBodyDiskPool) GetCreateAt() *int64 {
	return s.CreateAt
}

func (s *GetDiskPoolResponseBodyDiskPool) GetDeleteAt() *int64 {
	return s.DeleteAt
}

func (s *GetDiskPoolResponseBodyDiskPool) GetDeviceCreatedCount() *int64 {
	return s.DeviceCreatedCount
}

func (s *GetDiskPoolResponseBodyDiskPool) GetDeviceCreatedSizeGb() *int64 {
	return s.DeviceCreatedSizeGb
}

func (s *GetDiskPoolResponseBodyDiskPool) GetDiskCategory() *string {
	return s.DiskCategory
}

func (s *GetDiskPoolResponseBodyDiskPool) GetDiskPoolId() *string {
	return s.DiskPoolId
}

func (s *GetDiskPoolResponseBodyDiskPool) GetDiskPoolName() *string {
	return s.DiskPoolName
}

func (s *GetDiskPoolResponseBodyDiskPool) GetEnableAutoExpand() *bool {
	return s.EnableAutoExpand
}

func (s *GetDiskPoolResponseBodyDiskPool) GetEnableAutoShrink() *bool {
	return s.EnableAutoShrink
}

func (s *GetDiskPoolResponseBodyDiskPool) GetExpandTargetThreshold() *float64 {
	return s.ExpandTargetThreshold
}

func (s *GetDiskPoolResponseBodyDiskPool) GetExpandTriggerFreeThreshold() *float64 {
	return s.ExpandTriggerFreeThreshold
}

func (s *GetDiskPoolResponseBodyDiskPool) GetLastResizeAt() *int64 {
	return s.LastResizeAt
}

func (s *GetDiskPoolResponseBodyDiskPool) GetModifyAt() *int64 {
	return s.ModifyAt
}

func (s *GetDiskPoolResponseBodyDiskPool) GetPaymentType() *string {
	return s.PaymentType
}

func (s *GetDiskPoolResponseBodyDiskPool) GetRegionId() *string {
	return s.RegionId
}

func (s *GetDiskPoolResponseBodyDiskPool) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetDiskPoolResponseBodyDiskPool) GetStatus() *string {
	return s.Status
}

func (s *GetDiskPoolResponseBodyDiskPool) GetTag() []*GetDiskPoolResponseBodyDiskPoolTag {
	return s.Tag
}

func (s *GetDiskPoolResponseBodyDiskPool) GetType() *string {
	return s.Type
}

func (s *GetDiskPoolResponseBodyDiskPool) GetTypeChangedAt() *int64 {
	return s.TypeChangedAt
}

func (s *GetDiskPoolResponseBodyDiskPool) GetZoneId() *string {
	return s.ZoneId
}

func (s *GetDiskPoolResponseBodyDiskPool) SetAliUid(v string) *GetDiskPoolResponseBodyDiskPool {
	s.AliUid = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetAutoResizePolicy(v string) *GetDiskPoolResponseBodyDiskPool {
	s.AutoResizePolicy = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetBpsPerGb(v float64) *GetDiskPoolResponseBodyDiskPool {
	s.BpsPerGb = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetCapacityGb(v int64) *GetDiskPoolResponseBodyDiskPool {
	s.CapacityGb = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetCreateAt(v int64) *GetDiskPoolResponseBodyDiskPool {
	s.CreateAt = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetDeleteAt(v int64) *GetDiskPoolResponseBodyDiskPool {
	s.DeleteAt = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetDeviceCreatedCount(v int64) *GetDiskPoolResponseBodyDiskPool {
	s.DeviceCreatedCount = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetDeviceCreatedSizeGb(v int64) *GetDiskPoolResponseBodyDiskPool {
	s.DeviceCreatedSizeGb = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetDiskCategory(v string) *GetDiskPoolResponseBodyDiskPool {
	s.DiskCategory = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetDiskPoolId(v string) *GetDiskPoolResponseBodyDiskPool {
	s.DiskPoolId = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetDiskPoolName(v string) *GetDiskPoolResponseBodyDiskPool {
	s.DiskPoolName = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetEnableAutoExpand(v bool) *GetDiskPoolResponseBodyDiskPool {
	s.EnableAutoExpand = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetEnableAutoShrink(v bool) *GetDiskPoolResponseBodyDiskPool {
	s.EnableAutoShrink = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetExpandTargetThreshold(v float64) *GetDiskPoolResponseBodyDiskPool {
	s.ExpandTargetThreshold = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetExpandTriggerFreeThreshold(v float64) *GetDiskPoolResponseBodyDiskPool {
	s.ExpandTriggerFreeThreshold = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetLastResizeAt(v int64) *GetDiskPoolResponseBodyDiskPool {
	s.LastResizeAt = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetModifyAt(v int64) *GetDiskPoolResponseBodyDiskPool {
	s.ModifyAt = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetPaymentType(v string) *GetDiskPoolResponseBodyDiskPool {
	s.PaymentType = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetRegionId(v string) *GetDiskPoolResponseBodyDiskPool {
	s.RegionId = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetResourceGroupId(v string) *GetDiskPoolResponseBodyDiskPool {
	s.ResourceGroupId = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetStatus(v string) *GetDiskPoolResponseBodyDiskPool {
	s.Status = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetTag(v []*GetDiskPoolResponseBodyDiskPoolTag) *GetDiskPoolResponseBodyDiskPool {
	s.Tag = v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetType(v string) *GetDiskPoolResponseBodyDiskPool {
	s.Type = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetTypeChangedAt(v int64) *GetDiskPoolResponseBodyDiskPool {
	s.TypeChangedAt = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) SetZoneId(v string) *GetDiskPoolResponseBodyDiskPool {
	s.ZoneId = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPool) Validate() error {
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

type GetDiskPoolResponseBodyDiskPoolTag struct {
	// The tag key of the dedicated cluster.
	//
	// example:
	//
	// ack.aliyun.com
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the dedicated cluster.
	//
	// example:
	//
	// jslcht
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetDiskPoolResponseBodyDiskPoolTag) String() string {
	return dara.Prettify(s)
}

func (s GetDiskPoolResponseBodyDiskPoolTag) GoString() string {
	return s.String()
}

func (s *GetDiskPoolResponseBodyDiskPoolTag) GetKey() *string {
	return s.Key
}

func (s *GetDiskPoolResponseBodyDiskPoolTag) GetValue() *string {
	return s.Value
}

func (s *GetDiskPoolResponseBodyDiskPoolTag) SetKey(v string) *GetDiskPoolResponseBodyDiskPoolTag {
	s.Key = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPoolTag) SetValue(v string) *GetDiskPoolResponseBodyDiskPoolTag {
	s.Value = &v
	return s
}

func (s *GetDiskPoolResponseBodyDiskPoolTag) Validate() error {
	return dara.Validate(s)
}
