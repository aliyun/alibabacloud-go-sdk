// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRestoreJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCrossAccountRoleName(v string) *CreateRestoreJobRequest
	GetCrossAccountRoleName() *string
	SetCrossAccountType(v string) *CreateRestoreJobRequest
	GetCrossAccountType() *string
	SetCrossAccountUserId(v int64) *CreateRestoreJobRequest
	GetCrossAccountUserId() *int64
	SetEdition(v string) *CreateRestoreJobRequest
	GetEdition() *string
	SetExclude(v string) *CreateRestoreJobRequest
	GetExclude() *string
	SetFailbackDetail(v map[string]interface{}) *CreateRestoreJobRequest
	GetFailbackDetail() map[string]interface{}
	SetInclude(v string) *CreateRestoreJobRequest
	GetInclude() *string
	SetInitiatedByAck(v bool) *CreateRestoreJobRequest
	GetInitiatedByAck() *bool
	SetOptions(v string) *CreateRestoreJobRequest
	GetOptions() *string
	SetOtsDetail(v *OtsTableRestoreDetail) *CreateRestoreJobRequest
	GetOtsDetail() *OtsTableRestoreDetail
	SetRestoreType(v string) *CreateRestoreJobRequest
	GetRestoreType() *string
	SetSnapshotHash(v string) *CreateRestoreJobRequest
	GetSnapshotHash() *string
	SetSnapshotId(v string) *CreateRestoreJobRequest
	GetSnapshotId() *string
	SetSourceType(v string) *CreateRestoreJobRequest
	GetSourceType() *string
	SetTargetBucket(v string) *CreateRestoreJobRequest
	GetTargetBucket() *string
	SetTargetContainer(v string) *CreateRestoreJobRequest
	GetTargetContainer() *string
	SetTargetContainerClusterId(v string) *CreateRestoreJobRequest
	GetTargetContainerClusterId() *string
	SetTargetCreateTime(v int64) *CreateRestoreJobRequest
	GetTargetCreateTime() *int64
	SetTargetFileSystemId(v string) *CreateRestoreJobRequest
	GetTargetFileSystemId() *string
	SetTargetInstanceId(v string) *CreateRestoreJobRequest
	GetTargetInstanceId() *string
	SetTargetInstanceName(v string) *CreateRestoreJobRequest
	GetTargetInstanceName() *string
	SetTargetPath(v string) *CreateRestoreJobRequest
	GetTargetPath() *string
	SetTargetPrefix(v string) *CreateRestoreJobRequest
	GetTargetPrefix() *string
	SetTargetTableName(v string) *CreateRestoreJobRequest
	GetTargetTableName() *string
	SetTargetTime(v int64) *CreateRestoreJobRequest
	GetTargetTime() *int64
	SetUdmDetail(v map[string]interface{}) *CreateRestoreJobRequest
	GetUdmDetail() map[string]interface{}
	SetUdmRegionId(v string) *CreateRestoreJobRequest
	GetUdmRegionId() *string
	SetVaultId(v string) *CreateRestoreJobRequest
	GetVaultId() *string
}

type CreateRestoreJobRequest struct {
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
	FailbackDetail map[string]interface{} `json:"FailbackDetail,omitempty" xml:"FailbackDetail,omitempty"`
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
	OtsDetail *OtsTableRestoreDetail `json:"OtsDetail,omitempty" xml:"OtsDetail,omitempty"`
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
	UdmDetail map[string]interface{} `json:"UdmDetail,omitempty" xml:"UdmDetail,omitempty"`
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

func (s CreateRestoreJobRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRestoreJobRequest) GoString() string {
	return s.String()
}

func (s *CreateRestoreJobRequest) GetCrossAccountRoleName() *string {
	return s.CrossAccountRoleName
}

func (s *CreateRestoreJobRequest) GetCrossAccountType() *string {
	return s.CrossAccountType
}

func (s *CreateRestoreJobRequest) GetCrossAccountUserId() *int64 {
	return s.CrossAccountUserId
}

func (s *CreateRestoreJobRequest) GetEdition() *string {
	return s.Edition
}

func (s *CreateRestoreJobRequest) GetExclude() *string {
	return s.Exclude
}

func (s *CreateRestoreJobRequest) GetFailbackDetail() map[string]interface{} {
	return s.FailbackDetail
}

func (s *CreateRestoreJobRequest) GetInclude() *string {
	return s.Include
}

func (s *CreateRestoreJobRequest) GetInitiatedByAck() *bool {
	return s.InitiatedByAck
}

func (s *CreateRestoreJobRequest) GetOptions() *string {
	return s.Options
}

func (s *CreateRestoreJobRequest) GetOtsDetail() *OtsTableRestoreDetail {
	return s.OtsDetail
}

func (s *CreateRestoreJobRequest) GetRestoreType() *string {
	return s.RestoreType
}

func (s *CreateRestoreJobRequest) GetSnapshotHash() *string {
	return s.SnapshotHash
}

func (s *CreateRestoreJobRequest) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *CreateRestoreJobRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateRestoreJobRequest) GetTargetBucket() *string {
	return s.TargetBucket
}

func (s *CreateRestoreJobRequest) GetTargetContainer() *string {
	return s.TargetContainer
}

