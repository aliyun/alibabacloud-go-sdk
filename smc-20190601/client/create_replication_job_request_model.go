// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateReplicationJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateReplicationJobRequest
	GetClientToken() *string
	SetContainerNamespace(v string) *CreateReplicationJobRequest
	GetContainerNamespace() *string
	SetContainerRepository(v string) *CreateReplicationJobRequest
	GetContainerRepository() *string
	SetContainerTag(v string) *CreateReplicationJobRequest
	GetContainerTag() *string
	SetDataDisk(v []*CreateReplicationJobRequestDataDisk) *CreateReplicationJobRequest
	GetDataDisk() []*CreateReplicationJobRequestDataDisk
	SetDescription(v string) *CreateReplicationJobRequest
	GetDescription() *string
	SetDisks(v *CreateReplicationJobRequestDisks) *CreateReplicationJobRequest
	GetDisks() *CreateReplicationJobRequestDisks
	SetFrequency(v int32) *CreateReplicationJobRequest
	GetFrequency() *int32
	SetImageName(v string) *CreateReplicationJobRequest
	GetImageName() *string
	SetInstanceId(v string) *CreateReplicationJobRequest
	GetInstanceId() *string
	SetInstanceRamRole(v string) *CreateReplicationJobRequest
	GetInstanceRamRole() *string
	SetInstanceType(v string) *CreateReplicationJobRequest
	GetInstanceType() *string
	SetJobType(v int32) *CreateReplicationJobRequest
	GetJobType() *int32
	SetLaunchParameters(v string) *CreateReplicationJobRequest
	GetLaunchParameters() *string
	SetLaunchTemplateId(v string) *CreateReplicationJobRequest
	GetLaunchTemplateId() *string
	SetLaunchTemplateVersion(v string) *CreateReplicationJobRequest
	GetLaunchTemplateVersion() *string
	SetLicenseType(v string) *CreateReplicationJobRequest
	GetLicenseType() *string
	SetMaxNumberOfImageToKeep(v int32) *CreateReplicationJobRequest
	GetMaxNumberOfImageToKeep() *int32
	SetName(v string) *CreateReplicationJobRequest
	GetName() *string
	SetNetMode(v int32) *CreateReplicationJobRequest
	GetNetMode() *int32
	SetOwnerId(v int64) *CreateReplicationJobRequest
	GetOwnerId() *int64
	SetRegionId(v string) *CreateReplicationJobRequest
	GetRegionId() *string
	SetReplicationParameters(v string) *CreateReplicationJobRequest
	GetReplicationParameters() *string
	SetResourceGroupId(v string) *CreateReplicationJobRequest
	GetResourceGroupId() *string
	SetResourceOwnerAccount(v string) *CreateReplicationJobRequest
	GetResourceOwnerAccount() *string
	SetRunOnce(v bool) *CreateReplicationJobRequest
	GetRunOnce() *bool
	SetScheduledStartTime(v string) *CreateReplicationJobRequest
	GetScheduledStartTime() *string
	SetSourceId(v string) *CreateReplicationJobRequest
	GetSourceId() *string
	SetSystemDiskPart(v []*CreateReplicationJobRequestSystemDiskPart) *CreateReplicationJobRequest
	GetSystemDiskPart() []*CreateReplicationJobRequestSystemDiskPart
	SetSystemDiskSize(v int32) *CreateReplicationJobRequest
	GetSystemDiskSize() *int32
	SetTag(v []*CreateReplicationJobRequestTag) *CreateReplicationJobRequest
	GetTag() []*CreateReplicationJobRequestTag
	SetTargetType(v string) *CreateReplicationJobRequest
	GetTargetType() *string
	SetVSwitchId(v string) *CreateReplicationJobRequest
	GetVSwitchId() *string
	SetValidTime(v string) *CreateReplicationJobRequest
	GetValidTime() *string
	SetVpcId(v string) *CreateReplicationJobRequest
	GetVpcId() *string
}

