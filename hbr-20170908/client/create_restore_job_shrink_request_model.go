// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRestoreJobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCrossAccountRoleName(v string) *CreateRestoreJobShrinkRequest
	GetCrossAccountRoleName() *string
	SetCrossAccountType(v string) *CreateRestoreJobShrinkRequest
	GetCrossAccountType() *string
	SetCrossAccountUserId(v int64) *CreateRestoreJobShrinkRequest
	GetCrossAccountUserId() *int64
	SetEdition(v string) *CreateRestoreJobShrinkRequest
	GetEdition() *string
	SetExclude(v string) *CreateRestoreJobShrinkRequest
	GetExclude() *string
	SetFailbackDetailShrink(v string) *CreateRestoreJobShrinkRequest
	GetFailbackDetailShrink() *string
	SetInclude(v string) *CreateRestoreJobShrinkRequest
	GetInclude() *string
	SetInitiatedByAck(v bool) *CreateRestoreJobShrinkRequest
	GetInitiatedByAck() *bool
	SetOptions(v string) *CreateRestoreJobShrinkRequest
	GetOptions() *string
	SetOtsDetailShrink(v string) *CreateRestoreJobShrinkRequest
	GetOtsDetailShrink() *string
	SetRestoreType(v string) *CreateRestoreJobShrinkRequest
	GetRestoreType() *string
	SetSnapshotHash(v string) *CreateRestoreJobShrinkRequest
	GetSnapshotHash() *string
	SetSnapshotId(v string) *CreateRestoreJobShrinkRequest
	GetSnapshotId() *string
	SetSourceType(v string) *CreateRestoreJobShrinkRequest
	GetSourceType() *string
	SetTargetBucket(v string) *CreateRestoreJobShrinkRequest
	GetTargetBucket() *string
	SetTargetContainer(v string) *CreateRestoreJobShrinkRequest
	GetTargetContainer() *string
	SetTargetContainerClusterId(v string) *CreateRestoreJobShrinkRequest
	GetTargetContainerClusterId() *string
	SetTargetCreateTime(v int64) *CreateRestoreJobShrinkRequest
	GetTargetCreateTime() *int64
	SetTargetFileSystemId(v string) *CreateRestoreJobShrinkRequest
	GetTargetFileSystemId() *string
	SetTargetInstanceId(v string) *CreateRestoreJobShrinkRequest
	GetTargetInstanceId() *string
	SetTargetInstanceName(v string) *CreateRestoreJobShrinkRequest
	GetTargetInstanceName() *string
	SetTargetPath(v string) *CreateRestoreJobShrinkRequest
	GetTargetPath() *string
	SetTargetPrefix(v string) *CreateRestoreJobShrinkRequest
	GetTargetPrefix() *string
	SetTargetTableName(v string) *CreateRestoreJobShrinkRequest
	GetTargetTableName() *string
	SetTargetTime(v int64) *CreateRestoreJobShrinkRequest
	GetTargetTime() *int64
	SetUdmDetailShrink(v string) *CreateRestoreJobShrinkRequest
	GetUdmDetailShrink() *string
	SetUdmRegionId(v string) *CreateRestoreJobShrinkRequest
	GetUdmRegionId() *string
	SetVaultId(v string) *CreateRestoreJobShrinkRequest
	GetVaultId() *string
}