func (s *CreateRestoreJobRequest) GetTargetContainerClusterId() *string {
	return s.TargetContainerClusterId
}

func (s *CreateRestoreJobRequest) GetTargetCreateTime() *int64 {
	return s.TargetCreateTime
}

func (s *CreateRestoreJobRequest) GetTargetFileSystemId() *string {
	return s.TargetFileSystemId
}

func (s *CreateRestoreJobRequest) GetTargetInstanceId() *string {
	return s.TargetInstanceId
}

func (s *CreateRestoreJobRequest) GetTargetInstanceName() *string {
	return s.TargetInstanceName
}

func (s *CreateRestoreJobRequest) GetTargetPath() *string {
	return s.TargetPath
}

func (s *CreateRestoreJobRequest) GetTargetPrefix() *string {
	return s.TargetPrefix
}

func (s *CreateRestoreJobRequest) GetTargetTableName() *string {
	return s.TargetTableName
}

func (s *CreateRestoreJobRequest) GetTargetTime() *int64 {
	return s.TargetTime
}

func (s *CreateRestoreJobRequest) GetUdmDetail() map[string]interface{} {
	return s.UdmDetail
}

func (s *CreateRestoreJobRequest) GetUdmRegionId() *string {
	return s.UdmRegionId
}

func (s *CreateRestoreJobRequest) GetVaultId() *string {
	return s.VaultId
}

func (s *CreateRestoreJobRequest) SetCrossAccountRoleName(v string) *CreateRestoreJobRequest {
	s.CrossAccountRoleName = &v
	return s
}

func (s *CreateRestoreJobRequest) SetCrossAccountType(v string) *CreateRestoreJobRequest {
	s.CrossAccountType = &v
	return s
}

func (s *CreateRestoreJobRequest) SetCrossAccountUserId(v int64) *CreateRestoreJobRequest {
	s.CrossAccountUserId = &v
	return s
}

func (s *CreateRestoreJobRequest) SetEdition(v string) *CreateRestoreJobRequest {
	s.Edition = &v
	return s
}

func (s *CreateRestoreJobRequest) SetExclude(v string) *CreateRestoreJobRequest {
	s.Exclude = &v
	return s
}

func (s *CreateRestoreJobRequest) SetFailbackDetail(v map[string]interface{}) *CreateRestoreJobRequest {
	s.FailbackDetail = v
	return s
}

func (s *CreateRestoreJobRequest) SetInclude(v string) *CreateRestoreJobRequest {
	s.Include = &v
	return s
}

func (s *CreateRestoreJobRequest) SetInitiatedByAck(v bool) *CreateRestoreJobRequest {
	s.InitiatedByAck = &v
	return s
}

func (s *CreateRestoreJobRequest) SetOptions(v string) *CreateRestoreJobRequest {
	s.Options = &v
	return s
}

func (s *CreateRestoreJobRequest) SetOtsDetail(v *OtsTableRestoreDetail) *CreateRestoreJobRequest {
	s.OtsDetail = v
	return s
}

func (s *CreateRestoreJobRequest) SetRestoreType(v string) *CreateRestoreJobRequest {
	s.RestoreType = &v
	return s
}

func (s *CreateRestoreJobRequest) SetSnapshotHash(v string) *CreateRestoreJobRequest {
	s.SnapshotHash = &v
	return s
}

func (s *CreateRestoreJobRequest) SetSnapshotId(v string) *CreateRestoreJobRequest {
	s.SnapshotId = &v
	return s
}

func (s *CreateRestoreJobRequest) SetSourceType(v string) *CreateRestoreJobRequest {
	s.SourceType = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetBucket(v string) *CreateRestoreJobRequest {
	s.TargetBucket = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetContainer(v string) *CreateRestoreJobRequest {
	s.TargetContainer = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetContainerClusterId(v string) *CreateRestoreJobRequest {
	s.TargetContainerClusterId = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetCreateTime(v int64) *CreateRestoreJobRequest {
	s.TargetCreateTime = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetFileSystemId(v string) *CreateRestoreJobRequest {
	s.TargetFileSystemId = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetInstanceId(v string) *CreateRestoreJobRequest {
	s.TargetInstanceId = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetInstanceName(v string) *CreateRestoreJobRequest {
	s.TargetInstanceName = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetPath(v string) *CreateRestoreJobRequest {
	s.TargetPath = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetPrefix(v string) *CreateRestoreJobRequest {
	s.TargetPrefix = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetTableName(v string) *CreateRestoreJobRequest {
	s.TargetTableName = &v
	return s
}

func (s *CreateRestoreJobRequest) SetTargetTime(v int64) *CreateRestoreJobRequest {
	s.TargetTime = &v
	return s
}

func (s *CreateRestoreJobRequest) SetUdmDetail(v map[string]interface{}) *CreateRestoreJobRequest {
	s.UdmDetail = v
	return s
}

func (s *CreateRestoreJobRequest) SetUdmRegionId(v string) *CreateRestoreJobRequest {
	s.UdmRegionId = &v
	return s
}

func (s *CreateRestoreJobRequest) SetVaultId(v string) *CreateRestoreJobRequest {
	s.VaultId = &v
	return s
}

func (s *CreateRestoreJobRequest) Validate() error {
	if s.OtsDetail != nil {
		if err := s.OtsDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}
