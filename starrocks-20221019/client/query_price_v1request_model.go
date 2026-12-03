// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryPriceV1Request interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNodeGroup(v *QueryPriceV1RequestAgentNodeGroup) *QueryPriceV1Request
	GetAgentNodeGroup() *QueryPriceV1RequestAgentNodeGroup
	SetBackendNodeGroups(v []*QueryPriceV1RequestBackendNodeGroups) *QueryPriceV1Request
	GetBackendNodeGroups() []*QueryPriceV1RequestBackendNodeGroups
	SetDuration(v int32) *QueryPriceV1Request
	GetDuration() *int32
	SetFrontendNodeGroups(v []*QueryPriceV1RequestFrontendNodeGroups) *QueryPriceV1Request
	GetFrontendNodeGroups() []*QueryPriceV1RequestFrontendNodeGroups
	SetObserverNodeGroups(v []*QueryPriceV1RequestObserverNodeGroups) *QueryPriceV1Request
	GetObserverNodeGroups() []*QueryPriceV1RequestObserverNodeGroups
	SetPackageType(v string) *QueryPriceV1Request
	GetPackageType() *string
	SetPayType(v string) *QueryPriceV1Request
	GetPayType() *string
	SetPricingCycle(v string) *QueryPriceV1Request
	GetPricingCycle() *string
	SetPromotionOptionNo(v string) *QueryPriceV1Request
	GetPromotionOptionNo() *string
	SetRegionId(v string) *QueryPriceV1Request
	GetRegionId() *string
	SetRunMode(v string) *QueryPriceV1Request
	GetRunMode() *string
}

type QueryPriceV1Request struct {
	// The agent compute group.
	AgentNodeGroup *QueryPriceV1RequestAgentNodeGroup `json:"AgentNodeGroup,omitempty" xml:"AgentNodeGroup,omitempty" type:"Struct"`
	// The backend (BE) or compute node (CN) compute groups.
	BackendNodeGroups []*QueryPriceV1RequestBackendNodeGroups `json:"BackendNodeGroups,omitempty" xml:"BackendNodeGroups,omitempty" type:"Repeated"`
	// The subscription duration. This parameter is valid only when PayType is set to prePaid.
	//
	// example:
	//
	// 1
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The frontend (FE) node groups.
	FrontendNodeGroups []*QueryPriceV1RequestFrontendNodeGroups `json:"FrontendNodeGroups,omitempty" xml:"FrontendNodeGroups,omitempty" type:"Repeated"`
	// The Observer compute groups.
	ObserverNodeGroups []*QueryPriceV1RequestObserverNodeGroups `json:"ObserverNodeGroups,omitempty" xml:"ObserverNodeGroups,omitempty" type:"Repeated"`
	// The instance edition. Valid values:
	//
	// <ul>
	//
	// <li>trial: Trial Edition.</li>
	//
	// <li>official: Standard Edition.</li>
	//
	// </ul>
	//
	// example:
	//
	// official
	PackageType *string `json:"PackageType,omitempty" xml:"PackageType,omitempty"`
	// The billing method. Valid values:
	//
	// <ol>
	//
	// <li>prePaid: subscription.</li>
	//
	// <li>postPaid: pay-as-you-go.</li>
	//
	// </ol>
	//
	// example:
	//
	// prePaid
	PayType *string `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// The unit of the subscription duration. Valid values:
	//
	// <ul>
	//
	// <li>Month</li>
	//
	// <li>Year</li>
	//
	// </ul>
	//
	// This parameter is valid only when PayType is set to prePaid.
	//
	// example:
	//
	// Month
	PricingCycle *string `json:"PricingCycle,omitempty" xml:"PricingCycle,omitempty"`
	// The ID of the coupon.
	//
	// example:
	//
	// youhuiquan_12378dfj6
	PromotionOptionNo *string `json:"PromotionOptionNo,omitempty" xml:"PromotionOptionNo,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The running mode of the cluster. Valid values:
	//
	// <ul>
	//
	// <li>shared_nothing: shared-nothing architecture.</li>
	//
	// <li>shared_data: shared-data architecture.</li>
	//
	// </ul>
	//
	// example:
	//
	// shared_data
	RunMode *string `json:"RunMode,omitempty" xml:"RunMode,omitempty"`
}

