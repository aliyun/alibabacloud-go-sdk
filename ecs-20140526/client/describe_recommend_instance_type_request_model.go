// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecommendInstanceTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCores(v int32) *DescribeRecommendInstanceTypeRequest
	GetCores() *int32
	SetInstanceChargeType(v string) *DescribeRecommendInstanceTypeRequest
	GetInstanceChargeType() *string
	SetInstanceFamilyLevel(v string) *DescribeRecommendInstanceTypeRequest
	GetInstanceFamilyLevel() *string
	SetInstanceType(v string) *DescribeRecommendInstanceTypeRequest
	GetInstanceType() *string
	SetInstanceTypeFamily(v []*string) *DescribeRecommendInstanceTypeRequest
	GetInstanceTypeFamily() []*string
	SetIoOptimized(v string) *DescribeRecommendInstanceTypeRequest
	GetIoOptimized() *string
	SetMaxPrice(v float32) *DescribeRecommendInstanceTypeRequest
	GetMaxPrice() *float32
	SetMemory(v float32) *DescribeRecommendInstanceTypeRequest
	GetMemory() *float32
	SetNetworkType(v string) *DescribeRecommendInstanceTypeRequest
	GetNetworkType() *string
	SetOwnerAccount(v string) *DescribeRecommendInstanceTypeRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DescribeRecommendInstanceTypeRequest
	GetOwnerId() *int64
	SetPriorityStrategy(v string) *DescribeRecommendInstanceTypeRequest
	GetPriorityStrategy() *string
	SetRegionId(v string) *DescribeRecommendInstanceTypeRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *DescribeRecommendInstanceTypeRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DescribeRecommendInstanceTypeRequest
	GetResourceOwnerId() *int64
	SetScene(v string) *DescribeRecommendInstanceTypeRequest
	GetScene() *string
	SetSpotStrategy(v string) *DescribeRecommendInstanceTypeRequest
	GetSpotStrategy() *string
	SetSystemDiskCategory(v string) *DescribeRecommendInstanceTypeRequest
	GetSystemDiskCategory() *string
	SetZoneId(v string) *DescribeRecommendInstanceTypeRequest
	GetZoneId() *string
	SetZoneMatchMode(v string) *DescribeRecommendInstanceTypeRequest
	GetZoneMatchMode() *string
}

