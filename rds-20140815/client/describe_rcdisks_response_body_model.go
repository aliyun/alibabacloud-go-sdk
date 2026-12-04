// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRCDisksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDisks(v []*DescribeRCDisksResponseBodyDisks) *DescribeRCDisksResponseBody
	GetDisks() []*DescribeRCDisksResponseBodyDisks
	SetPageNumber(v int64) *DescribeRCDisksResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeRCDisksResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *DescribeRCDisksResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeRCDisksResponseBody
	GetTotalCount() *int64
}

type DescribeRCDisksResponseBody struct {
	// The list of disk information.
	Disks []*DescribeRCDisksResponseBodyDisks `json:"Disks,omitempty" xml:"Disks,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 30
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 8B993DA9-5272-5414-94E3-4CA8BA0146C2
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeRCDisksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCDisksResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRCDisksResponseBody) GetDisks() []*DescribeRCDisksResponseBodyDisks {
	return s.Disks
}

func (s *DescribeRCDisksResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeRCDisksResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeRCDisksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRCDisksResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeRCDisksResponseBody) SetDisks(v []*DescribeRCDisksResponseBodyDisks) *DescribeRCDisksResponseBody {
	s.Disks = v
	return s
}

func (s *DescribeRCDisksResponseBody) SetPageNumber(v int64) *DescribeRCDisksResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeRCDisksResponseBody) SetPageSize(v int64) *DescribeRCDisksResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeRCDisksResponseBody) SetRequestId(v string) *DescribeRCDisksResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRCDisksResponseBody) SetTotalCount(v int64) *DescribeRCDisksResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeRCDisksResponseBody) Validate() error {
	if s.Disks != nil {
		for _, item := range s.Disks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeRCDisksResponseBodyDisks struct {
	// The time when the cloud disk was attached.
	//
	// example:
	//
	// 2017-12-05T2340:00Z
	AttachedTime *string `json:"AttachedTime,omitempty" xml:"AttachedTime,omitempty"`
	// Specifies whether bursting is enabled. Valid values:
	//
	// - true: Yes.
	//
	// - false: No.
	//
	// This parameter is supported only when DiskCategory is set to cloud_auto. For more information, see ESSD AutoPL disks.
	BurstingEnabled *bool `json:"BurstingEnabled,omitempty" xml:"BurstingEnabled,omitempty"`
	// The category of the cloud disk. Valid values:
	//
	// - **cloud_efficiency**: ultra disk
	//
	// - **cloud_ssd**: standard SSD
	//
	// - **cloud_essd**: ESSD
	//
	// - **cloud_auto**: premium performance disk
	//
	// example:
	//
	// cloud_auto
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The time when the cloud disk was created. The time is displayed in UTC and follows the ISO 8601 standard.
	//
	// example:
	//
	// 2024-10-22T02:41:37Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// Specifies whether to delete automatic snapshots when the cloud disk is released. Valid values:
	//
	// - true: Deletes the snapshots on the cloud disk.
	//
	// - false: Retains the snapshots on the cloud disk.
	//
	// example:
	//
	// true
	DeleteAutoSnapshot *bool `json:"DeleteAutoSnapshot,omitempty" xml:"DeleteAutoSnapshot,omitempty"`
	// Specifies whether to release the cloud disk when the instance is released. Valid values:
	//
	// - true: Releases the cloud disk when the instance is released.
	//
	// - false: Retains the cloud disk when the instance is released.
	//
	// example:
	//
	// true
	DeleteWithInstance *bool `json:"DeleteWithInstance,omitempty" xml:"DeleteWithInstance,omitempty"`
	// The description of the cloud disk.
	//
	// example:
	//
	// zd_test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The mount point of the cloud disk.
	//
	// example:
	//
	// /dev/xvda
	Device *string `json:"Device,omitempty" xml:"Device,omitempty"`
	// The billing method of the cloud disk.
	//
	// Only **PostPaid*	- is supported: pay-as-you-go.
	//
	// example:
	//
	// PostPaid
	DiskChargeType *string `json:"DiskChargeType,omitempty" xml:"DiskChargeType,omitempty"`
	// The cloud disk ID.
	//
	// example:
	//
	// rcd-wz9f3peueu5npsl****
	DiskId *string `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	// The cloud disk name.
	//
	// example:
	//
	// fvt-ecs-bcfb3627
	DiskName *string `json:"DiskName,omitempty" xml:"DiskName,omitempty"`
	// Specifies whether to filter only encrypted cloud disks. Valid values:
	//
	// - true: Yes.
	//
	// - false (default): No.
	//
	// example:
	//
	// true
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// A reserved parameter.
	//
	// example:
	//
	// none
	ExpiredTime *string `json:"ExpiredTime,omitempty" xml:"ExpiredTime,omitempty"`
	// The provisioned read and write IOPS of the ESSD AutoPL disk. Valid values: 0 to min{50,000, 1,000 × Capacity - Baseline performance}. Baseline performance = min{1,800 + 50 × Capacity, 50,000}.
	//
	// This parameter is supported only when Category is set to cloud_auto.
	//
	// example:
	//
	// 4000
	IOPS *int64 `json:"IOPS,omitempty" xml:"IOPS,omitempty"`
	// The ID of the image used to create the RDS Custom instance. This parameter has a value only if the cloud disk was created from an image. Otherwise, this parameter is empty. The value remains unchanged throughout the lifecycle of the cloud disk.
	//
	// example:
	//
	// m-2zeb24dw6wripjn2****
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// rc-e8w1cn7634kiam****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The performance level of the ESSD. Valid values:
	//
	// - PL0: up to 10,000 random read/write IOPS per disk
	//
	// - PL1: up to 50,000 random read/write IOPS per disk
	//
	// - PL2: up to 100,000 random read/write IOPS per disk
	//
	// - PL3: up to 1,000,000 random read/write IOPS per disk
	//
	// example:
	//
	// PL0
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// Specifies whether the cloud disk is detachable.
	Portable *bool `json:"Portable,omitempty" xml:"Portable,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the cloud disk belongs.
	//
	// example:
	//
	// rg-aekzescnje5khnq
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The serial number of the cloud disk.
	//
	// example:
	//
	// bp18um4r4f2fve2****
	SerialNumber *string `json:"SerialNumber,omitempty" xml:"SerialNumber,omitempty"`
	// The size of the cloud disk. Unit: GiB.
	//
	// example:
	//
	// 60
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The ID of the snapshot used to create the cloud disk. If no snapshot was specified when the cloud disk was created, this parameter is empty. The value remains unchanged throughout the lifecycle of the cloud disk.
	//
	// example:
	//
	// rcds-bp67acfmxazb4p****
	SourceSnapshotId *string `json:"SourceSnapshotId,omitempty" xml:"SourceSnapshotId,omitempty"`
	// The cloud disk status. Valid values:
	//
	// - In_use: In use.
	//
	// - Available: Unattached.
	//
	// - Attaching: Attaching.
	//
	// - Detaching: Detaching.
	//
	// - Creating: Creating.
	//
	// - ReIniting: Initializing.
	//
	// example:
	//
	// In_use
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the dedicated block storage cluster to which the cloud disk belongs. If the cloud disk is in a public cloud block storage cluster, this parameter is empty.
	//
	// example:
	//
	// dbsc-cn-zvp2rl601****
	StorageClusterId *string `json:"StorageClusterId,omitempty" xml:"StorageClusterId,omitempty"`
	// The storage set ID.
	//
	// example:
	//
	// ss-i-bp1j4i2jdf3owlhe****
	StorageSetId *string `json:"StorageSetId,omitempty" xml:"StorageSetId,omitempty"`
	// The list of tags.
	Tag []*DescribeRCDisksResponseBodyDisksTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The cloud disk type. Valid values:
	//
	// - system: System cloud disk.
	//
	// - data: Data cloud disk.
	//
	// example:
	//
	// data
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-j
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeRCDisksResponseBodyDisks) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCDisksResponseBodyDisks) GoString() string {
	return s.String()
}

func (s *DescribeRCDisksResponseBodyDisks) GetAttachedTime() *string {
	return s.AttachedTime
}

func (s *DescribeRCDisksResponseBodyDisks) GetBurstingEnabled() *bool {
	return s.BurstingEnabled
}

func (s *DescribeRCDisksResponseBodyDisks) GetCategory() *string {
	return s.Category
}

func (s *DescribeRCDisksResponseBodyDisks) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeRCDisksResponseBodyDisks) GetDeleteAutoSnapshot() *bool {
	return s.DeleteAutoSnapshot
}

func (s *DescribeRCDisksResponseBodyDisks) GetDeleteWithInstance() *bool {
	return s.DeleteWithInstance
}

func (s *DescribeRCDisksResponseBodyDisks) GetDescription() *string {
	return s.Description
}

func (s *DescribeRCDisksResponseBodyDisks) GetDevice() *string {
	return s.Device
}

func (s *DescribeRCDisksResponseBodyDisks) GetDiskChargeType() *string {
	return s.DiskChargeType
}

func (s *DescribeRCDisksResponseBodyDisks) GetDiskId() *string {
	return s.DiskId
}

func (s *DescribeRCDisksResponseBodyDisks) GetDiskName() *string {
	return s.DiskName
}

func (s *DescribeRCDisksResponseBodyDisks) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *DescribeRCDisksResponseBodyDisks) GetExpiredTime() *string {
	return s.ExpiredTime
}

func (s *DescribeRCDisksResponseBodyDisks) GetIOPS() *int64 {
	return s.IOPS
}

func (s *DescribeRCDisksResponseBodyDisks) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeRCDisksResponseBodyDisks) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeRCDisksResponseBodyDisks) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *DescribeRCDisksResponseBodyDisks) GetPortable() *bool {
	return s.Portable
}

func (s *DescribeRCDisksResponseBodyDisks) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeRCDisksResponseBodyDisks) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeRCDisksResponseBodyDisks) GetSerialNumber() *string {
	return s.SerialNumber
}

func (s *DescribeRCDisksResponseBodyDisks) GetSize() *int64 {
	return s.Size
}

func (s *DescribeRCDisksResponseBodyDisks) GetSourceSnapshotId() *string {
	return s.SourceSnapshotId
}

func (s *DescribeRCDisksResponseBodyDisks) GetStatus() *string {
	return s.Status
}

func (s *DescribeRCDisksResponseBodyDisks) GetStorageClusterId() *string {
	return s.StorageClusterId
}

func (s *DescribeRCDisksResponseBodyDisks) GetStorageSetId() *string {
	return s.StorageSetId
}

func (s *DescribeRCDisksResponseBodyDisks) GetTag() []*DescribeRCDisksResponseBodyDisksTag {
	return s.Tag
}

func (s *DescribeRCDisksResponseBodyDisks) GetType() *string {
	return s.Type
}

func (s *DescribeRCDisksResponseBodyDisks) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeRCDisksResponseBodyDisks) SetAttachedTime(v string) *DescribeRCDisksResponseBodyDisks {
	s.AttachedTime = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetBurstingEnabled(v bool) *DescribeRCDisksResponseBodyDisks {
	s.BurstingEnabled = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetCategory(v string) *DescribeRCDisksResponseBodyDisks {
	s.Category = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetCreationTime(v string) *DescribeRCDisksResponseBodyDisks {
	s.CreationTime = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetDeleteAutoSnapshot(v bool) *DescribeRCDisksResponseBodyDisks {
	s.DeleteAutoSnapshot = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetDeleteWithInstance(v bool) *DescribeRCDisksResponseBodyDisks {
	s.DeleteWithInstance = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetDescription(v string) *DescribeRCDisksResponseBodyDisks {
	s.Description = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetDevice(v string) *DescribeRCDisksResponseBodyDisks {
	s.Device = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetDiskChargeType(v string) *DescribeRCDisksResponseBodyDisks {
	s.DiskChargeType = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetDiskId(v string) *DescribeRCDisksResponseBodyDisks {
	s.DiskId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetDiskName(v string) *DescribeRCDisksResponseBodyDisks {
	s.DiskName = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetEncrypted(v bool) *DescribeRCDisksResponseBodyDisks {
	s.Encrypted = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetExpiredTime(v string) *DescribeRCDisksResponseBodyDisks {
	s.ExpiredTime = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetIOPS(v int64) *DescribeRCDisksResponseBodyDisks {
	s.IOPS = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetImageId(v string) *DescribeRCDisksResponseBodyDisks {
	s.ImageId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetInstanceId(v string) *DescribeRCDisksResponseBodyDisks {
	s.InstanceId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetPerformanceLevel(v string) *DescribeRCDisksResponseBodyDisks {
	s.PerformanceLevel = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetPortable(v bool) *DescribeRCDisksResponseBodyDisks {
	s.Portable = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetRegionId(v string) *DescribeRCDisksResponseBodyDisks {
	s.RegionId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetResourceGroupId(v string) *DescribeRCDisksResponseBodyDisks {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetSerialNumber(v string) *DescribeRCDisksResponseBodyDisks {
	s.SerialNumber = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetSize(v int64) *DescribeRCDisksResponseBodyDisks {
	s.Size = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetSourceSnapshotId(v string) *DescribeRCDisksResponseBodyDisks {
	s.SourceSnapshotId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetStatus(v string) *DescribeRCDisksResponseBodyDisks {
	s.Status = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetStorageClusterId(v string) *DescribeRCDisksResponseBodyDisks {
	s.StorageClusterId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetStorageSetId(v string) *DescribeRCDisksResponseBodyDisks {
	s.StorageSetId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetTag(v []*DescribeRCDisksResponseBodyDisksTag) *DescribeRCDisksResponseBodyDisks {
	s.Tag = v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetType(v string) *DescribeRCDisksResponseBodyDisks {
	s.Type = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) SetZoneId(v string) *DescribeRCDisksResponseBodyDisks {
	s.ZoneId = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisks) Validate() error {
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

type DescribeRCDisksResponseBodyDisksTag struct {
	// The tag key.
	//
	// example:
	//
	// testkey1
	TagKey *string `json:"TagKey,omitempty" xml:"TagKey,omitempty"`
	// The tag value.
	//
	// example:
	//
	// testvalue1
	TagValue *string `json:"TagValue,omitempty" xml:"TagValue,omitempty"`
}

func (s DescribeRCDisksResponseBodyDisksTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCDisksResponseBodyDisksTag) GoString() string {
	return s.String()
}

func (s *DescribeRCDisksResponseBodyDisksTag) GetTagKey() *string {
	return s.TagKey
}

func (s *DescribeRCDisksResponseBodyDisksTag) GetTagValue() *string {
	return s.TagValue
}

func (s *DescribeRCDisksResponseBodyDisksTag) SetTagKey(v string) *DescribeRCDisksResponseBodyDisksTag {
	s.TagKey = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisksTag) SetTagValue(v string) *DescribeRCDisksResponseBodyDisksTag {
	s.TagValue = &v
	return s
}

func (s *DescribeRCDisksResponseBodyDisksTag) Validate() error {
	return dara.Validate(s)
}