type CreateReplicationJobRequest struct {
	// Ensures the idempotence of the request. You can generate a parameter value of up to 64 ASCII characters from the client and assign the value to ClientToken to ensure the idempotence of retried requests. For more information, see [How to ensure idempotence](https://help.aliyun.com/document_detail/25693.html).
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The namespace of Docker. For more information about Docker container images, see [Container Registry](https://help.aliyun.com/document_detail/60744.html).
	//
	// example:
	//
	// testNamespace
	ContainerNamespace *string `json:"ContainerNamespace,omitempty" xml:"ContainerNamespace,omitempty"`
	// The image repository of Docker. For more information about Docker container images, see [Container Registry](https://help.aliyun.com/document_detail/60744.html).
	//
	// example:
	//
	// testRepository
	ContainerRepository *string `json:"ContainerRepository,omitempty" xml:"ContainerRepository,omitempty"`
	// The image tag of Docker. For more information about Docker container images, see [Container Registry](https://help.aliyun.com/document_detail/60744.html).
	//
	// example:
	//
	// CentOS:v1
	ContainerTag *string `json:"ContainerTag,omitempty" xml:"ContainerTag,omitempty"`
	// The list of data cloud disk information.
	DataDisk []*CreateReplicationJobRequestDataDisk `json:"DataDisk,omitempty" xml:"DataDisk,omitempty" type:"Repeated"`
	// The description of the migration task.
	//
	// The description must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It cannot start with `http://` or `https://`. It can contain digits, colons (:), underscores (_), and hyphens (-).
	//
	// example:
	//
	// This_is_a_migration_task
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The disk information.
	Disks *CreateReplicationJobRequestDisks `json:"Disks,omitempty" xml:"Disks,omitempty" type:"Struct"`
	// The time interval at which the incremental migration task runs. Unit: hours. Valid values: 1 to 168.
	//
	// This parameter is required when the RunOnce parameter is set to false.
	//
	// Default value: none.
	//
	// example:
	//
	// 12
	Frequency *int32 `json:"Frequency,omitempty" xml:"Frequency,omitempty"`
	// The name of the destination Alibaba Cloud image delivered by the migration task. The name of the destination image must meet the following requirements:
	//
	// - The image name must be unique within the same Alibaba Cloud region.
	//
	// - The name must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It cannot start with `http://` or `https://`. It can contain digits, colons (:), underscores (_), and hyphens (-).
	//
	// > During the execution of the migration task, if an image with the same name already exists in the current region, the system automatically appends the migration task ID (JobId) to the image name as a suffix. Example: ImageName_j-2zexxxxxxxxxxxxx.
	//
	// example:
	//
	// testAliCloudImageName
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The ID of the target instance.
	//
	// example:
	//
	// i-bp1f1dvfto1sigz5****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the instance RAM role.
	//
	// example:
	//
	// SMCAdmin
	InstanceRamRole *string `json:"InstanceRamRole,omitempty" xml:"InstanceRamRole,omitempty"`
	// The instance type of the intermediate instance.
	//
	// You can call the [DescribeInstanceTypes](https://help.aliyun.com/document_detail/25620.html) operation to query the instance types provided by ECS servers.
	//
	// - If you specify this parameter, the system uses this instance type to create the intermediate instance. If the inventory of this instance type is insufficient, the creation of the migration task fails.
	//
	// - If you do not specify this parameter, the system selects an instance type in a specific order to create the intermediate instance by default. For more information, see [What are the instance types of intermediate instances?](https://help.aliyun.com/document_detail/121707.html) in the SMC FAQ.
	//
	// example:
	//
	// ecs.c6.large
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The type of the migration task. Valid values:
	//
	// - 0: server migration.
	//
	// - 1: operating system migration.
	//
	// - 2: cross-zone migration.
	//
	// - 3: VMware agentless migration.
	//
	// - 8: scale-in migration.
	//
	// example:
	//
	// 0
	JobType *int32 `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The launch parameters. This parameter is required when TargetType is set to NewInstance.
	//
	// example:
	//
	// Sample parameter configuration: {     "regionId": "cn-hangzhou",     "zoneId": "cn-hangzhou-i",     "instanceType": "ecs.c5.large",     "diskCategory": "cloud_essd",     "diskPerformanceLevel": "PL0",     "diskEncrypted": true,     "vpcId": "vpc-xxx",     "vSwitchId": "vsw-xxx",     "securityGroupId": "sg-xxx",     "internetMaxBandwidthOut": 10,     "ipStrategy":"auto",     "autoStart": true }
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
	// 1
	LaunchTemplateVersion *string `json:"LaunchTemplateVersion,omitempty" xml:"LaunchTemplateVersion,omitempty"`
	// The license type. Valid values:
	//
	// - Empty value: no license.
	//
	// - BYOL: Bring Your Own License.
	//
	// For more information, see [SMC FAQ](https://help.aliyun.com/document_detail/121707.html).
	//
	// example:
	//
	// BYOL
	LicenseType *string `json:"LicenseType,omitempty" xml:"LicenseType,omitempty"`
	// The maximum number of images retained by default for the incremental migration task. Valid values: 1 to 10.
	//
	// This parameter is required when the RunOnce parameter is set to false.
	//
	// Default value: none.
	//
	// example:
	//
	// 10
	MaxNumberOfImageToKeep *int32 `json:"MaxNumberOfImageToKeep,omitempty" xml:"MaxNumberOfImageToKeep,omitempty"`
	// The name of the migration task. The name must meet the following requirements:
	//
	// - The task name must be unique.
	//
	// - The name must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It cannot start with `http://` or `https://`. It can contain digits, colons (:), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testMigrationTaskName
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The network mode for data transmission. Valid values:
	//
	// - 0: Internet transmission mode. In this mode, your source server must be able to access the Internet, and the migration data is transmitted over the Internet.
	//
	// - 2: Internal network transmission mode. If you select this mode, you must set the VSwitchId parameter. The VpcId parameter is optional because the service can query it internally through an API operation.
	//
	// Default value: 0.
	//
	// example:
	//
	// 0
	NetMode *int32 `json:"NetMode,omitempty" xml:"NetMode,omitempty"`
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the destination Alibaba Cloud region to which the migration source is migrated.
	//
	// For example, if you want to migrate the source server to Hangzhou, the corresponding Alibaba Cloud region ID is `cn-hangzhou`. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) operation to query the latest list of Alibaba Cloud regions.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The parameter information of the replication driver. The parameter information is in the JSON format and consists of fixed key-value pairs. Maximum length: 2,048 characters.
	//
	// A replication driver is a tool used to replicate data from the source server to the intermediate instance. Different replication drivers may support different parameters. The SMT replication driver currently supports the following parameters:
	//
	// - bandwidth_limit: the bandwidth limit for the transmission speed.
	//
	// - compress_level: the compression ratio for the transmission.
	//
	// - checksum: specifies whether to enable checksum verification.
	//
	// For the valid values of the replication driver, see the SourceServers.ReplicationDriver response parameter in [DescribeSourceServers](https://help.aliyun.com/document_detail/121818.html).
	//
	// example:
	//
	// {"bandwidth_limit":0,"compress_level":1,"checksum":true}
	ReplicationParameters *string `json:"ReplicationParameters,omitempty" xml:"ReplicationParameters,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmw3ty5y7****
	ResourceGroupId      *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// Specifies whether to create a one-time migration task or an incremental migration task. Valid values:
	//
	// - true: one-time migration task. After the task is created, it is executed only once. This is the default value.
	//
	// - false: incremental migration task. After the task is created, it is automatically executed on a periodic basis based on the value of the Frequency parameter. You can use an incremental migration task to synchronize incremental data from the source server to Alibaba Cloud without interrupting your business, and generate a full data image of the source server at the time the task runs.
	//
	// > You can specify this parameter only when you create a migration task. After the parameter is specified, it cannot be changed.
	//
	// example:
	//
	// true
	RunOnce *bool `json:"RunOnce,omitempty" xml:"RunOnce,omitempty"`
	// The execution time of the migration task. The value of this parameter must meet the following requirements:
	//
	// - The time must follow the ISO 8601 standard and use the UTC+0 time zone. The format is YYYY-MM-DDThh:mm:ssZ. For example, 2018-01-01T12:00:00Z specifies 20:00:00 on January 1, 2018 (UTC+8).
	//
	// - The time must be later than the current time and within 30 days.
	//
	// > If this parameter is left empty, SMC does not start the migration task. You must call the [StartReplicationJob](https://help.aliyun.com/document_detail/121823.html) operation to start the task.
	//
	// example:
	//
	// 2019-06-04T13:35:00Z
	ScheduledStartTime *string `json:"ScheduledStartTime,omitempty" xml:"ScheduledStartTime,omitempty"`
	// The ID of the migration source.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-bp1e2fsl57knvuug****
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The partition information of the system cloud disk.
	SystemDiskPart []*CreateReplicationJobRequestSystemDiskPart `json:"SystemDiskPart,omitempty" xml:"SystemDiskPart,omitempty" type:"Repeated"`
	// The size of the system cloud disk of the target ECS server. Unit: GiB. Valid values: 20 to 2048.
	//
	// > The value of this parameter must be greater than the actual used space of the system cloud disk on the migration source. For example, if the size of the source system cloud disk is 500 GiB and the actual used space is 100 GiB, the value of this parameter must be greater than 100 GiB.
	//
	// example:
	//
	// 80
	SystemDiskSize *int32 `json:"SystemDiskSize,omitempty" xml:"SystemDiskSize,omitempty"`
	// The list of tags.
	Tag []*CreateReplicationJobRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The type of the migration target delivered by the migration task. Valid values:
	//
	// - Image: After the migration succeeds, Server Migration Center (SMC) generates an Alibaba Cloud image for your migration source.
	//
	// - ContainerImage: After the migration succeeds, SMC generates a Docker container image for your migration source.
	//
	// - TargetInstance: After the migration succeeds, SMC migrates your migration source directly to the target instance. When you specify the value for this parameter, you must also specify the InstanceId parameter.
	//
	// example:
	//
	// Image
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	// The ID of the vSwitch in the specified VPC.
	//
	// This parameter is required when you migrate data over a VPC internal network.
	//
	// example:
	//
	// vsw-bp1ddbrxdlrcbim46****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The expiration time of the migration task. Valid values: 7 days to 90 days after the migration task is created.
	//
	// - The expiration time must follow the ISO 8601 standard and use the UTC+0 time zone. The format is YYYY-MM-DDThh:mm:ssZ. For example, 2018-01-01T12:00:00Z specifies 20:00:00 on January 1, 2018 (UTC+8).
	//
	// - If the expiration time is left empty, the task is valid indefinitely.
	//
	// - After a task expires, it is marked as Expired and retained for 7 days. The system automatically cleans up the task after 7 days.
	//
	// Default value: 30 days after the migration task is created. This indicates that the default validity period of the migration task is 30 days after creation.
	//
	// example:
	//
	// 2019-06-04T13:35:00Z
	ValidTime *string `json:"ValidTime,omitempty" xml:"ValidTime,omitempty"`
	// The ID of the virtual private cloud (VPC) that is configured with Express Connect or a VPN gateway.
	//
	// example:
	//
	// vpc-bp1vwnn14rqpyiczj****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateReplicationJobRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequest) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateReplicationJobRequest) GetContainerNamespace() *string {
	return s.ContainerNamespace
}

func (s *CreateReplicationJobRequest) GetContainerRepository() *string {
	return s.ContainerRepository
}

func (s *CreateReplicationJobRequest) GetContainerTag() *string {
	return s.ContainerTag
}

func (s *CreateReplicationJobRequest) GetDataDisk() []*CreateReplicationJobRequestDataDisk {
	return s.DataDisk
}

func (s *CreateReplicationJobRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateReplicationJobRequest) GetDisks() *CreateReplicationJobRequestDisks {
	return s.Disks
}

func (s *CreateReplicationJobRequest) GetFrequency() *int32 {
	return s.Frequency
}

func (s *CreateReplicationJobRequest) GetImageName() *string {
	return s.ImageName
}

func (s *CreateReplicationJobRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateReplicationJobRequest) GetInstanceRamRole() *string {
	return s.InstanceRamRole
}

func (s *CreateReplicationJobRequest) GetInstanceType() *string {
	return s.InstanceType
}

func (s *CreateReplicationJobRequest) GetJobType() *int32 {
	return s.JobType
}

func (s *CreateReplicationJobRequest) GetLaunchParameters() *string {
	return s.LaunchParameters
}

func (s *CreateReplicationJobRequest) GetLaunchTemplateId() *string {
	return s.LaunchTemplateId
}

func (s *CreateReplicationJobRequest) GetLaunchTemplateVersion() *string {
	return s.LaunchTemplateVersion
}

func (s *CreateReplicationJobRequest) GetLicenseType() *string {
	return s.LicenseType
}

func (s *CreateReplicationJobRequest) GetMaxNumberOfImageToKeep() *int32 {
	return s.MaxNumberOfImageToKeep
}

func (s *CreateReplicationJobRequest) GetName() *string {
	return s.Name
}

func (s *CreateReplicationJobRequest) GetNetMode() *int32 {
	return s.NetMode
}

func (s *CreateReplicationJobRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateReplicationJobRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateReplicationJobRequest) GetReplicationParameters() *string {
	return s.ReplicationParameters
}

func (s *CreateReplicationJobRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateReplicationJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateReplicationJobRequest) GetRunOnce() *bool {
	return s.RunOnce
}

func (s *CreateReplicationJobRequest) GetScheduledStartTime() *string {
	return s.ScheduledStartTime
}

func (s *CreateReplicationJobRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *CreateReplicationJobRequest) GetSystemDiskPart() []*CreateReplicationJobRequestSystemDiskPart {
	return s.SystemDiskPart
}

func (s *CreateReplicationJobRequest) GetSystemDiskSize() *int32 {
	return s.SystemDiskSize
}

func (s *CreateReplicationJobRequest) GetTag() []*CreateReplicationJobRequestTag {
	return s.Tag
}

func (s *CreateReplicationJobRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *CreateReplicationJobRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateReplicationJobRequest) GetValidTime() *string {
	return s.ValidTime
}

func (s *CreateReplicationJobRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateReplicationJobRequest) SetClientToken(v string) *CreateReplicationJobRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateReplicationJobRequest) SetContainerNamespace(v string) *CreateReplicationJobRequest {
	s.ContainerNamespace = &v
	return s
}

func (s *CreateReplicationJobRequest) SetContainerRepository(v string) *CreateReplicationJobRequest {
	s.ContainerRepository = &v
	return s
}

func (s *CreateReplicationJobRequest) SetContainerTag(v string) *CreateReplicationJobRequest {
	s.ContainerTag = &v
	return s
}

func (s *CreateReplicationJobRequest) SetDataDisk(v []*CreateReplicationJobRequestDataDisk) *CreateReplicationJobRequest {
	s.DataDisk = v
	return s
}

func (s *CreateReplicationJobRequest) SetDescription(v string) *CreateReplicationJobRequest {
	s.Description = &v
	return s
}

func (s *CreateReplicationJobRequest) SetDisks(v *CreateReplicationJobRequestDisks) *CreateReplicationJobRequest {
	s.Disks = v
	return s
}

func (s *CreateReplicationJobRequest) SetFrequency(v int32) *CreateReplicationJobRequest {
	s.Frequency = &v
	return s
}

func (s *CreateReplicationJobRequest) SetImageName(v string) *CreateReplicationJobRequest {
	s.ImageName = &v
	return s
}

func (s *CreateReplicationJobRequest) SetInstanceId(v string) *CreateReplicationJobRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateReplicationJobRequest) SetInstanceRamRole(v string) *CreateReplicationJobRequest {
	s.InstanceRamRole = &v
	return s
}

func (s *CreateReplicationJobRequest) SetInstanceType(v string) *CreateReplicationJobRequest {
	s.InstanceType = &v
	return s
}

func (s *CreateReplicationJobRequest) SetJobType(v int32) *CreateReplicationJobRequest {
	s.JobType = &v
	return s
}

func (s *CreateReplicationJobRequest) SetLaunchParameters(v string) *CreateReplicationJobRequest {
	s.LaunchParameters = &v
	return s
}

func (s *CreateReplicationJobRequest) SetLaunchTemplateId(v string) *CreateReplicationJobRequest {
	s.LaunchTemplateId = &v
	return s
}

func (s *CreateReplicationJobRequest) SetLaunchTemplateVersion(v string) *CreateReplicationJobRequest {
	s.LaunchTemplateVersion = &v
	return s
}

func (s *CreateReplicationJobRequest) SetLicenseType(v string) *CreateReplicationJobRequest {
	s.LicenseType = &v
	return s
}

func (s *CreateReplicationJobRequest) SetMaxNumberOfImageToKeep(v int32) *CreateReplicationJobRequest {
	s.MaxNumberOfImageToKeep = &v
	return s
}

func (s *CreateReplicationJobRequest) SetName(v string) *CreateReplicationJobRequest {
	s.Name = &v
	return s
}

func (s *CreateReplicationJobRequest) SetNetMode(v int32) *CreateReplicationJobRequest {
	s.NetMode = &v
	return s
}

func (s *CreateReplicationJobRequest) SetOwnerId(v int64) *CreateReplicationJobRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateReplicationJobRequest) SetRegionId(v string) *CreateReplicationJobRequest {
	s.RegionId = &v
	return s
}

func (s *CreateReplicationJobRequest) SetReplicationParameters(v string) *CreateReplicationJobRequest {
	s.ReplicationParameters = &v
	return s
}

func (s *CreateReplicationJobRequest) SetResourceGroupId(v string) *CreateReplicationJobRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateReplicationJobRequest) SetResourceOwnerAccount(v string) *CreateReplicationJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateReplicationJobRequest) SetRunOnce(v bool) *CreateReplicationJobRequest {
	s.RunOnce = &v
	return s
}

func (s *CreateReplicationJobRequest) SetScheduledStartTime(v string) *CreateReplicationJobRequest {
	s.ScheduledStartTime = &v
	return s
}

func (s *CreateReplicationJobRequest) SetSourceId(v string) *CreateReplicationJobRequest {
	s.SourceId = &v
	return s
}

func (s *CreateReplicationJobRequest) SetSystemDiskPart(v []*CreateReplicationJobRequestSystemDiskPart) *CreateReplicationJobRequest {
	s.SystemDiskPart = v
	return s
}

func (s *CreateReplicationJobRequest) SetSystemDiskSize(v int32) *CreateReplicationJobRequest {
	s.SystemDiskSize = &v
	return s
}

func (s *CreateReplicationJobRequest) SetTag(v []*CreateReplicationJobRequestTag) *CreateReplicationJobRequest {
	s.Tag = v
	return s
}

func (s *CreateReplicationJobRequest) SetTargetType(v string) *CreateReplicationJobRequest {
	s.TargetType = &v
	return s
}

func (s *CreateReplicationJobRequest) SetVSwitchId(v string) *CreateReplicationJobRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateReplicationJobRequest) SetValidTime(v string) *CreateReplicationJobRequest {
	s.ValidTime = &v
	return s
}

func (s *CreateReplicationJobRequest) SetVpcId(v string) *CreateReplicationJobRequest {
	s.VpcId = &v
	return s
}

func (s *CreateReplicationJobRequest) Validate() error {
	if s.DataDisk != nil {
		for _, item := range s.DataDisk {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Disks != nil {
		if err := s.Disks.Validate(); err != nil {
			return err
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

type CreateReplicationJobRequestDataDisk struct {
	// The sequence number of the data cloud disk of the target ECS server. The initial value is 1. Valid values: 1 to 16.
	//
	// > You can only create target data cloud disks for the data cloud disks that exist on the migration source.
	//
	// example:
	//
	// 1
	Index *int32 `json:"Index,omitempty" xml:"Index,omitempty"`
	// The list of partitions.
	Part []*CreateReplicationJobRequestDataDiskPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
	// The size of the data cloud disk of the target ECS server. Unit: GiB. Valid values: 20 to 32768.
	//
	// > The value of this parameter must be greater than the actual used space of the data cloud disk on the migration source. For example, if the size of the source data cloud disk is 500 GiB and the actual used space is 100 GiB, the value of this parameter must be greater than 100 GiB.
	//
	// example:
	//
	// 100
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s CreateReplicationJobRequestDataDisk) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestDataDisk) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestDataDisk) GetIndex() *int32 {
	return s.Index
}

func (s *CreateReplicationJobRequestDataDisk) GetPart() []*CreateReplicationJobRequestDataDiskPart {
	return s.Part
}

func (s *CreateReplicationJobRequestDataDisk) GetSize() *int32 {
	return s.Size
}

func (s *CreateReplicationJobRequestDataDisk) SetIndex(v int32) *CreateReplicationJobRequestDataDisk {
	s.Index = &v
	return s
}

func (s *CreateReplicationJobRequestDataDisk) SetPart(v []*CreateReplicationJobRequestDataDiskPart) *CreateReplicationJobRequestDataDisk {
	s.Part = v
	return s
}

func (s *CreateReplicationJobRequestDataDisk) SetSize(v int32) *CreateReplicationJobRequestDataDisk {
	s.Size = &v
	return s
}

func (s *CreateReplicationJobRequestDataDisk) Validate() error {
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

type CreateReplicationJobRequestDataDiskPart struct {
	// Specifies whether to enable block replication for partition N on data cloud disk N. Valid values:
	//
	// - true
	//
	// - false
	//
	// Default value: true.
	//
	// example:
	//
	// true
	Block *bool `json:"Block,omitempty" xml:"Block,omitempty"`
	// The device identifier of partition N on destination data cloud disk N. For the actual value of N, refer to the partition device identifier of the migration source.
	//
	// > When DataDisk.N.Part.N.SizeBytes is not empty, this parameter cannot be empty.
	//
	// example:
	//
	// 0_1
	Device *string `json:"Device,omitempty" xml:"Device,omitempty"`
	// The size of partition N on destination data cloud disk N. Unit: bytes. Default value: the size of the source data cloud disk partition.
	//
	// > - The size of a partition cannot exceed the size of the data cloud disk, and the sum of the sizes of all partitions on the same data cloud disk cannot exceed the size of the data cloud disk.
	//
	// - When DataDisk.N.Part.N.Device is not empty, this parameter cannot be empty.
	//
	// example:
	//
	// 254803968
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s CreateReplicationJobRequestDataDiskPart) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestDataDiskPart) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestDataDiskPart) GetBlock() *bool {
	return s.Block
}

func (s *CreateReplicationJobRequestDataDiskPart) GetDevice() *string {
	return s.Device
}

func (s *CreateReplicationJobRequestDataDiskPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateReplicationJobRequestDataDiskPart) SetBlock(v bool) *CreateReplicationJobRequestDataDiskPart {
	s.Block = &v
	return s
}

func (s *CreateReplicationJobRequestDataDiskPart) SetDevice(v string) *CreateReplicationJobRequestDataDiskPart {
	s.Device = &v
	return s
}

func (s *CreateReplicationJobRequestDataDiskPart) SetSizeBytes(v int64) *CreateReplicationJobRequestDataDiskPart {
	s.SizeBytes = &v
	return s
}

func (s *CreateReplicationJobRequestDataDiskPart) Validate() error {
	return dara.Validate(s)
}

type CreateReplicationJobRequestDisks struct {
	// The partition information of the data cloud disk.
	Data []*CreateReplicationJobRequestDisksData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The system cloud disk information.
	System *CreateReplicationJobRequestDisksSystem `json:"System,omitempty" xml:"System,omitempty" type:"Struct"`
}

func (s CreateReplicationJobRequestDisks) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestDisks) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestDisks) GetData() []*CreateReplicationJobRequestDisksData {
	return s.Data
}

func (s *CreateReplicationJobRequestDisks) GetSystem() *CreateReplicationJobRequestDisksSystem {
	return s.System
}

func (s *CreateReplicationJobRequestDisks) SetData(v []*CreateReplicationJobRequestDisksData) *CreateReplicationJobRequestDisks {
	s.Data = v
	return s
}

func (s *CreateReplicationJobRequestDisks) SetSystem(v *CreateReplicationJobRequestDisksSystem) *CreateReplicationJobRequestDisks {
	s.System = v
	return s
}

func (s *CreateReplicationJobRequestDisks) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.System != nil {
		if err := s.System.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateReplicationJobRequestDisksData struct {
	// The ID of the data cloud disk.
	//
	// example:
	//
	// d-2ze8hyowhdgd6ou2m5z6
	DiskId *string `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	// Specifies whether to use LVM for the data cloud disk. Valid values:
	//
	// - true: uses LVM.
	//
	// - false: does not use LVM.
	LVM *bool `json:"LVM,omitempty" xml:"LVM,omitempty"`
	// The partition information of the data cloud disk.
	Part []*CreateReplicationJobRequestDisksDataPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
	// The size of the data cloud disk on the migration source. Unit: GiB.
	//
	// example:
	//
	// 80
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s CreateReplicationJobRequestDisksData) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestDisksData) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestDisksData) GetDiskId() *string {
	return s.DiskId
}