type CreateRestoreJobShrinkRequest struct {
	// The name of the RAM role created in the original account for the cross-account backup managed by the current account.
	//
	// example:
	//
	// BackupRole
	CrossAccountRoleName *string `json:"CrossAccountRoleName,omitempty" xml:"CrossAccountRoleName,omitempty"`
	// The cross-account backup type. Valid values:
	//
	// - SELF_ACCOUNT: current account backup
	//
	// - CROSS_ACCOUNT: cross-account backup
	//
	// example:
	//
	// SELF_ACCOUNT
	CrossAccountType *string `json:"CrossAccountType,omitempty" xml:"CrossAccountType,omitempty"`
	// The ID of the original account for the cross-account backup managed by the current account.
	//
	// example:
	//
	// 158975xxxxx4625
	CrossAccountUserId *int64 `json:"CrossAccountUserId,omitempty" xml:"CrossAccountUserId,omitempty"`
	// The edition of Cloud Backup. Valid values:
	//
	// - **STANDARD**: Standard Edition. This is the default value.
	//
	// - **BASIC**: Basic Edition. Only ECS File Backup Essential Edition is supported.
	//
	// example:
	//
	// STANDARD
	Edition *string `json:"Edition,omitempty" xml:"Edition,omitempty"`
	// The paths to exclude from the restoration. All files in the specified paths are not restored. The value can be up to 255 characters in length.
	//
	// example:
	//
	// ["/var", "/proc"]
	Exclude *string `json:"Exclude,omitempty" xml:"Exclude,omitempty"`
	// The details of the restoration to the on-premises environment.
	FailbackDetailShrink *string `json:"FailbackDetail,omitempty" xml:"FailbackDetail,omitempty"`
	// The paths to restore. All files in the specified paths are restored. The value can be up to 255 characters in length.
	//
	// example:
	//
	// ["/home/alice/*.pdf", "/home/bob/*.txt"]
	Include *string `json:"Include,omitempty" xml:"Include,omitempty"`
	// Specifies whether the service invocation is invoked by Container Service. Default value: false.
	//
	// example:
	//
	// false
	InitiatedByAck *bool `json:"InitiatedByAck,omitempty" xml:"InitiatedByAck,omitempty"`
	// The parameters of the restore job.
	//
	// example:
	//
	// {\"includes\":[],\"excludes\":[],\"conflictPolicy\":\"OVERWRITE_EXISTING\"}
	Options *string `json:"Options,omitempty" xml:"Options,omitempty"`
	// The details of the Tablestore instance.
	OtsDetailShrink *string `json:"OtsDetail,omitempty" xml:"OtsDetail,omitempty"`
	// The data source type of the restore destination. Valid values:
	//
	//   - **ECS_FILE**: Restores data to ECS files.
	//
	//   - **OSS**: Restores data to Alibaba Cloud OSS.
	//
	//   - **NAS**: Restores data to Alibaba Cloud NAS.
	//
	//   - **COMMON_FILE_SYSTEM**: Restores data to CPFS.
	//
	//   - **OTS_TABLE**: Restores data to Alibaba Cloud Tablestore.
	//
	//   - **UDM_ECS_ROLLBACK**: Restores data to an entire Alibaba Cloud ECS instance.
	//
	//   - **CPFS**: Restores data to CPFS (agentless).
	//
	// This parameter is required.
	//
	// example:
	//
	// ECS_FILE
	RestoreType *string `json:"RestoreType,omitempty" xml:"RestoreType,omitempty"`
	// The hash value of the backup snapshot.
	//
	// example:
	//
	// f2fe...
	SnapshotHash *string `json:"SnapshotHash,omitempty" xml:"SnapshotHash,omitempty"`
	// The ID of the backup snapshot.
	//
	// example:
	//
	// s-********************
	SnapshotId *string `json:"SnapshotId,omitempty" xml:"SnapshotId,omitempty"`
	// The data source type. Valid values:
	//
	//   - **ECS_FILE**: Restores ECS files.
	//
	//   - **OSS**: Restores data from Alibaba Cloud OSS.
	//
	//   - **NAS**: Restores data from Alibaba Cloud NAS.
	//
	//   - **COMMON_FILE_SYSTEM**: Restores data from CPFS with agent-based backup.
	//
	//   - **OTS_TABLE**: Restores data from Alibaba Cloud Tablestore.
	//
	//   - **UDM_ECS**: Restores data from an entire Alibaba Cloud ECS instance.
	//
	//   - **CPFS**: Restores data from CPFS with agentless backup.
	//
	// This parameter is required.
	//
	// example:
	//
	// ECS_FILE
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The name of the OSS bucket at the restore destination. This parameter is valid only when **RestoreType*	- is set to **OSS**.
	//
	// example:
	//
	// hbr-backup-oss
	TargetBucket *string `json:"TargetBucket,omitempty" xml:"TargetBucket,omitempty"`
	// The details of the destination container for the restoration.
	//
	// example:
	//
	// {\"host\":\"k8s-node1\",\"hostPrefix\":\"/var/lib/kubelet/pods/4acb31fe-8577-40ff-bc8c-eccabd835f73/volumes/kubernetes.io~csi/pvc-b050b00e-ef17-4792-aab1-1642355cf1f4/mount\",\"pvPath\":\"/\"}
	TargetContainer *string `json:"TargetContainer,omitempty" xml:"TargetContainer,omitempty"`
	// The ID of the destination container cluster for the restoration.
	//
	// example:
	//
	// cc-000amjsc7o1h9506oob7
	TargetContainerClusterId *string `json:"TargetContainerClusterId,omitempty" xml:"TargetContainerClusterId,omitempty"`
	// The creation time of the file system at the restore destination. This parameter is valid only when **RestoreType*	- is set to **NAS**. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1554347313
	TargetCreateTime *int64 `json:"TargetCreateTime,omitempty" xml:"TargetCreateTime,omitempty"`
	// The ID of the file system at the restore destination. This parameter is valid only when **RestoreType*	- is set to **NAS*	- or **CPFS**.
	//
	// example:
	//
	// 005494
	TargetFileSystemId *string `json:"TargetFileSystemId,omitempty" xml:"TargetFileSystemId,omitempty"`
	// The instance ID of the ECS instance at the recover destination. This parameter is valid only when **RestoreType*	- is set to **ECS_FILE**.
	//
	// example:
	//
	// i-*********************
	TargetInstanceId *string `json:"TargetInstanceId,omitempty" xml:"TargetInstanceId,omitempty"`
	// The name of the destination Tablestore instance for the restoration.
	//
	// example:
	//
	// instancename
	TargetInstanceName *string `json:"TargetInstanceName,omitempty" xml:"TargetInstanceName,omitempty"`
	// The file path at the restore destination. This parameter is valid only when **RestoreType*	- is set to **ECS_FILE**.
	//
	// example:
	//
	// C:\
	TargetPath *string `json:"TargetPath,omitempty" xml:"TargetPath,omitempty"`
	// The object prefix at the restore destination. This parameter is valid only when **RestoreType*	- is set to **OSS**.
	//
	// example:
	//
	// hbr
	TargetPrefix *string `json:"TargetPrefix,omitempty" xml:"TargetPrefix,omitempty"`
	// The name of the destination Tablestore table for the restoration.
	//
	// example:
	//
	// tablename
	TargetTableName *string `json:"TargetTableName,omitempty" xml:"TargetTableName,omitempty"`
	// The point in time to which Tablestore data is restored. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1642496881
	TargetTime *int64 `json:"TargetTime,omitempty" xml:"TargetTime,omitempty"`
	// The details of the full-copy backup. This parameter is valid only when SourceType is set to UDM_ECS. The value is a JSON string. The details to be passed vary based on the value of RestoreType:
	//
	// - **UDM_ECS_DISK**: ECS cloud disk cloning.
	//
	//   - **targetInstanceId**: string. Required. Instance ID of the destination ECS instance to which the cloned cloud disk is to be mounted.
	//
	//   - **diskCategory**: string. Required. The type of the destination cloud disk.
	//
	//   - **diskPerformanceLevel**: string. The performance level of the cloud disk. This parameter is valid when diskCategory is set to essd. Valid values: PL0, PL1, PL2, and PL3. Default value: PL1.
	//
	// - **UDM_ECS_DISK_ROLLBACK**: ECS cloud disk restoration.
	//
	//   - **sourceInstanceId**: string. Required. Instance ID of the source ECS instance.
	//
	//   - **foreceRestore**: bool. Default value: false. Specifies whether to force the restoration. If foreceRestore is set to true and the backed-up cloud disk has been unmounted from the original ECS instance or mounted to a new ECS instance, the restore job still restores the cloud disk. Proceed with caution.
	//
	//   - **bootAfterRestore**: bool. Default value: false. Specifies whether to start the ECS instance after the restoration.
	//
	// - **UDM_ECS**: Entire ECS instance cloning.
	//
	//   - **bootAfterRestore**: bool. Default value: false. Specifies whether to start the ECS instance after the restoration.
	//
	//   - **diskCategory**: string. Required. The type of the destination cloud disk.
	//
	//   - **diskPerformanceLevel**: string. The performance level of the cloud disk. This parameter is valid when diskCategory is set to essd. Valid values: PL0, PL1, PL2, and PL3. Default value: PL1.
	//
	//   - **instanceType**: string. Required. The instance type of the destination ECS instance.
	//
	//   - **restoredNetwork**: string. Required. The vSwitch ID of the destination ECS instance.
	//
	//   - **securityGroup**: string. Required. The security group ID of the destination ECS instance.
	//
	//   - **restoredName**: string. Required. The name of the destination ECS instance.
	//
	//   - **restoredHostName**: string. Required. The hostname of the destination ECS instance.
	//
	//   - **allocatePublicIp**: bool. Default value: false. Specifies whether to assign a public IP address to the destination ECS instance.
	//
	//   - **privateIpAddress**: string. The internal IP address of the destination ECS instance. If this parameter is not specified, an IP address is randomly assigned by using DHCP.
	//
	// - **UDM_ECS_ROLLBACK**: Entire ECS instance restoration.
	//
	//   - **sourceInstanceId**: string. Required. Instance ID of the source ECS instance.
	//
	//   - **forceRestore**: bool. Default value: false. Specifies whether to force the restoration. If forceRestore is set to true and the backed-up cloud disk has been unmounted from the original ECS instance or mounted to a new ECS instance, the restore job still restores the cloud disk. Proceed with caution.
	//
	//   - **bootAfterRestore**: bool. Default value: false. Specifies whether to start the ECS instance after the restoration.
	//
	// example:
	//
	// {"sourceInstanceId":"i-uf62te6pm3iwsyxyz66q","bootAfterRestore":false}
	UdmDetailShrink *string `json:"UdmDetail,omitempty" xml:"UdmDetail,omitempty"`
	// The destination region for the restoration. This parameter is valid only when **SourceType*	- is set to **UDM_ECS**.
	//
	// example:
	//
	// cn-shanghai
	UdmRegionId *string `json:"UdmRegionId,omitempty" xml:"UdmRegionId,omitempty"`
	// The ID of the backup vault to which the backup snapshot belongs.
	//
	// example:
	//
	// v-*********************
	VaultId *string `json:"VaultId,omitempty" xml:"VaultId,omitempty"`
}

