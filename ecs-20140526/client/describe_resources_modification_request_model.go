// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeResourcesModificationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConditions(v []*string) *DescribeResourcesModificationRequest
	GetConditions() []*string
	SetCores(v int32) *DescribeResourcesModificationRequest
	GetCores() *int32
	SetDestinationResource(v string) *DescribeResourcesModificationRequest
	GetDestinationResource() *string
	SetInstanceType(v string) *DescribeResourcesModificationRequest
	GetInstanceType() *string
	SetMemory(v float32) *DescribeResourcesModificationRequest
	GetMemory() *float32
	SetMigrateAcrossZone(v bool) *DescribeResourcesModificationRequest
	GetMigrateAcrossZone() *bool
	SetOperationType(v string) *DescribeResourcesModificationRequest
	GetOperationType() *string
	SetOwnerAccount(v string) *DescribeResourcesModificationRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DescribeResourcesModificationRequest
	GetOwnerId() *int64
	SetRegionId(v string) *DescribeResourcesModificationRequest
	GetRegionId() *string
	SetResourceId(v string) *DescribeResourcesModificationRequest
	GetResourceId() *string
	SetResourceOwnerAccount(v string) *DescribeResourcesModificationRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DescribeResourcesModificationRequest
	GetResourceOwnerId() *int64
	SetZoneId(v string) *DescribeResourcesModificationRequest
	GetZoneId() *string
}

type DescribeResourcesModificationRequest struct {
	// The list of conditions.
	Conditions []*string `json:"Conditions,omitempty" xml:"Conditions,omitempty" type:"Repeated"`
	// The number of vCPUs of the target instance type. For valid values, see [Instance families](https://help.aliyun.com/document_detail/25378.html).
	//
	// This parameter is valid only when the DestinationResource parameter is set to InstanceType.
	//
	// example:
	//
	// 2
	Cores *int32 `json:"Cores,omitempty" xml:"Cores,omitempty"`
	// The type of the resource to be changed. Valid values:
	//
	//
	//
	// - InstanceType: instance type.
	//
	// - SystemDisk: system disk type.
	//
	//   If this parameter is set to SystemDisk, you must also specify the InstanceType parameter. This indicates the cloud disk types required by the destination instance type.
	//
	// This parameter is required.
	//
	// example:
	//
	// InstanceType
	DestinationResource *string `json:"DestinationResource,omitempty" xml:"DestinationResource,omitempty"`
	// The target instance type. For more information, see [Instance families](https://help.aliyun.com/document_detail/25378.html). You can also call the [DescribeInstanceTypes](https://help.aliyun.com/document_detail/25620.html) operation to query the latest instance types.
	//
	// If the DestinationResource parameter is set to SystemDisk, you must also specify the InstanceType parameter. This specifies the disk category required by the target instance type.
	//
	// example:
	//
	// ecs.g7.large
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The memory size of the target instance type, in GiB. For valid values, see [Instance families](https://help.aliyun.com/document_detail/25378.html).
	//
	// This parameter is valid only when DestinationResource is set to InstanceType.
	//
	// example:
	//
	// 8.0
	Memory *float32 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// Specifies whether to allow the instance type to be upgraded across zones. Valid values:
	//
	//
	//
	// - true: Supported.
	//
	// - false: Not supported.
	//
	// Default value: false.
	//
	// When the parameter MigrateAcrossZone is set to true, take note of the following items after you upgrade the Elastic Compute Service server based on the returned information:
	//
	//
	//
	// - VPC-connected instances: For [retired instance types](https://help.aliyun.com/document_detail/55263.html), when an Upgrade/Downgrade is performed to change a non-I/O optimized instance to an I/O optimized instance, the cloud disk device names and software authorization codes of the Elastic Compute Service server change. For Linux instances, basic disks (cloud) are identified as xvda or xvdb, and ultra disks (cloud_efficiency) and standard SSDs (cloud_ssd) are identified as vda or vdb.
	//
	// example:
	//
	// true
	MigrateAcrossZone *bool `json:"MigrateAcrossZone,omitempty" xml:"MigrateAcrossZone,omitempty"`
	// The operation type for changing the resource configuration.
	//
	// - Valid values for subscription resources:
	//
	//     - Upgrade: upgrades the resource.
	//
	//     - Downgrade: downgrades the resource.
	//
	//     - RenewDowngrade: decrease the quota upon renewal.
	//
	//     - RenewModify: Upgrade/Downgrade upon renewal for an expired instance.
	//
	// - Valid value for pay-as-you-go resources: Upgrade.
	//
	// Default value: Upgrade.
	//
	// example:
	//
	// Upgrade
	OperationType *string `json:"OperationType,omitempty" xml:"OperationType,omitempty"`
	OwnerAccount  *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId       *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID of the instance to be changed. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) operation to query the most recent region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The instance ID of the instance whose instance type or system disk type you want to change.
	//
	// This parameter is required.
	//
	// example:
	//
	// i-bp67acfmxazb4p****
	ResourceId           *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The ID of the destination zone.
	//
	// Specify this parameter when you need to change the instance type across zones.
	//
	// example:
	//
	// cn-hangzhou-e
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeResourcesModificationRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeResourcesModificationRequest) GoString() string {
	return s.String()
}

func (s *DescribeResourcesModificationRequest) GetConditions() []*string {
	return s.Conditions
}

func (s *DescribeResourcesModificationRequest) GetCores() *int32 {
	return s.Cores
}

func (s *DescribeResourcesModificationRequest) GetDestinationResource() *string {
	return s.DestinationResource
}

func (s *DescribeResourcesModificationRequest) GetInstanceType() *string {
	return s.InstanceType
}

func (s *DescribeResourcesModificationRequest) GetMemory() *float32 {
	return s.Memory
}

func (s *DescribeResourcesModificationRequest) GetMigrateAcrossZone() *bool {
	return s.MigrateAcrossZone
}

func (s *DescribeResourcesModificationRequest) GetOperationType() *string {
	return s.OperationType
}

func (s *DescribeResourcesModificationRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DescribeResourcesModificationRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DescribeResourcesModificationRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeResourcesModificationRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *DescribeResourcesModificationRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DescribeResourcesModificationRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeResourcesModificationRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeResourcesModificationRequest) SetConditions(v []*string) *DescribeResourcesModificationRequest {
	s.Conditions = v
	return s
}

func (s *DescribeResourcesModificationRequest) SetCores(v int32) *DescribeResourcesModificationRequest {
	s.Cores = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetDestinationResource(v string) *DescribeResourcesModificationRequest {
	s.DestinationResource = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetInstanceType(v string) *DescribeResourcesModificationRequest {
	s.InstanceType = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetMemory(v float32) *DescribeResourcesModificationRequest {
	s.Memory = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetMigrateAcrossZone(v bool) *DescribeResourcesModificationRequest {
	s.MigrateAcrossZone = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetOperationType(v string) *DescribeResourcesModificationRequest {
	s.OperationType = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetOwnerAccount(v string) *DescribeResourcesModificationRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetOwnerId(v int64) *DescribeResourcesModificationRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetRegionId(v string) *DescribeResourcesModificationRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetResourceId(v string) *DescribeResourcesModificationRequest {
	s.ResourceId = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetResourceOwnerAccount(v string) *DescribeResourcesModificationRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetResourceOwnerId(v int64) *DescribeResourcesModificationRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeResourcesModificationRequest) SetZoneId(v string) *DescribeResourcesModificationRequest {
	s.ZoneId = &v
	return s
}

func (s *DescribeResourcesModificationRequest) Validate() error {
	return dara.Validate(s)
}