func (s *CreateReplicationJobRequestDisksData) GetLVM() *bool {
	return s.LVM
}

func (s *CreateReplicationJobRequestDisksData) GetPart() []*CreateReplicationJobRequestDisksDataPart {
	return s.Part
}

func (s *CreateReplicationJobRequestDisksData) GetSize() *int32 {
	return s.Size
}

func (s *CreateReplicationJobRequestDisksData) SetDiskId(v string) *CreateReplicationJobRequestDisksData {
	s.DiskId = &v
	return s
}

func (s *CreateReplicationJobRequestDisksData) SetLVM(v bool) *CreateReplicationJobRequestDisksData {
	s.LVM = &v
	return s
}

func (s *CreateReplicationJobRequestDisksData) SetPart(v []*CreateReplicationJobRequestDisksDataPart) *CreateReplicationJobRequestDisksData {
	s.Part = v
	return s
}

func (s *CreateReplicationJobRequestDisksData) SetSize(v int32) *CreateReplicationJobRequestDisksData {
	s.Size = &v
	return s
}

func (s *CreateReplicationJobRequestDisksData) Validate() error {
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

type CreateReplicationJobRequestDisksDataPart struct {
	// Specifies whether to enable block replication for the data cloud disk partition. Valid values:
	//
	// - true: enables block replication for the data cloud disk partition.
	//
	// - false: disables block replication for the data cloud disk partition.
	//
	// example:
	//
	// true
	Block *bool `json:"Block,omitempty" xml:"Block,omitempty"`
	// The path of the data cloud disk partition.
	//
	// example:
	//
	// /home/date
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The size of the data cloud disk partition. Unit: bytes.
	//
	// example:
	//
	// 21474836480
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s CreateReplicationJobRequestDisksDataPart) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestDisksDataPart) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestDisksDataPart) GetBlock() *bool {
	return s.Block
}