func (s CreateRestoreJobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRestoreJobShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateRestoreJobShrinkRequest) GetCrossAccountRoleName() *string {
	return s.CrossAccountRoleName
}

func (s *CreateRestoreJobShrinkRequest) GetCrossAccountType() *string {
	return s.CrossAccountType
}

func (s *CreateRestoreJobShrinkRequest) GetCrossAccountUserId() *int64 {
	return s.CrossAccountUserId
}

func (s *CreateRestoreJobShrinkRequest) GetEdition() *string {
	return s.Edition
}

func (s *CreateRestoreJobShrinkRequest) GetExclude() *string {
	return s.Exclude
}

func (s *CreateRestoreJobShrinkRequest) GetFailbackDetailShrink() *string {
	return s.FailbackDetailShrink
}

func (s *CreateRestoreJobShrinkRequest) GetInclude() *string {
	return s.Include
}

func (s *CreateRestoreJobShrinkRequest) GetInitiatedByAck() *bool {
	return s.InitiatedByAck
}

func (s *CreateRestoreJobShrinkRequest) GetOptions() *string {
	return s.Options
}

func (s *CreateRestoreJobShrinkRequest) GetOtsDetailShrink() *string {
	return s.OtsDetailShrink
}

func (s *CreateRestoreJobShrinkRequest) GetRestoreType() *string {
	return s.RestoreType
}

