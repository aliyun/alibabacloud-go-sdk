// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBackupJobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupType(v string) *CreateBackupJobShrinkRequest
	GetBackupType() *string
	SetClusterId(v string) *CreateBackupJobShrinkRequest
	GetClusterId() *string
	SetContainerClusterId(v string) *CreateBackupJobShrinkRequest
	GetContainerClusterId() *string
	SetContainerResources(v string) *CreateBackupJobShrinkRequest
	GetContainerResources() *string
	SetCrossAccountRoleName(v string) *CreateBackupJobShrinkRequest
	GetCrossAccountRoleName() *string
	SetCrossAccountType(v string) *CreateBackupJobShrinkRequest
	GetCrossAccountType() *string
	SetCrossAccountUserId(v int64) *CreateBackupJobShrinkRequest
	GetCrossAccountUserId() *int64
	SetDetailShrink(v string) *CreateBackupJobShrinkRequest
	GetDetailShrink() *string
	SetExclude(v string) *CreateBackupJobShrinkRequest
	GetExclude() *string
	SetInclude(v string) *CreateBackupJobShrinkRequest
	GetInclude() *string
	SetInitiatedByAck(v bool) *CreateBackupJobShrinkRequest
	GetInitiatedByAck() *bool
	SetInstanceId(v string) *CreateBackupJobShrinkRequest
	GetInstanceId() *string
	SetJobName(v string) *CreateBackupJobShrinkRequest
	GetJobName() *string
	SetOptions(v string) *CreateBackupJobShrinkRequest
	GetOptions() *string
	SetRetention(v int64) *CreateBackupJobShrinkRequest
	GetRetention() *int64
	SetSourceType(v string) *CreateBackupJobShrinkRequest
	GetSourceType() *string
	SetSpeedLimit(v string) *CreateBackupJobShrinkRequest
	GetSpeedLimit() *string
	SetVaultId(v string) *CreateBackupJobShrinkRequest
	GetVaultId() *string
}