func (s *CreateReplicationJobRequestDisksDataPart) GetPath() *string {
	return s.Path
}

func (s *CreateReplicationJobRequestDisksDataPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateReplicationJobRequestDisksDataPart) SetBlock(v bool) *CreateReplicationJobRequestDisksDataPart {
	s.Block = &v
	return s
}

func (s *CreateReplicationJobRequestDisksDataPart) SetPath(v string) *CreateReplicationJobRequestDisksDataPart {
	s.Path = &v
	return s
}

func (s *CreateReplicationJobRequestDisksDataPart) SetSizeBytes(v int64) *CreateReplicationJobRequestDisksDataPart {
	s.SizeBytes = &v
	return s
}

func (s *CreateReplicationJobRequestDisksDataPart) Validate() error {
	return dara.Validate(s)
}

type CreateReplicationJobRequestDisksSystem struct {
	// Specifies whether to use Logical Volume Manager (LVM). Valid values:
	//
	// - true: uses LVM.
	//
	// - false: does not use LVM.
	//
	// LVM is not supported in the following scenarios:
	//
	//   - The migration source runs a Windows operating system.
	//
	//   - The system cloud disk does not have a boot partition.
	//
	// If LVM is enabled, this feature does not take effect in the following scenarios:
	//
	//   - The migration source does not support lvm2 or the lvm2 package is not installed.
	//
	//   - The migration source runs a Debian operating system with a kernel version of 3.x or earlier, and a disk mounted with the XFS file system.
	//
	// example:
	//
	// true
	LVM *bool `json:"LVM,omitempty" xml:"LVM,omitempty"`
	// The partition information of the system cloud disk.
	Part []*CreateReplicationJobRequestDisksSystemPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
	// The size of the system cloud disk on the migration source. Unit: GiB. Valid values: 20 to 32768.
	//
	// > The value of this parameter must be greater than the actual used space of the system cloud disk on the source server. For example, if the size of the source system cloud disk is 500 GiB and the actual used space is 100 GiB, the value of this parameter must be greater than 100 GiB.
	//
	// example:
	//
	// 100
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s CreateReplicationJobRequestDisksSystem) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestDisksSystem) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestDisksSystem) GetLVM() *bool {
	return s.LVM
}