func (s *CreateRestoreJobShrinkRequest) GetSnapshotHash() *string {
	return s.SnapshotHash
}

func (s *CreateRestoreJobShrinkRequest) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *CreateRestoreJobShrinkRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateRestoreJobShrinkRequest) GetTargetBucket() *string {
	return s.TargetBucket
}

func (s *CreateRestoreJobShrinkRequest) GetTargetContainer() *string {
	return s.TargetContainer
}

func (s *CreateRestoreJobShrinkRequest) GetTargetContainerClusterId() *string {
	return s.TargetContainerClusterId
}

func (s *CreateRestoreJobShrinkRequest) GetTargetCreateTime() *int64 {
	return s.TargetCreateTime
}

func (s *CreateRestoreJobShrinkRequest) GetTargetFileSystemId() *string {
	return s.TargetFileSystemId
}

func (s *CreateRestoreJobShrinkRequest) GetTargetInstanceId() *string {
	return s.TargetInstanceId
}

func (s *CreateRestoreJobShrinkRequest) GetTargetInstanceName() *string {
	return s.TargetInstanceName
}

func (s *CreateRestoreJobShrinkRequest) GetTargetPath() *string {
	return s.TargetPath
}

func (s *CreateRestoreJobShrinkRequest) GetTargetPrefix() *string {
	return s.TargetPrefix
}