type DescribeRecommendInstanceTypeRequest struct {
	// The number of vCPUs for the ECS instance.
	//
	// > If you specify both the Cores and Memory parameters, the system matches all instance types that meet the specified vCPU count and memory size.
	//
	// example:
	//
	// 2
	Cores *int32 `json:"Cores,omitempty" xml:"Cores,omitempty"`
	// The billing method of the ECS instance. For details, see [Billing overview](https://help.aliyun.com/document_detail/25398.html). Valid values:
	//
	// - PrePaid: Subscription.
	//
	// - PostPaid: Pay-as-you-go.
	//
	// Default value: PostPaid.
	//
	// example:
	//
	// PostPaid
	InstanceChargeType *string `json:"InstanceChargeType,omitempty" xml:"InstanceChargeType,omitempty"`
	// The level of the instance family. Valid values:
	//
	// - EntryLevel: Entry-level.
	//
	// - EnterpriseLevel: Enterprise-level.
	//
	// - CreditEntryLevel: Credit entry-level. For details, see [Burstable instances](https://help.aliyun.com/document_detail/59977.html).
	//
	// example:
	//
	// EnterpriseLevel
	InstanceFamilyLevel *string `json:"InstanceFamilyLevel,omitempty" xml:"InstanceFamilyLevel,omitempty"`
	// The specified instance type. For details, see [Instance families](https://help.aliyun.com/document_detail/25378.html). You can also invoke the [DescribeInstanceTypes](https://help.aliyun.com/document_detail/25620.html) operation to obtain the latest instance type list.
	//
	// > If you specify InstanceType, you cannot specify Cores or Memory.
	//
	// example:
	//
	// ecs.hfg6.large
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// Settings for the alternative instance family set. Alternative instance types are selected from the instance families specified by this parameter. You can specify up to 10 instance families.
	//
	// example:
	//
	// ["ecs.hfg6"]
	InstanceTypeFamily []*string `json:"InstanceTypeFamily,omitempty" xml:"InstanceTypeFamily,omitempty" type:"Repeated"`
	// Specifies whether the instance is I/O optimized. If the instance type only supports non-I/O optimized instances, you cannot set the IoOptimized parameter. Valid values:
	//
	// - optimized: I/O optimized.
	//
	// - none: Non-I/O optimized.
	//
	// Default value: optimized.
	//
	// If you specify a retired instance type, the default value is none.
	//
	// example:
	//
	// optimized
	IoOptimized *string `json:"IoOptimized,omitempty" xml:"IoOptimized,omitempty"`
	// The maximum acceptable hourly price for a pay-as-you-go or spot instance.
	//
	// > When you set the maximum unit price for a spot instance, SpotStrategy must be set to SpotWithPriceLimit.
	//
	// example:
	//
	// 10.0
	MaxPrice *float32 `json:"MaxPrice,omitempty" xml:"MaxPrice,omitempty"`
	// The memory size of the ECS instance. Unit: GiB.
	//
	// > If you specify both the Cores and Memory parameters, the system matches all instance types that meet the specified vCPU count and memory size.
	//
	// example:
	//
	// 8.0
	Memory *float32 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The network type of the ECS instance. Valid values:
	//
	// - vpc: Virtual Private Cloud (VPC).
	//
	// - classic: Classic network. The classic network feature has been discontinued. For more information, see [Discontinuation announcement](https://help.aliyun.com/document_detail/2833134.html).
	//
	// Default value: vpc.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc
	NetworkType  *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The priority recommendation strategy. Valid values:
	//
	// - InventoryFirst: Inventory first.
	//
	// - PriceFirst: Price first. Instance types are sorted by hourly vCPU unit price in ascending order.
	//
	// - NewProductFirst: Newest product first.
	//
	// Default value: InventoryFirst.
	//
	// example:
	//
	// PriceFirst
	PriorityStrategy *string `json:"PriorityStrategy,omitempty" xml:"PriorityStrategy,omitempty"`
	// The region ID. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) operation to view the latest Alibaba Cloud region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The scenario in which to recommend instance types. Valid values:
	//
	// - UPGRADE: Upgrade or downgrade the instance type.
	//
	// - CREATE: Create an instance.
	//
	// Default value: CREATE.
	//
	// example:
	//
	// CREATE
	Scene *string `json:"Scene,omitempty" xml:"Scene,omitempty"`
	// The bidding policy for the spot instance. Valid values:
	//
	// - NoSpot: Regular pay-as-you-go instance.
	//
	// - SpotWithPriceLimit: Spot instance with a maximum price limit.
	//
	// - SpotAsPriceGo: The system automatically places a bid, up to the maximum pay-as-you-go price.
	//
	// > When you use SpotStrategy, InstanceChargeType must be set to PostPaid.
	//
	// Default value: NoSpot.
	//
	// example:
	//
	// NoSpot
	SpotStrategy *string `json:"SpotStrategy,omitempty" xml:"SpotStrategy,omitempty"`
	// The category of the system disk. Valid values:
	//
	// - cloud_efficiency: Ultra disk.
	//
	// - cloud_ssd: Standard SSD.
	//
	// - cloud_essd: Enterprise SSD.
	//
	// - cloud: Basic disk.
	//
	// Default value for non-I/O optimized instances: cloud.
	//
	// Default value for I/O optimized instances: cloud_efficiency.
	//
	// example:
	//
	// cloud_ssd
	SystemDiskCategory *string `json:"SystemDiskCategory,omitempty" xml:"SystemDiskCategory,omitempty"`
	// The zone ID. You can call the [DescribeZones](https://help.aliyun.com/document_detail/25610.html) operation to view the latest Alibaba Cloud zone list.
	//
	// Set ZoneMatchMode to Include (the default value) to prioritize instance types in the specified zone and list instance types in other zones within the same region.
	//
	// example:
	//
	// cn-hangzhou-f
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
	// Specifies whether to recommend only instance types in the zone specified by ZoneId. Valid values:
	//
	// - Strict: Recommends only instance types in the zone specified by ZoneId.
	//
	// - Include: Recommends instance types in other zones within the same region.
	//
	// When ZoneId is specified, the default value is Strict, which indicates that only instance types in the specified zone are recommended.
	//
	// example:
	//
	// Strict
	ZoneMatchMode *string `json:"ZoneMatchMode,omitempty" xml:"ZoneMatchMode,omitempty"`
}

func (s DescribeRecommendInstanceTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecommendInstanceTypeRequest) GoString() string {
	return s.String()
}

func (s *DescribeRecommendInstanceTypeRequest) GetCores() *int32 {
	return s.Cores
}

func (s *DescribeRecommendInstanceTypeRequest) GetInstanceChargeType() *string {
	return s.InstanceChargeType
}

func (s *DescribeRecommendInstanceTypeRequest) GetInstanceFamilyLevel() *string {
	return s.InstanceFamilyLevel
}

func (s *DescribeRecommendInstanceTypeRequest) GetInstanceType() *string {
	return s.InstanceType
}

func (s *DescribeRecommendInstanceTypeRequest) GetInstanceTypeFamily() []*string {
	return s.InstanceTypeFamily
}

func (s *DescribeRecommendInstanceTypeRequest) GetIoOptimized() *string {
	return s.IoOptimized
}

func (s *DescribeRecommendInstanceTypeRequest) GetMaxPrice() *float32 {
	return s.MaxPrice
}

func (s *DescribeRecommendInstanceTypeRequest) GetMemory() *float32 {
	return s.Memory
}

func (s *DescribeRecommendInstanceTypeRequest) GetNetworkType() *string {
	return s.NetworkType
}

func (s *DescribeRecommendInstanceTypeRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DescribeRecommendInstanceTypeRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DescribeRecommendInstanceTypeRequest) GetPriorityStrategy() *string {
	return s.PriorityStrategy
}

func (s *DescribeRecommendInstanceTypeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeRecommendInstanceTypeRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DescribeRecommendInstanceTypeRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeRecommendInstanceTypeRequest) GetScene() *string {
	return s.Scene
}

func (s *DescribeRecommendInstanceTypeRequest) GetSpotStrategy() *string {
	return s.SpotStrategy
}

func (s *DescribeRecommendInstanceTypeRequest) GetSystemDiskCategory() *string {
	return s.SystemDiskCategory
}

func (s *DescribeRecommendInstanceTypeRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeRecommendInstanceTypeRequest) GetZoneMatchMode() *string {
	return s.ZoneMatchMode
}

func (s *DescribeRecommendInstanceTypeRequest) SetCores(v int32) *DescribeRecommendInstanceTypeRequest {
	s.Cores = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetInstanceChargeType(v string) *DescribeRecommendInstanceTypeRequest {
	s.InstanceChargeType = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetInstanceFamilyLevel(v string) *DescribeRecommendInstanceTypeRequest {
	s.InstanceFamilyLevel = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetInstanceType(v string) *DescribeRecommendInstanceTypeRequest {
	s.InstanceType = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetInstanceTypeFamily(v []*string) *DescribeRecommendInstanceTypeRequest {
	s.InstanceTypeFamily = v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetIoOptimized(v string) *DescribeRecommendInstanceTypeRequest {
	s.IoOptimized = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetMaxPrice(v float32) *DescribeRecommendInstanceTypeRequest {
	s.MaxPrice = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetMemory(v float32) *DescribeRecommendInstanceTypeRequest {
	s.Memory = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetNetworkType(v string) *DescribeRecommendInstanceTypeRequest {
	s.NetworkType = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetOwnerAccount(v string) *DescribeRecommendInstanceTypeRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetOwnerId(v int64) *DescribeRecommendInstanceTypeRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetPriorityStrategy(v string) *DescribeRecommendInstanceTypeRequest {
	s.PriorityStrategy = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetRegionId(v string) *DescribeRecommendInstanceTypeRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetResourceOwnerAccount(v string) *DescribeRecommendInstanceTypeRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetResourceOwnerId(v int64) *DescribeRecommendInstanceTypeRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetScene(v string) *DescribeRecommendInstanceTypeRequest {
	s.Scene = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetSpotStrategy(v string) *DescribeRecommendInstanceTypeRequest {
	s.SpotStrategy = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetSystemDiskCategory(v string) *DescribeRecommendInstanceTypeRequest {
	s.SystemDiskCategory = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetZoneId(v string) *DescribeRecommendInstanceTypeRequest {
	s.ZoneId = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) SetZoneMatchMode(v string) *DescribeRecommendInstanceTypeRequest {
	s.ZoneMatchMode = &v
	return s
}

func (s *DescribeRecommendInstanceTypeRequest) Validate() error {
	return dara.Validate(s)
}