func (s *CreateReplicationJobRequestDisksSystem) GetPart() []*CreateReplicationJobRequestDisksSystemPart {
	return s.Part
}

func (s *CreateReplicationJobRequestDisksSystem) GetSize() *int32 {
	return s.Size
}

func (s *CreateReplicationJobRequestDisksSystem) SetLVM(v bool) *CreateReplicationJobRequestDisksSystem {
	s.LVM = &v
	return s
}

func (s *CreateReplicationJobRequestDisksSystem) SetPart(v []*CreateReplicationJobRequestDisksSystemPart) *CreateReplicationJobRequestDisksSystem {
	s.Part = v
	return s
}

func (s *CreateReplicationJobRequestDisksSystem) SetSize(v int32) *CreateReplicationJobRequestDisksSystem {
	s.Size = &v
	return s
}

func (s *CreateReplicationJobRequestDisksSystem) Validate() error {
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

type CreateReplicationJobRequestDisksSystemPart struct {
	// Specifies whether to enable block replication for the system cloud disk partition.
	//
	// example:
	//
	// true
	Block *bool `json:"Block,omitempty" xml:"Block,omitempty"`
	// The path of the system cloud disk partition.
	//
	// example:
	//
	// /boot
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The size of the system cloud disk partition. Unit: bytes.
	//
	// example:
	//
	// 254803968
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s CreateReplicationJobRequestDisksSystemPart) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestDisksSystemPart) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestDisksSystemPart) GetBlock() *bool {
	return s.Block
}