func (s *CreateRestoreJobShrinkRequest) GetTargetTableName() *string {
	return s.TargetTableName
}

func (s *CreateRestoreJobShrinkRequest) GetTargetTime() *int64 {
	return s.TargetTime
}

func (s *CreateRestoreJobShrinkRequest) GetUdmDetailShrink() *string {
	return s.UdmDetailShrink
}

func (s *CreateRestoreJobShrinkRequest) GetUdmRegionId() *string {
	return s.UdmRegionId
}

func (s *CreateRestoreJobShrinkRequest) GetVaultId() *string {
	return s.VaultId
}

func (s *CreateRestoreJobShrinkRequest) SetCrossAccountRoleName(v string) *CreateRestoreJobShrinkRequest {
	s.CrossAccountRoleName = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetCrossAccountType(v string) *CreateRestoreJobShrinkRequest {
	s.CrossAccountType = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetCrossAccountUserId(v int64) *CreateRestoreJobShrinkRequest {
	s.CrossAccountUserId = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetEdition(v string) *CreateRestoreJobShrinkRequest {
	s.Edition = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetExclude(v string) *CreateRestoreJobShrinkRequest {
	s.Exclude = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetFailbackDetailShrink(v string) *CreateRestoreJobShrinkRequest {
	s.FailbackDetailShrink = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetInclude(v string) *CreateRestoreJobShrinkRequest {
	s.Include = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetInitiatedByAck(v bool) *CreateRestoreJobShrinkRequest {
	s.InitiatedByAck = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetOptions(v string) *CreateRestoreJobShrinkRequest {
	s.Options = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetOtsDetailShrink(v string) *CreateRestoreJobShrinkRequest {
	s.OtsDetailShrink = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetRestoreType(v string) *CreateRestoreJobShrinkRequest {
	s.RestoreType = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetSnapshotHash(v string) *CreateRestoreJobShrinkRequest {
	s.SnapshotHash = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetSnapshotId(v string) *CreateRestoreJobShrinkRequest {
	s.SnapshotId = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetSourceType(v string) *CreateRestoreJobShrinkRequest {
	s.SourceType = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetBucket(v string) *CreateRestoreJobShrinkRequest {
	s.TargetBucket = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetContainer(v string) *CreateRestoreJobShrinkRequest {
	s.TargetContainer = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetContainerClusterId(v string) *CreateRestoreJobShrinkRequest {
	s.TargetContainerClusterId = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetCreateTime(v int64) *CreateRestoreJobShrinkRequest {
	s.TargetCreateTime = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetFileSystemId(v string) *CreateRestoreJobShrinkRequest {
	s.TargetFileSystemId = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetInstanceId(v string) *CreateRestoreJobShrinkRequest {
	s.TargetInstanceId = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetInstanceName(v string) *CreateRestoreJobShrinkRequest {
	s.TargetInstanceName = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetPath(v string) *CreateRestoreJobShrinkRequest {
	s.TargetPath = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetPrefix(v string) *CreateRestoreJobShrinkRequest {
	s.TargetPrefix = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetTableName(v string) *CreateRestoreJobShrinkRequest {
	s.TargetTableName = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetTargetTime(v int64) *CreateRestoreJobShrinkRequest {
	s.TargetTime = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetUdmDetailShrink(v string) *CreateRestoreJobShrinkRequest {
	s.UdmDetailShrink = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetUdmRegionId(v string) *CreateRestoreJobShrinkRequest {
	s.UdmRegionId = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) SetVaultId(v string) *CreateRestoreJobShrinkRequest {
	s.VaultId = &v
	return s
}

func (s *CreateRestoreJobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