func (s QueryPriceV1Request) String() string {
	return dara.Prettify(s)
}

func (s QueryPriceV1Request) GoString() string {
	return s.String()
}

func (s *QueryPriceV1Request) GetAgentNodeGroup() *QueryPriceV1RequestAgentNodeGroup {
	return s.AgentNodeGroup
}

func (s *QueryPriceV1Request) GetBackendNodeGroups() []*QueryPriceV1RequestBackendNodeGroups {
	return s.BackendNodeGroups
}

func (s *QueryPriceV1Request) GetDuration() *int32 {
	return s.Duration
}

func (s *QueryPriceV1Request) GetFrontendNodeGroups() []*QueryPriceV1RequestFrontendNodeGroups {
	return s.FrontendNodeGroups
}

func (s *QueryPriceV1Request) GetObserverNodeGroups() []*QueryPriceV1RequestObserverNodeGroups {
	return s.ObserverNodeGroups
}

func (s *QueryPriceV1Request) GetPackageType() *string {
	return s.PackageType
}

func (s *QueryPriceV1Request) GetPayType() *string {
	return s.PayType
}

func (s *QueryPriceV1Request) GetPricingCycle() *string {
	return s.PricingCycle
}

func (s *QueryPriceV1Request) GetPromotionOptionNo() *string {
	return s.PromotionOptionNo
}

func (s *QueryPriceV1Request) GetRegionId() *string {
	return s.RegionId
}

func (s *QueryPriceV1Request) GetRunMode() *string {
	return s.RunMode
}

func (s *QueryPriceV1Request) SetAgentNodeGroup(v *QueryPriceV1RequestAgentNodeGroup) *QueryPriceV1Request {
	s.AgentNodeGroup = v
	return s
}

func (s *QueryPriceV1Request) SetBackendNodeGroups(v []*QueryPriceV1RequestBackendNodeGroups) *QueryPriceV1Request {
	s.BackendNodeGroups = v
	return s
}

func (s *QueryPriceV1Request) SetDuration(v int32) *QueryPriceV1Request {
	s.Duration = &v
	return s
}

func (s *QueryPriceV1Request) SetFrontendNodeGroups(v []*QueryPriceV1RequestFrontendNodeGroups) *QueryPriceV1Request {
	s.FrontendNodeGroups = v
	return s
}

func (s *QueryPriceV1Request) SetObserverNodeGroups(v []*QueryPriceV1RequestObserverNodeGroups) *QueryPriceV1Request {
	s.ObserverNodeGroups = v
	return s
}

func (s *QueryPriceV1Request) SetPackageType(v string) *QueryPriceV1Request {
	s.PackageType = &v
	return s
}

func (s *QueryPriceV1Request) SetPayType(v string) *QueryPriceV1Request {
	s.PayType = &v
	return s
}

func (s *QueryPriceV1Request) SetPricingCycle(v string) *QueryPriceV1Request {
	s.PricingCycle = &v
	return s
}

func (s *QueryPriceV1Request) SetPromotionOptionNo(v string) *QueryPriceV1Request {
	s.PromotionOptionNo = &v
	return s
}

func (s *QueryPriceV1Request) SetRegionId(v string) *QueryPriceV1Request {
	s.RegionId = &v
	return s
}

func (s *QueryPriceV1Request) SetRunMode(v string) *QueryPriceV1Request {
	s.RunMode = &v
	return s
}