func (s *CreateReplicationJobRequestDisksSystemPart) GetPath() *string {
	return s.Path
}

func (s *CreateReplicationJobRequestDisksSystemPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateReplicationJobRequestDisksSystemPart) SetBlock(v bool) *CreateReplicationJobRequestDisksSystemPart {
	s.Block = &v
	return s
}

func (s *CreateReplicationJobRequestDisksSystemPart) SetPath(v string) *CreateReplicationJobRequestDisksSystemPart {
	s.Path = &v
	return s
}

func (s *CreateReplicationJobRequestDisksSystemPart) SetSizeBytes(v int64) *CreateReplicationJobRequestDisksSystemPart {
	s.SizeBytes = &v
	return s
}

func (s *CreateReplicationJobRequestDisksSystemPart) Validate() error {
	return dara.Validate(s)
}

type CreateReplicationJobRequestSystemDiskPart struct {
	// Specifies whether to enable block replication for system cloud disk partition N. Valid values:
	//
	// - true
	//
	// - false
	//
	// Default value: true.
	//
	// example:
	//
	// true
	Block *bool `json:"Block,omitempty" xml:"Block,omitempty"`
	// The device identifier of destination system cloud disk partition N. For the actual value of N, refer to the partition device identifier of the migration source.
	//
	// > When SystemDiskPart.N.SizeBytes is not empty, this parameter cannot be empty.
	//
	// example:
	//
	// 0_1
	Device *string `json:"Device,omitempty" xml:"Device,omitempty"`
	// The size of system cloud disk partition N. Unit: bytes. Default value: the size of the source system cloud disk partition.
	//
	// > - The size of a partition cannot exceed the size of the system cloud disk, and the sum of the sizes of all partitions on the system cloud disk cannot exceed the size of the system cloud disk.
	//
	// - When SystemDiskPart.N.Device is not empty, this parameter cannot be empty.
	//
	// example:
	//
	// 254803968
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s CreateReplicationJobRequestSystemDiskPart) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestSystemDiskPart) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestSystemDiskPart) GetBlock() *bool {
	return s.Block
}