type CreateBackupJobShrinkRequest struct {
	// The backup type. This parameter is required when SourceType is set to UDM_ECS. Valid values:
	//
	// 	- **COMPLETE**: full backup.
	//
	// example:
	//
	// COMPLETE
	BackupType *string `json:"BackupType,omitempty" xml:"BackupType,omitempty"`
	// Not required.
	//
	// example:
	//
	// ""
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// Not required.
	//
	// example:
	//
	// ""
	ContainerClusterId *string `json:"ContainerClusterId,omitempty" xml:"ContainerClusterId,omitempty"`
	// Not required.
	//
	// example:
	//
	// ""
	ContainerResources *string `json:"ContainerResources,omitempty" xml:"ContainerResources,omitempty"`
	// The name of the RAM role created in the original account for the cross-account backup managed by the current account.
	//
	// example:
	//
	// BackupRole
	CrossAccountRoleName *string `json:"CrossAccountRoleName,omitempty" xml:"CrossAccountRoleName,omitempty"`
	// The cross-account backup type. Valid values:
	//
	// - SELF_ACCOUNT: backup within the current account.
	//
	// - CROSS_ACCOUNT: cross-account backup.
	//
	// example:
	//
	// SELF_ACCOUNT
	CrossAccountType *string `json:"CrossAccountType,omitempty" xml:"CrossAccountType,omitempty"`
	// The ID of the original account for the cross-account backup managed by the current account.
	//
	// example:
	//
	// 158975xxxxxx4625
	CrossAccountUserId *int64 `json:"CrossAccountUserId,omitempty" xml:"CrossAccountUserId,omitempty"`
	// The details of the backup job. This parameter is required when **SourceType*	- is set to **UDM_ECS**.
	//
	// The value is a JSON character string.
	//
	// 	- doCopy: Specifies whether to enable cross-region replication.
	//
	// 	- destinationRegionId: The destination region for cross-region replication.
	//
	// 	- destinationRetention: The retention period of copy backup points for cross-region replication.
	//
	// 	- diskIdList: The IDs of the cloud disks to be backed up. If this parameter is left empty, all cloud disks are backed up.
	//
	// 	- snapshotGroup: Specifies whether to use a consistent snapshot group. This takes effect only when all cloud disks of the instance are ESSDs.
	//
	// 	- appConsistent: Specifies whether to enable application consistency. This parameter must be used together with the preScriptPath and postScriptPath parameters.
	//
	// 	- preScriptPath: The path of the pre-freeze script.
	//
	// 	- postScriptPath: The path of the post-thaw script.
	//
	// 	- enableWriters: This parameter is required only when **AppConsistent*	- is set to **true**. Specifies whether to configure the Settings for application-consistent snapshots. Default value: true.
	//
	//   	- true: creates an application-consistent snapshot.
	//
	//   	- false: creates a file system-consistent snapshot.
	//
	// 	- enableFsFreeze: This parameter is required only when **AppConsistent*	- is set to **true**. Specifies whether to use the FsFreeze mechanism of Linux to ensure read consistency of the file system before an application-consistent snapshot is created. Default value: true.
	//
	// 	- timeoutSeconds: This parameter is required only when **AppConsistent*	- is set to **true**. The I/O freeze timeout period. Default value: 30. Unit: seconds.
	//
	// example:
	//
	// {
	//
	//     "doCopy": false,
	//
	//     "destinationRegionId": "",
	//
	//     "destinationRetention": null,
	//
	//     "diskIdList": [],
	//
	//     "snapshotGroup": false,
	//
	//     "appConsistent": false,
	//
	//     "enableWriters": true,
	//
	//     "preScriptPath": "",
	//
	//     "postScriptPath": "",
	//
	//     "enableFsFreeze": true,
	//
	//     "timeoutInSeconds": 60
	//
	// }
	DetailShrink *string `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// The paths to be excluded from the backup. All files in the specified paths are not backed up. This parameter does not take effect when **SourceType*	- is set to **UDM_ECS**. The value can be up to 255 characters in length.
	//
	// example:
	//
	// ["/var", "/proc"]
	Exclude *string `json:"Exclude,omitempty" xml:"Exclude,omitempty"`
	// The paths to be backed up. All files in the specified paths are backed up. This parameter does not take effect when **SourceType*	- is set to **UDM_ECS**. The value can be up to 255 characters in length.
	//
	// example:
	//
	// ["/home/alice/*.pdf", "/home/bob/*.txt"]
	Include *string `json:"Include,omitempty" xml:"Include,omitempty"`
	// Set this parameter to false or leave it empty.
	//
	// example:
	//
	// false
	InitiatedByAck *bool `json:"InitiatedByAck,omitempty" xml:"InitiatedByAck,omitempty"`
	// The ECS instance ID. This parameter is required when **SourceType*	- is set to **UDM_ECS**.
	//
	// example:
	//
	// i-bp1xxxxxxxxxxxxxxysm
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the backup job.
	//
	// example:
	//
	// k8s-backup-infra-20220131150046-hbr
	JobName *string `json:"JobName,omitempty" xml:"JobName,omitempty"`
	// Not required.
	//
	// example:
	//
	// {}
	Options *string `json:"Options,omitempty" xml:"Options,omitempty"`
	// The retention period of the backup. Unit: days. Valid values: 1 to 364635, which is approximately 999 years. A value of -1 indicates that the backup never expires. If you set this parameter to 0 or other invalid values, the request is rejected and a BadRequest error is returned.
	//
	// example:
	//
	// 15
	Retention *int64 `json:"Retention,omitempty" xml:"Retention,omitempty"`
	// The type of the data source. Valid values:
	//
	//   - **UDM_ECS**: full backup of an ECS instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// UDM_ECS
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The throttling for backup traffic. This parameter does not take effect when **SourceType*	- is set to **UDM_ECS**. The format is `{start}|{end}|{bandwidth}`. Separate multiple throttling configurations with vertical bars (|). The time periods of different configurations cannot overlap.
	//
	// - **start**: The start hour.
	//
	// - **end**: The end hour.
	//
	// - **bandwidth**: The bandwidth limit. Unit: KB/s.
	//
	// example:
	//
	// 0|24|1024
	SpeedLimit *string `json:"SpeedLimit,omitempty" xml:"SpeedLimit,omitempty"`
	// The ID of the backup vault.
	//
	// This parameter is not required when SourceType is set to UDM_ECS.
	//
	// example:
	//
	// v-000xxxxxxxxxxxxxxy1v
	VaultId *string `json:"VaultId,omitempty" xml:"VaultId,omitempty"`
}

func (s CreateBackupJobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBackupJobShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateBackupJobShrinkRequest) GetBackupType() *string {
	return s.BackupType
}

func (s *CreateBackupJobShrinkRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *CreateBackupJobShrinkRequest) GetContainerClusterId() *string {
	return s.ContainerClusterId
}

func (s *CreateBackupJobShrinkRequest) GetContainerResources() *string {
	return s.ContainerResources
}

func (s *CreateBackupJobShrinkRequest) GetCrossAccountRoleName() *string {
	return s.CrossAccountRoleName
}

func (s *CreateBackupJobShrinkRequest) GetCrossAccountType() *string {
	return s.CrossAccountType
}

func (s *CreateBackupJobShrinkRequest) GetCrossAccountUserId() *int64 {
	return s.CrossAccountUserId
}

func (s *CreateBackupJobShrinkRequest) GetDetailShrink() *string {
	return s.DetailShrink
}

func (s *CreateBackupJobShrinkRequest) GetExclude() *string {
	return s.Exclude
}

func (s *CreateBackupJobShrinkRequest) GetInclude() *string {
	return s.Include
}

func (s *CreateBackupJobShrinkRequest) GetInitiatedByAck() *bool {
	return s.InitiatedByAck
}

func (s *CreateBackupJobShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateBackupJobShrinkRequest) GetJobName() *string {
	return s.JobName
}

func (s *CreateBackupJobShrinkRequest) GetOptions() *string {
	return s.Options
}

func (s *CreateBackupJobShrinkRequest) GetRetention() *int64 {
	return s.Retention
}

func (s *CreateBackupJobShrinkRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateBackupJobShrinkRequest) GetSpeedLimit() *string {
	return s.SpeedLimit
}

func (s *CreateBackupJobShrinkRequest) GetVaultId() *string {
	return s.VaultId
}

func (s *CreateBackupJobShrinkRequest) SetBackupType(v string) *CreateBackupJobShrinkRequest {
	s.BackupType = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetClusterId(v string) *CreateBackupJobShrinkRequest {
	s.ClusterId = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetContainerClusterId(v string) *CreateBackupJobShrinkRequest {
	s.ContainerClusterId = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetContainerResources(v string) *CreateBackupJobShrinkRequest {
	s.ContainerResources = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetCrossAccountRoleName(v string) *CreateBackupJobShrinkRequest {
	s.CrossAccountRoleName = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetCrossAccountType(v string) *CreateBackupJobShrinkRequest {
	s.CrossAccountType = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetCrossAccountUserId(v int64) *CreateBackupJobShrinkRequest {
	s.CrossAccountUserId = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetDetailShrink(v string) *CreateBackupJobShrinkRequest {
	s.DetailShrink = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetExclude(v string) *CreateBackupJobShrinkRequest {
	s.Exclude = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetInclude(v string) *CreateBackupJobShrinkRequest {
	s.Include = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetInitiatedByAck(v bool) *CreateBackupJobShrinkRequest {
	s.InitiatedByAck = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetInstanceId(v string) *CreateBackupJobShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetJobName(v string) *CreateBackupJobShrinkRequest {
	s.JobName = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetOptions(v string) *CreateBackupJobShrinkRequest {
	s.Options = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetRetention(v int64) *CreateBackupJobShrinkRequest {
	s.Retention = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetSourceType(v string) *CreateBackupJobShrinkRequest {
	s.SourceType = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetSpeedLimit(v string) *CreateBackupJobShrinkRequest {
	s.SpeedLimit = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) SetVaultId(v string) *CreateBackupJobShrinkRequest {
	s.VaultId = &v
	return s
}

func (s *CreateBackupJobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
