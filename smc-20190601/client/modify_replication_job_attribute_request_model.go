// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyReplicationJobAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContainerNamespace(v string) *ModifyReplicationJobAttributeRequest
	GetContainerNamespace() *string
	SetContainerRepository(v string) *ModifyReplicationJobAttributeRequest
	GetContainerRepository() *string
	SetContainerTag(v string) *ModifyReplicationJobAttributeRequest
	GetContainerTag() *string
	SetDataDisk(v []*ModifyReplicationJobAttributeRequestDataDisk) *ModifyReplicationJobAttributeRequest
	GetDataDisk() []*ModifyReplicationJobAttributeRequestDataDisk
	SetDescription(v string) *ModifyReplicationJobAttributeRequest
	GetDescription() *string
	SetFrequency(v int32) *ModifyReplicationJobAttributeRequest
	GetFrequency() *int32
	SetImageName(v string) *ModifyReplicationJobAttributeRequest
	GetImageName() *string
	SetInstanceId(v string) *ModifyReplicationJobAttributeRequest
	GetInstanceId() *string
	SetInstanceRamRole(v string) *ModifyReplicationJobAttributeRequest
	GetInstanceRamRole() *string
	SetInstanceType(v string) *ModifyReplicationJobAttributeRequest
	GetInstanceType() *string
	SetJobId(v string) *ModifyReplicationJobAttributeRequest
	GetJobId() *string
	SetLaunchParameters(v string) *ModifyReplicationJobAttributeRequest
	GetLaunchParameters() *string
	SetLaunchTemplateId(v string) *ModifyReplicationJobAttributeRequest
	GetLaunchTemplateId() *string
	SetLaunchTemplateVersion(v string) *ModifyReplicationJobAttributeRequest
	GetLaunchTemplateVersion() *string
	SetMaxNumberOfImageToKeep(v int32) *ModifyReplicationJobAttributeRequest
	GetMaxNumberOfImageToKeep() *int32
	SetName(v string) *ModifyReplicationJobAttributeRequest
	GetName() *string
	SetNetMode(v int32) *ModifyReplicationJobAttributeRequest
	GetNetMode() *int32
	SetOwnerId(v int64) *ModifyReplicationJobAttributeRequest
	GetOwnerId() *int64
	SetReplicationParameters(v string) *ModifyReplicationJobAttributeRequest
	GetReplicationParameters() *string
	SetResourceOwnerAccount(v string) *ModifyReplicationJobAttributeRequest
	GetResourceOwnerAccount() *string
	SetScheduledStartTime(v string) *ModifyReplicationJobAttributeRequest
	GetScheduledStartTime() *string
	SetSystemDiskPart(v []*ModifyReplicationJobAttributeRequestSystemDiskPart) *ModifyReplicationJobAttributeRequest
	GetSystemDiskPart() []*ModifyReplicationJobAttributeRequestSystemDiskPart
	SetSystemDiskSize(v int32) *ModifyReplicationJobAttributeRequest
	GetSystemDiskSize() *int32
	SetTargetType(v string) *ModifyReplicationJobAttributeRequest
	GetTargetType() *string
	SetVSwitchId(v string) *ModifyReplicationJobAttributeRequest
	GetVSwitchId() *string
	SetValidTime(v string) *ModifyReplicationJobAttributeRequest
	GetValidTime() *string
	SetVpcId(v string) *ModifyReplicationJobAttributeRequest
	GetVpcId() *string
}