func (s *CreateReplicationJobRequestSystemDiskPart) GetDevice() *string {
	return s.Device
}

func (s *CreateReplicationJobRequestSystemDiskPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateReplicationJobRequestSystemDiskPart) SetBlock(v bool) *CreateReplicationJobRequestSystemDiskPart {
	s.Block = &v
	return s
}

func (s *CreateReplicationJobRequestSystemDiskPart) SetDevice(v string) *CreateReplicationJobRequestSystemDiskPart {
	s.Device = &v
	return s
}

func (s *CreateReplicationJobRequestSystemDiskPart) SetSizeBytes(v int64) *CreateReplicationJobRequestSystemDiskPart {
	s.SizeBytes = &v
	return s
}

func (s *CreateReplicationJobRequestSystemDiskPart) Validate() error {
	return dara.Validate(s)
}

type CreateReplicationJobRequestTag struct {
	// The tag key of the migration task. Valid values of N: 1 to 20.
	//
	// Once specified, this value cannot be an empty string. It can be up to 128 characters in length and cannot start with `aliyun`, `acs:`, `http://`, or `https://`.
	//
	// example:
	//
	// TestKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the migration task. Valid values of N: 1 to 20.
	//
	// Once specified, this value can be an empty string. It can be up to 128 characters in length and cannot start with `aliyun`, `acs:`, `http://`, or `https://`.
	//
	// example:
	//
	// TestValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateReplicationJobRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateReplicationJobRequestTag) GoString() string {
	return s.String()
}

func (s *CreateReplicationJobRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateReplicationJobRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateReplicationJobRequestTag) SetKey(v string) *CreateReplicationJobRequestTag {
	s.Key = &v
	return s
}

func (s *CreateReplicationJobRequestTag) SetValue(v string) *CreateReplicationJobRequestTag {
	s.Value = &v
	return s
}

func (s *CreateReplicationJobRequestTag) Validate() error {
	return dara.Validate(s)
}