func (s *QueryPriceV1Request) Validate() error {
	if s.AgentNodeGroup != nil {
		if err := s.AgentNodeGroup.Validate(); err != nil {
			return err
		}
	}
	if s.BackendNodeGroups != nil {
		for _, item := range s.BackendNodeGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.FrontendNodeGroups != nil {
		for _, item := range s.FrontendNodeGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ObserverNodeGroups != nil {
		for _, item := range s.ObserverNodeGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryPriceV1RequestAgentNodeGroup struct {
	// The number of compute units (CUs). A CU is the basic metering unit of the service. 1 CU = 1 vCPU + 4 GiB of memory.
	//
	// example:
	//
	// 2
	Cu *int32 `json:"cu,omitempty" xml:"cu,omitempty"`
}

func (s QueryPriceV1RequestAgentNodeGroup) String() string {
	return dara.Prettify(s)
}

func (s QueryPriceV1RequestAgentNodeGroup) GoString() string {
	return s.String()
}

func (s *QueryPriceV1RequestAgentNodeGroup) GetCu() *int32 {
	return s.Cu
}

func (s *QueryPriceV1RequestAgentNodeGroup) SetCu(v int32) *QueryPriceV1RequestAgentNodeGroup {
	s.Cu = &v
	return s
}

func (s *QueryPriceV1RequestAgentNodeGroup) Validate() error {
	return dara.Validate(s)
}

type QueryPriceV1RequestBackendNodeGroups struct {
	// The number of CUs. A CU is the basic metering unit of the service. 1 CU = 1 vCPU + 4 GiB of memory. If SpecType is set to the memory-enhanced instance family, 1 CU = 1 vCPU + 8 GiB of memory.
	//
	// example:
	//
	// 8
	Cu *string `json:"cu,omitempty" xml:"cu,omitempty"`
	// The number of disks.
	//
	// example:
	//
	// 1
	DiskNumber *int32 `json:"diskNumber,omitempty" xml:"diskNumber,omitempty"`
	// The disk type of the compute group. Set this parameter to essd for dual-disk KV compute groups.
	//
	// example:
	//
	// essd
	DiskType *string `json:"diskType,omitempty" xml:"diskType,omitempty"`
	// The instance type of the local SSD for the node group. This parameter is valid only when the instance is ECS-based and SpecType is set to localSSD or bigData.
	//
	// example:
	//
	// local_ssd_4_4xlarge
	LocalStorageInstanceType *string `json:"localStorageInstanceType,omitempty" xml:"localStorageInstanceType,omitempty"`
	// The name of the compute group. Use default_warehouse for the first compute group, and use unique names for other compute groups.
	//
	// example:
	//
	// analytics
	NodeGroupName *string `json:"nodeGroupName,omitempty" xml:"nodeGroupName,omitempty"`
	// The number of nodes.
	//
	// example:
	//
	// 3
	ResidentNodeNumber *int32 `json:"residentNodeNumber,omitempty" xml:"residentNodeNumber,omitempty"`
	// The specification type of the compute group. Valid values:
	//
	// - standard: Standard Edition.
	//
	// - localSSD: local SSD.
	//
	// - bigData: large-capacity storage.
	//
	// - ramEnhanced: memory-enhanced instance family.
	//
	// - networkEnhanced: network-enhanced.
	//
	// example:
	//
	// standard
	SpecType *string `json:"specType,omitempty" xml:"specType,omitempty"`
	// The performance level (PL) of the cloud disk. Valid values:
	//
	// - pl0: up to 10,000 random read/write IOPS per disk.
	//
	// - pl1: up to 50,000 random read/write IOPS per disk.
	//
	// - pl2: up to 100,000 random read/write IOPS per disk.
	//
	// - pl3: up to 1,000,000 random read/write IOPS per disk.
	//
	// example:
	//
	// pl1
	StoragePerformanceLevel *string `json:"storagePerformanceLevel,omitempty" xml:"storagePerformanceLevel,omitempty"`
	// The storage size. Unit: GiB.
	//
	// example:
	//
	// 100
	StorageSize *int32 `json:"storageSize,omitempty" xml:"storageSize,omitempty"`
	// The number of write-ahead log (WAL) disks per node in a dual-disk KV compute group. Specify this parameter only when the target version supports dual disks.
	//
	// example:
	//
	// 1
	WalDiskNumber *int32 `json:"walDiskNumber,omitempty" xml:"walDiskNumber,omitempty"`
	// The ESSD performance level of the WAL disks in a dual-disk KV compute group.
	//
	// example:
	//
	// PL1
	WalStoragePerformanceLevel *string `json:"walStoragePerformanceLevel,omitempty" xml:"walStoragePerformanceLevel,omitempty"`
	// The capacity of a single WAL disk in a dual-disk KV compute group. Unit: GiB.
	//
	// example:
	//
	// 50
	WalStorageSize *int32 `json:"walStorageSize,omitempty" xml:"walStorageSize,omitempty"`
	// The type of the new compute group. If this parameter is not specified, the pricing is calculated based on the GENERAL type. KV indicates a row-store compute group.
	//
	// example:
	//
	// KV
	WarehouseType *string `json:"warehouseType,omitempty" xml:"warehouseType,omitempty"`
}

func (s QueryPriceV1RequestBackendNodeGroups) String() string {
	return dara.Prettify(s)
}

func (s QueryPriceV1RequestBackendNodeGroups) GoString() string {
	return s.String()
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetCu() *string {
	return s.Cu
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetDiskNumber() *int32 {
	return s.DiskNumber
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetDiskType() *string {
	return s.DiskType
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetLocalStorageInstanceType() *string {
	return s.LocalStorageInstanceType
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetResidentNodeNumber() *int32 {
	return s.ResidentNodeNumber
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetSpecType() *string {
	return s.SpecType
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetStoragePerformanceLevel() *string {
	return s.StoragePerformanceLevel
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetStorageSize() *int32 {
	return s.StorageSize
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetWalDiskNumber() *int32 {
	return s.WalDiskNumber
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetWalStoragePerformanceLevel() *string {
	return s.WalStoragePerformanceLevel
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetWalStorageSize() *int32 {
	return s.WalStorageSize
}

func (s *QueryPriceV1RequestBackendNodeGroups) GetWarehouseType() *string {
	return s.WarehouseType
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetCu(v string) *QueryPriceV1RequestBackendNodeGroups {
	s.Cu = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetDiskNumber(v int32) *QueryPriceV1RequestBackendNodeGroups {
	s.DiskNumber = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetDiskType(v string) *QueryPriceV1RequestBackendNodeGroups {
	s.DiskType = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetLocalStorageInstanceType(v string) *QueryPriceV1RequestBackendNodeGroups {
	s.LocalStorageInstanceType = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetNodeGroupName(v string) *QueryPriceV1RequestBackendNodeGroups {
	s.NodeGroupName = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetResidentNodeNumber(v int32) *QueryPriceV1RequestBackendNodeGroups {
	s.ResidentNodeNumber = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetSpecType(v string) *QueryPriceV1RequestBackendNodeGroups {
	s.SpecType = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetStoragePerformanceLevel(v string) *QueryPriceV1RequestBackendNodeGroups {
	s.StoragePerformanceLevel = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetStorageSize(v int32) *QueryPriceV1RequestBackendNodeGroups {
	s.StorageSize = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetWalDiskNumber(v int32) *QueryPriceV1RequestBackendNodeGroups {
	s.WalDiskNumber = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetWalStoragePerformanceLevel(v string) *QueryPriceV1RequestBackendNodeGroups {
	s.WalStoragePerformanceLevel = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetWalStorageSize(v int32) *QueryPriceV1RequestBackendNodeGroups {
	s.WalStorageSize = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) SetWarehouseType(v string) *QueryPriceV1RequestBackendNodeGroups {
	s.WarehouseType = &v
	return s
}

func (s *QueryPriceV1RequestBackendNodeGroups) Validate() error {
	return dara.Validate(s)
}

type QueryPriceV1RequestFrontendNodeGroups struct {
	// The number of compute units (CUs). A CU is the basic metering unit of the service. 1 CU = 1 vCPU + 4 GiB of memory.
	//
	// example:
	//
	// 8
	Cu *string `json:"cu,omitempty" xml:"cu,omitempty"`
	// The number of disks.
	//
	// example:
	//
	// 1
	DiskNumber *int32 `json:"diskNumber,omitempty" xml:"diskNumber,omitempty"`
	// The instance type of the local SSD. You do not need to set this parameter for FE compute groups.
	//
	// example:
	//
	// null
	LocalStorageInstanceType *string `json:"localStorageInstanceType,omitempty" xml:"localStorageInstanceType,omitempty"`
	// The number of nodes.
	//
	// example:
	//
	// 3
	ResidentNodeNumber *int32 `json:"residentNodeNumber,omitempty" xml:"residentNodeNumber,omitempty"`
	// The specification type of the compute group. Only the standard type is supported.
	//
	// example:
	//
	// standard
	SpecType *string `json:"specType,omitempty" xml:"specType,omitempty"`
	// The performance level (PL) of the cloud disk. Only pl1 is supported, which provides a maximum of 50,000 random read/write IOPS per disk.
	//
	// example:
	//
	// pl1
	StoragePerformanceLevel *string `json:"storagePerformanceLevel,omitempty" xml:"storagePerformanceLevel,omitempty"`
	// The storage size. Unit: GiB.
	//
	// example:
	//
	// 100
	StorageSize *int32 `json:"storageSize,omitempty" xml:"storageSize,omitempty"`
}

func (s QueryPriceV1RequestFrontendNodeGroups) String() string {
	return dara.Prettify(s)
}

func (s QueryPriceV1RequestFrontendNodeGroups) GoString() string {
	return s.String()
}

func (s *QueryPriceV1RequestFrontendNodeGroups) GetCu() *string {
	return s.Cu
}

func (s *QueryPriceV1RequestFrontendNodeGroups) GetDiskNumber() *int32 {
	return s.DiskNumber
}

func (s *QueryPriceV1RequestFrontendNodeGroups) GetLocalStorageInstanceType() *string {
	return s.LocalStorageInstanceType
}

func (s *QueryPriceV1RequestFrontendNodeGroups) GetResidentNodeNumber() *int32 {
	return s.ResidentNodeNumber
}

func (s *QueryPriceV1RequestFrontendNodeGroups) GetSpecType() *string {
	return s.SpecType
}

func (s *QueryPriceV1RequestFrontendNodeGroups) GetStoragePerformanceLevel() *string {
	return s.StoragePerformanceLevel
}

func (s *QueryPriceV1RequestFrontendNodeGroups) GetStorageSize() *int32 {
	return s.StorageSize
}

func (s *QueryPriceV1RequestFrontendNodeGroups) SetCu(v string) *QueryPriceV1RequestFrontendNodeGroups {
	s.Cu = &v
	return s
}

func (s *QueryPriceV1RequestFrontendNodeGroups) SetDiskNumber(v int32) *QueryPriceV1RequestFrontendNodeGroups {
	s.DiskNumber = &v
	return s
}

func (s *QueryPriceV1RequestFrontendNodeGroups) SetLocalStorageInstanceType(v string) *QueryPriceV1RequestFrontendNodeGroups {
	s.LocalStorageInstanceType = &v
	return s
}

func (s *QueryPriceV1RequestFrontendNodeGroups) SetResidentNodeNumber(v int32) *QueryPriceV1RequestFrontendNodeGroups {
	s.ResidentNodeNumber = &v
	return s
}

func (s *QueryPriceV1RequestFrontendNodeGroups) SetSpecType(v string) *QueryPriceV1RequestFrontendNodeGroups {
	s.SpecType = &v
	return s
}

func (s *QueryPriceV1RequestFrontendNodeGroups) SetStoragePerformanceLevel(v string) *QueryPriceV1RequestFrontendNodeGroups {
	s.StoragePerformanceLevel = &v
	return s
}

func (s *QueryPriceV1RequestFrontendNodeGroups) SetStorageSize(v int32) *QueryPriceV1RequestFrontendNodeGroups {
	s.StorageSize = &v
	return s
}

func (s *QueryPriceV1RequestFrontendNodeGroups) Validate() error {
	return dara.Validate(s)
}

type QueryPriceV1RequestObserverNodeGroups struct {
	// The number of compute units (CUs). A CU is the basic metering unit of the service. 1 CU = 1 vCPU + 4 GiB of memory.
	//
	// example:
	//
	// 8
	Cu *string `json:"cu,omitempty" xml:"cu,omitempty"`
	// The number of disks.
	//
	// example:
	//
	// 1
	DiskNumber *int32 `json:"diskNumber,omitempty" xml:"diskNumber,omitempty"`
	// The instance type of the local SSD. You do not need to set this parameter for Observer compute groups.
	//
	// example:
	//
	// null
	LocalStorageInstanceType *string `json:"localStorageInstanceType,omitempty" xml:"localStorageInstanceType,omitempty"`
	// The number of nodes.
	//
	// example:
	//
	// 3
	ResidentNodeNumber *int32 `json:"residentNodeNumber,omitempty" xml:"residentNodeNumber,omitempty"`
	// The specification type of the compute group. Only the standard type is supported.
	//
	// example:
	//
	// standard
	SpecType *string `json:"specType,omitempty" xml:"specType,omitempty"`
	// The performance level (PL) of the cloud disk. Only pl1 is supported, which provides a maximum of 50,000 random read/write IOPS per disk.
	//
	// example:
	//
	// pl1
	StoragePerformanceLevel *string `json:"storagePerformanceLevel,omitempty" xml:"storagePerformanceLevel,omitempty"`
	// The storage size. Unit: GiB.
	//
	// example:
	//
	// 100
	StorageSize *int32 `json:"storageSize,omitempty" xml:"storageSize,omitempty"`
}

func (s QueryPriceV1RequestObserverNodeGroups) String() string {
	return dara.Prettify(s)
}

func (s QueryPriceV1RequestObserverNodeGroups) GoString() string {
	return s.String()
}

func (s *QueryPriceV1RequestObserverNodeGroups) GetCu() *string {
	return s.Cu
}

func (s *QueryPriceV1RequestObserverNodeGroups) GetDiskNumber() *int32 {
	return s.DiskNumber
}

func (s *QueryPriceV1RequestObserverNodeGroups) GetLocalStorageInstanceType() *string {
	return s.LocalStorageInstanceType
}

func (s *QueryPriceV1RequestObserverNodeGroups) GetResidentNodeNumber() *int32 {
	return s.ResidentNodeNumber
}

func (s *QueryPriceV1RequestObserverNodeGroups) GetSpecType() *string {
	return s.SpecType
}

func (s *QueryPriceV1RequestObserverNodeGroups) GetStoragePerformanceLevel() *string {
	return s.StoragePerformanceLevel
}

func (s *QueryPriceV1RequestObserverNodeGroups) GetStorageSize() *int32 {
	return s.StorageSize
}

func (s *QueryPriceV1RequestObserverNodeGroups) SetCu(v string) *QueryPriceV1RequestObserverNodeGroups {
	s.Cu = &v
	return s
}

func (s *QueryPriceV1RequestObserverNodeGroups) SetDiskNumber(v int32) *QueryPriceV1RequestObserverNodeGroups {
	s.DiskNumber = &v
	return s
}

func (s *QueryPriceV1RequestObserverNodeGroups) SetLocalStorageInstanceType(v string) *QueryPriceV1RequestObserverNodeGroups {
	s.LocalStorageInstanceType = &v
	return s
}

func (s *QueryPriceV1RequestObserverNodeGroups) SetResidentNodeNumber(v int32) *QueryPriceV1RequestObserverNodeGroups {
	s.ResidentNodeNumber = &v
	return s
}

func (s *QueryPriceV1RequestObserverNodeGroups) SetSpecType(v string) *QueryPriceV1RequestObserverNodeGroups {
	s.SpecType = &v
	return s
}

func (s *QueryPriceV1RequestObserverNodeGroups) SetStoragePerformanceLevel(v string) *QueryPriceV1RequestObserverNodeGroups {
	s.StoragePerformanceLevel = &v
	return s
}

func (s *QueryPriceV1RequestObserverNodeGroups) SetStorageSize(v int32) *QueryPriceV1RequestObserverNodeGroups {
	s.StorageSize = &v
	return s
}

func (s *QueryPriceV1RequestObserverNodeGroups) Validate() error {
	return dara.Validate(s)
}