type ModifyReplicationJobAttributeRequest struct {
	// The Docker namespace. For more information about Docker container images, see [Container Registry](https://help.aliyun.com/document_detail/60744.html).
	//
	// example:
	//
	// testNamespace
	ContainerNamespace *string `json:"ContainerNamespace,omitempty" xml:"ContainerNamespace,omitempty"`
	// The Docker image repository. For more information about Docker container images, see [Container Registry](https://help.aliyun.com/document_detail/60744.html).
	//
	// example:
	//
	// testRepository
	ContainerRepository *string `json:"ContainerRepository,omitempty" xml:"ContainerRepository,omitempty"`
	// The Docker image tag. For more information about Docker container images, see [Container Registry](https://help.aliyun.com/document_detail/60744.html).
	//
	// example:
	//
	// CentOS:v1
	ContainerTag *string `json:"ContainerTag,omitempty" xml:"ContainerTag,omitempty"`
	// The list of data cloud disks.
	DataDisk []*ModifyReplicationJobAttributeRequestDataDisk `json:"DataDisk,omitempty" xml:"DataDisk,omitempty" type:"Repeated"`
	// The description of the migration task. The description must be 2 to 128 characters in length and start with a letter or a Chinese character. It cannot start with `http://` or `https://`. It can contain digits, colons (:), underscores (_), and hyphens (-).
	//
	// example:
	//
	// This_is_my_migration_task
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The interval at which the incremental migration task runs. Unit: hours. Valid values: 1 to 168.
	//
	// This parameter is required when the `RunOnce` parameter is set to false.
	//
	// example:
	//
	// 10
	Frequency *int32 `json:"Frequency,omitempty" xml:"Frequency,omitempty"`
	// The name of the destination image delivered by the migration task. The name of the destination image must meet the following requirements:
	//
	// - The image name must be unique within the same Alibaba Cloud region.
	//
	// - It must be 2 to 128 characters in length, must start with a letter or a Chinese character, and cannot start with `http://` or `https://`. It can contain digits, half-width colons (:), underscores (_), and hyphens (-).
	//
	// > If an image with the same name already exists in the current region when the migration task is running, the system automatically appends the migration task ID (JobId) to the image name as a suffix, such as ImageName-JobId.
	//
	// example:
	//
	// testAliCloudImageName
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The target instance ID.
	//
	// example:
	//
	// i-bp1f1dvfto1sigz5****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the RAM role for the instance.
	//
	// example:
	//
	// SMCAdmin
	InstanceRamRole *string `json:"InstanceRamRole,omitempty" xml:"InstanceRamRole,omitempty"`
	// The instance type of the intermediate instance.
	//
	// You can call the [DescribeInstanceTypes](https://help.aliyun.com/document_detail/25620.html) operation to query the instance types provided by Elastic Compute Service (ECS) servers.
	//
	// - If you specify this parameter, the system uses this instance type to create the intermediate instance. If the inventory of this instance type is insufficient, the migration task fails to be created.
	//
	// - If you do not specify this parameter, the system by default selects an instance type in a specific order to create the intermediate instance. For more information, see [SMC FAQ: What are the instance types of intermediate instances?](https://help.aliyun.com/document_detail/121707.html).
	//
	// example:
	//
	// ecs.c5.large
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The ID of the migration task.
	//
	// This parameter is required.
	//
	// example:
	//
	// j-bp19vlwm0tyigbmj****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The LaunchParameters parameter takes effect only when TargetType is set to NewInstance.
	//
	// example:
	//
	// {     "regionId": "cn-hangzhou",     "zoneId": "cn-hangzhou-i",     "instanceType": "ecs.c5.large",     "diskCategory": "cloud_essd",     "diskPerformanceLevel": "PL0",     "diskEncrypted": true,     "vpcId": "vpc-xxx",     "vSwitchId": "vsw-xxx",     "securityGroupId": "sg-xxx",     "internetMaxBandwidthOut": 10,     "ipStrategy":"auto",     "autoStart": true }
	LaunchParameters *string `json:"LaunchParameters,omitempty" xml:"LaunchParameters,omitempty"`
	// The ID of the instance launch template.
	//
	// example:
	//
	// lt-bp16jovvln1cgaaq****
	LaunchTemplateId *string `json:"LaunchTemplateId,omitempty" xml:"LaunchTemplateId,omitempty"`
	// The version of the instance launch template.
	//
	// example:
	//
	// Latest
	LaunchTemplateVersion *string `json:"LaunchTemplateVersion,omitempty" xml:"LaunchTemplateVersion,omitempty"`
	// The maximum number of images retained by default for the incremental migration task. Valid values: 1 to 10.
	//
	// This parameter is required when the `RunOnce` parameter is set to false.
	//
	// example:
	//
	// 5
	MaxNumberOfImageToKeep *int32 `json:"MaxNumberOfImageToKeep,omitempty" xml:"MaxNumberOfImageToKeep,omitempty"`
	// The name of the migration task. The name must meet the following requirements:
	//
	// - The task name must be unique.
	//
	// - The name must be 2 to 128 characters in length. It must start with a letter or a Chinese character and cannot start with `http://` or `https://`. It can contain digits, colons (:), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testMigrationTaskName
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The network mode for data transmission. Valid values:
	//
	// - 0: Internet transmission mode. This mode requires that your source server can access the Internet. Migration data is transmitted over the Internet.
	//
	// - 2: Internal network transmission mode. If you select this mode, you must specify the VSwitchId parameter. The VpcId parameter is optional because the service can query it internally through an API operation.
	//
	// example:
	//
	// 0
	NetMode *int32 `json:"NetMode,omitempty" xml:"NetMode,omitempty"`
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The parameter information of the replication driver. The parameter information is a JSON-formatted key-value pair with fixed keys. Maximum length: 2,048 characters.
	//
	// A replication driver is a tool used to replicate data from the source server to the intermediate instance. Different replication drivers may support different parameters. The SMT replication driver currently supports the following parameters:
	//
	// - bandwidth_limit: the bandwidth limit for transmission speed.
	//
	// - compress_level: the compression ratio for transmission.
	//
	// - checksum: specifies whether to enable checksum verification.
	//
	// For the values of the replication driver, see the `SourceServers.ReplicationDriver` response parameter in [DescribeSourceServers](https://help.aliyun.com/document_detail/2402126.html).
	//
	// example:
	//
	// {"bandwidth_limit":0,"compress_level":1,"checksum":true}
	ReplicationParameters *string `json:"ReplicationParameters,omitempty" xml:"ReplicationParameters,omitempty"`
	ResourceOwnerAccount  *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The scheduled start time of the migration task. SMC automatically starts the migration task at the specified time.
	//
	// The time must follow the ISO 8601 standard and use UTC. The format is YYYY-MM-DDThh:mm:ssZ. For example, 2018-01-01T12:00:00Z indicates 20:00:00 on January 1, 2018 (UTC+8).
	//
	// > If the start time is left empty, SMC does not automatically start the migration task. You must call the [StartReplicationJob](https://help.aliyun.com/document_detail/121823.html) operation to start the task.
	//
	// example:
	//
	// 2019-06-04T13:35:00Z
	ScheduledStartTime *string `json:"ScheduledStartTime,omitempty" xml:"ScheduledStartTime,omitempty"`
	// The partition list of the system cloud disk.
	SystemDiskPart []*ModifyReplicationJobAttributeRequestSystemDiskPart `json:"SystemDiskPart,omitempty" xml:"SystemDiskPart,omitempty" type:"Repeated"`
	// The size of the system cloud disk on the target ECS instance. Unit: GiB. Valid values: 20 to 500.
	//
	// > The value of this parameter must be greater than the actual used space of the system cloud disk on the source server. For example, if the source system cloud disk is 500 GiB in size and 100 GiB is actually used, the value of this parameter must be greater than 100 GiB.
	//
	// example:
	//
	// 50
	SystemDiskSize *int32 `json:"SystemDiskSize,omitempty" xml:"SystemDiskSize,omitempty"`
	// The target type for migration delivery. This parameter can only be modified before the migration task is started. Valid values:
	//
	// - Image: After the migration succeeds, Server Migration Center (SMC) generates an Alibaba Cloud image for your source server. You can use this image to create an ECS instance to complete the migration to Alibaba Cloud.
	//
	// - ContainerImage: After the migration succeeds, SMC generates a container image for your source server. You can use this image in Container Registry.
	//
	// - TargetInstance: After the migration succeeds, SMC migrates your migration source directly to the target instance. When you set this parameter to TargetInstance, you must also specify the `InstanceId` parameter.
	//
	// > - The value of this parameter is not case-sensitive.
	//
	// - Windows and ARM-based operating systems do not support migration to container images.
	//
	// example:
	//
	// Image
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	// The ID of the vSwitch in the specified VPC.
	//
	// example:
	//
	// vsw-bp1ddbrxdlrcbim46****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The expiration time of the migration task. Valid values: 7 days to 90 days after the migration task is created.
	//
	// - The expiration time can only be modified when the migration task is in the Ready, Running, Stopped, InError, or Waiting state.
	//
	// - The expiration time must follow the ISO 8601 standard and use UTC. The format is `YYYY-MM-DDThh:mm:ssZ`. For example, 2018-01-01T12:00:00Z indicates 20:00:00 on January 1, 2018 (UTC+8).
	//
	// - If the expiration time is left empty, the task is valid indefinitely.
	//
	// - After the task expires, it is marked as expired and retained for 7 days. The system automatically cleans it up after 7 days.
	//
	// Default value: 30 days after the migration task is created, which means the default validity period of the migration task is 30 days after creation.
	//
	// example:
	//
	// 2019-06-04T13:35:00Z
	ValidTime *string `json:"ValidTime,omitempty" xml:"ValidTime,omitempty"`
	// The ID of the VPC that is configured with Express Connect or a VPN gateway.
	//
	// example:
	//
	// vpc-bp1vwnn14rqpyiczj****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ModifyReplicationJobAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyReplicationJobAttributeRequest) GoString() string {
	return s.String()
}

func (s *ModifyReplicationJobAttributeRequest) GetContainerNamespace() *string {
	return s.ContainerNamespace
}

func (s *ModifyReplicationJobAttributeRequest) GetContainerRepository() *string {
	return s.ContainerRepository
}

func (s *ModifyReplicationJobAttributeRequest) GetContainerTag() *string {
	return s.ContainerTag
}

func (s *ModifyReplicationJobAttributeRequest) GetDataDisk() []*ModifyReplicationJobAttributeRequestDataDisk {
	return s.DataDisk
}

func (s *ModifyReplicationJobAttributeRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyReplicationJobAttributeRequest) GetFrequency() *int32 {
	return s.Frequency
}

func (s *ModifyReplicationJobAttributeRequest) GetImageName() *string {
	return s.ImageName
}

func (s *ModifyReplicationJobAttributeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyReplicationJobAttributeRequest) GetInstanceRamRole() *string {
	return s.InstanceRamRole
}

func (s *ModifyReplicationJobAttributeRequest) GetInstanceType() *string {
	return s.InstanceType
}

func (s *ModifyReplicationJobAttributeRequest) GetJobId() *string {
	return s.JobId
}

func (s *ModifyReplicationJobAttributeRequest) GetLaunchParameters() *string {
	return s.LaunchParameters
}

func (s *ModifyReplicationJobAttributeRequest) GetLaunchTemplateId() *string {
	return s.LaunchTemplateId
}

func (s *ModifyReplicationJobAttributeRequest) GetLaunchTemplateVersion() *string {
	return s.LaunchTemplateVersion
}

func (s *ModifyReplicationJobAttributeRequest) GetMaxNumberOfImageToKeep() *int32 {
	return s.MaxNumberOfImageToKeep
}

func (s *ModifyReplicationJobAttributeRequest) GetName() *string {
	return s.Name
}

func (s *ModifyReplicationJobAttributeRequest) GetNetMode() *int32 {
	return s.NetMode
}

func (s *ModifyReplicationJobAttributeRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyReplicationJobAttributeRequest) GetReplicationParameters() *string {
	return s.ReplicationParameters
}

func (s *ModifyReplicationJobAttributeRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyReplicationJobAttributeRequest) GetScheduledStartTime() *string {
	return s.ScheduledStartTime
}

func (s *ModifyReplicationJobAttributeRequest) GetSystemDiskPart() []*ModifyReplicationJobAttributeRequestSystemDiskPart {
	return s.SystemDiskPart
}

func (s *ModifyReplicationJobAttributeRequest) GetSystemDiskSize() *int32 {
	return s.SystemDiskSize
}

func (s *ModifyReplicationJobAttributeRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *ModifyReplicationJobAttributeRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *ModifyReplicationJobAttributeRequest) GetValidTime() *string {
	return s.ValidTime
}

func (s *ModifyReplicationJobAttributeRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *ModifyReplicationJobAttributeRequest) SetContainerNamespace(v string) *ModifyReplicationJobAttributeRequest {
	s.ContainerNamespace = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetContainerRepository(v string) *ModifyReplicationJobAttributeRequest {
	s.ContainerRepository = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetContainerTag(v string) *ModifyReplicationJobAttributeRequest {
	s.ContainerTag = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetDataDisk(v []*ModifyReplicationJobAttributeRequestDataDisk) *ModifyReplicationJobAttributeRequest {
	s.DataDisk = v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetDescription(v string) *ModifyReplicationJobAttributeRequest {
	s.Description = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetFrequency(v int32) *ModifyReplicationJobAttributeRequest {
	s.Frequency = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetImageName(v string) *ModifyReplicationJobAttributeRequest {
	s.ImageName = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetInstanceId(v string) *ModifyReplicationJobAttributeRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetInstanceRamRole(v string) *ModifyReplicationJobAttributeRequest {
	s.InstanceRamRole = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetInstanceType(v string) *ModifyReplicationJobAttributeRequest {
	s.InstanceType = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetJobId(v string) *ModifyReplicationJobAttributeRequest {
	s.JobId = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetLaunchParameters(v string) *ModifyReplicationJobAttributeRequest {
	s.LaunchParameters = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetLaunchTemplateId(v string) *ModifyReplicationJobAttributeRequest {
	s.LaunchTemplateId = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetLaunchTemplateVersion(v string) *ModifyReplicationJobAttributeRequest {
	s.LaunchTemplateVersion = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetMaxNumberOfImageToKeep(v int32) *ModifyReplicationJobAttributeRequest {
	s.MaxNumberOfImageToKeep = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetName(v string) *ModifyReplicationJobAttributeRequest {
	s.Name = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetNetMode(v int32) *ModifyReplicationJobAttributeRequest {
	s.NetMode = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetOwnerId(v int64) *ModifyReplicationJobAttributeRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetReplicationParameters(v string) *ModifyReplicationJobAttributeRequest {
	s.ReplicationParameters = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetResourceOwnerAccount(v string) *ModifyReplicationJobAttributeRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetScheduledStartTime(v string) *ModifyReplicationJobAttributeRequest {
	s.ScheduledStartTime = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetSystemDiskPart(v []*ModifyReplicationJobAttributeRequestSystemDiskPart) *ModifyReplicationJobAttributeRequest {
	s.SystemDiskPart = v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetSystemDiskSize(v int32) *ModifyReplicationJobAttributeRequest {
	s.SystemDiskSize = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetTargetType(v string) *ModifyReplicationJobAttributeRequest {
	s.TargetType = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetVSwitchId(v string) *ModifyReplicationJobAttributeRequest {
	s.VSwitchId = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetValidTime(v string) *ModifyReplicationJobAttributeRequest {
	s.ValidTime = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) SetVpcId(v string) *ModifyReplicationJobAttributeRequest {
	s.VpcId = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequest) Validate() error {
	if s.DataDisk != nil {
		for _, item := range s.DataDisk {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SystemDiskPart != nil {
		for _, item := range s.SystemDiskPart {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyReplicationJobAttributeRequestDataDisk struct {
	// The index of the data cloud disk on the target ECS instance. Valid values: 1 to 16.
	//
	// The initial value is 1.
	//
	// > You can only create target data cloud disks for data cloud disks that exist on the source server.
	//
	// example:
	//
	// 1
	Index *int32 `json:"Index,omitempty" xml:"Index,omitempty"`
	// The partition list.
	Part []*ModifyReplicationJobAttributeRequestDataDiskPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
	// The size of the data cloud disk on the target ECS instance. Unit: GiB. Valid values: 20 to 32768.
	//
	// > The value of this parameter must be greater than the actual used space of the data cloud disk on the source server. For example, if the source data cloud disk is 500 GiB in size and 100 GiB is actually used, the value of this parameter must be greater than 100 GiB.
	//
	// example:
	//
	// 100
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s ModifyReplicationJobAttributeRequestDataDisk) String() string {
	return dara.Prettify(s)
}

func (s ModifyReplicationJobAttributeRequestDataDisk) GoString() string {
	return s.String()
}

func (s *ModifyReplicationJobAttributeRequestDataDisk) GetIndex() *int32 {
	return s.Index
}

func (s *ModifyReplicationJobAttributeRequestDataDisk) GetPart() []*ModifyReplicationJobAttributeRequestDataDiskPart {
	return s.Part
}

func (s *ModifyReplicationJobAttributeRequestDataDisk) GetSize() *int32 {
	return s.Size
}

func (s *ModifyReplicationJobAttributeRequestDataDisk) SetIndex(v int32) *ModifyReplicationJobAttributeRequestDataDisk {
	s.Index = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequestDataDisk) SetPart(v []*ModifyReplicationJobAttributeRequestDataDiskPart) *ModifyReplicationJobAttributeRequestDataDisk {
	s.Part = v
	return s
}

func (s *ModifyReplicationJobAttributeRequestDataDisk) SetSize(v int32) *ModifyReplicationJobAttributeRequestDataDisk {
	s.Size = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequestDataDisk) Validate() error {
	if s.Part != nil {
		for _, item := range s.Part {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyReplicationJobAttributeRequestDataDiskPart struct {
	// Specifies whether to enable block replication for partition N on target data cloud disk N. Valid values:
	//
	// - true
	//
	// - false
	//
	// example:
	//
	// true
	Block *bool `json:"Block,omitempty" xml:"Block,omitempty"`
	// The device identifier of partition N on target data cloud disk N.
	//
	// > For the actual value of N, refer to the partition device identifier of the migration source.
	//
	// example:
	//
	// 0_1
	Device *string `json:"Device,omitempty" xml:"Device,omitempty"`
	// The size of partition N on target data cloud disk N. Unit: bytes. Default value: the size of the corresponding partition on the source data cloud disk.
	//
	// > The size of a partition cannot exceed the size of the data cloud disk, and the total size of all partitions on the same data cloud disk cannot exceed the size of the data cloud disk.
	//
	// example:
	//
	// 254803968
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s ModifyReplicationJobAttributeRequestDataDiskPart) String() string {
	return dara.Prettify(s)
}

func (s ModifyReplicationJobAttributeRequestDataDiskPart) GoString() string {
	return s.String()
}

func (s *ModifyReplicationJobAttributeRequestDataDiskPart) GetBlock() *bool {
	return s.Block
}

func (s *ModifyReplicationJobAttributeRequestDataDiskPart) GetDevice() *string {
	return s.Device
}

func (s *ModifyReplicationJobAttributeRequestDataDiskPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ModifyReplicationJobAttributeRequestDataDiskPart) SetBlock(v bool) *ModifyReplicationJobAttributeRequestDataDiskPart {
	s.Block = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequestDataDiskPart) SetDevice(v string) *ModifyReplicationJobAttributeRequestDataDiskPart {
	s.Device = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequestDataDiskPart) SetSizeBytes(v int64) *ModifyReplicationJobAttributeRequestDataDiskPart {
	s.SizeBytes = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequestDataDiskPart) Validate() error {
	return dara.Validate(s)
}

type ModifyReplicationJobAttributeRequestSystemDiskPart struct {
	// Specifies whether to enable block replication for partition N on the target system cloud disk. Valid values:
	//
	// - true
	//
	// - false
	//
	// example:
	//
	// true
	Block *bool `json:"Block,omitempty" xml:"Block,omitempty"`
	// The device identifier of partition N on the target system cloud disk.
	//
	// > For the actual value of N, refer to the partition device identifier of the migration source.
	//
	// example:
	//
	// 0_1
	Device *string `json:"Device,omitempty" xml:"Device,omitempty"`
	// The size of partition N on the target system cloud disk. Unit: bytes. Default value: the size of the corresponding partition on the source system cloud disk.
	//
	// > The size of a partition cannot exceed the size of the system cloud disk, and the total size of all partitions on the system cloud disk cannot exceed the size of the system cloud disk.
	//
	// example:
	//
	// 254803968
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s ModifyReplicationJobAttributeRequestSystemDiskPart) String() string {
	return dara.Prettify(s)
}

func (s ModifyReplicationJobAttributeRequestSystemDiskPart) GoString() string {
	return s.String()
}

func (s *ModifyReplicationJobAttributeRequestSystemDiskPart) GetBlock() *bool {
	return s.Block
}

func (s *ModifyReplicationJobAttributeRequestSystemDiskPart) GetDevice() *string {
	return s.Device
}

func (s *ModifyReplicationJobAttributeRequestSystemDiskPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ModifyReplicationJobAttributeRequestSystemDiskPart) SetBlock(v bool) *ModifyReplicationJobAttributeRequestSystemDiskPart {
	s.Block = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequestSystemDiskPart) SetDevice(v string) *ModifyReplicationJobAttributeRequestSystemDiskPart {
	s.Device = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequestSystemDiskPart) SetSizeBytes(v int64) *ModifyReplicationJobAttributeRequestSystemDiskPart {
	s.SizeBytes = &v
	return s
}

func (s *ModifyReplicationJobAttributeRequestSystemDiskPart) Validate() error {
	return dara.Validate(s)
}
