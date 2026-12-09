// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePolicyBindingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdvancedOptions(v *UpdatePolicyBindingRequestAdvancedOptions) *UpdatePolicyBindingRequest
	GetAdvancedOptions() *UpdatePolicyBindingRequestAdvancedOptions
	SetDataSourceId(v string) *UpdatePolicyBindingRequest
	GetDataSourceId() *string
	SetDisabled(v bool) *UpdatePolicyBindingRequest
	GetDisabled() *bool
	SetExclude(v string) *UpdatePolicyBindingRequest
	GetExclude() *string
	SetInclude(v string) *UpdatePolicyBindingRequest
	GetInclude() *string
	SetPolicyBindingDescription(v string) *UpdatePolicyBindingRequest
	GetPolicyBindingDescription() *string
	SetPolicyId(v string) *UpdatePolicyBindingRequest
	GetPolicyId() *string
	SetSource(v string) *UpdatePolicyBindingRequest
	GetSource() *string
	SetSourceType(v string) *UpdatePolicyBindingRequest
	GetSourceType() *string
	SetSpeedLimit(v string) *UpdatePolicyBindingRequest
	GetSpeedLimit() *string
}

type UpdatePolicyBindingRequest struct {
	// The advanced options.
	AdvancedOptions *UpdatePolicyBindingRequestAdvancedOptions `json:"AdvancedOptions,omitempty" xml:"AdvancedOptions,omitempty" type:"Struct"`
	// The data source ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// i-bp1************dtv
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// Specifies whether the policy is suspended for the data source. Valid values:
	//
	// - true: Suspended.
	//
	// - false: Not suspended.
	//
	// example:
	//
	// true
	Disabled *bool `json:"Disabled,omitempty" xml:"Disabled,omitempty"`
	// The file types to back up. This parameter is available when **SourceType*	- is set to **ECS_FILE**, **File**, **NAS**, **COMMON_NAS**, **COMMON_FILE_SYSTEM**, or **CPFS**. All files of the specified types are backed up. The value can be up to 255 characters in length.
	//
	// example:
	//
	// [\"*.doc\",\"*.xltm\"]
	Exclude *string `json:"Exclude,omitempty" xml:"Exclude,omitempty"`
	// The file types to back up. This parameter is available when **SourceType*	- is set to **ECS_FILE**, **File**, **NAS**, **COMMON_NAS**, **COMMON_FILE_SYSTEM**, or **CPFS**. All files of the specified types are backed up. The value can be up to 255 characters in length.
	//
	// example:
	//
	// [\"*.doc\",\"*.xltm\"]
	Include *string `json:"Include,omitempty" xml:"Include,omitempty"`
	// The description of the policy binding.
	//
	// example:
	//
	// po-000************5xx-i-2ze************nw4
	PolicyBindingDescription *string `json:"PolicyBindingDescription,omitempty" xml:"PolicyBindingDescription,omitempty"`
	// The policy ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// po-000************ky9
	PolicyId *string `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The source path or object to back up. The meaning varies based on the value of SourceType.
	//
	// - **OSS**: The prefix to back up. If not specified, the entire root directory of the bucket is backed up. Only a single prefix is supported. To back up objects with the data prefix, enter data instead of /data.
	//
	// - **ECS_FILE**: The file directories to back up. If not specified, all directories are backed up. Multiple directories can be specified at the same time. To back up files in the /a and /b directories, enter ["/a", "/b"].
	//
	// - **File**: The file directories to back up. If not specified, all directories are backed up. Multiple directories can be specified at the same time. To back up files in the /a and /b directories, enter ["/a", "/b"].
	//
	// - **COMMON_FILE_SYSTEM**: Required. The backup paths. Multiple paths can be specified at the same time. To back up the /a and /b paths, enter ["/a", "/b"]. To back up the root path, enter ["/"].
	//
	// - **COMMON_NAS**: Required. The backup path. Only a single path is supported. To back up the /a path, enter ["/a"]. To back up the root path, enter ["/"].
	//
	// - **NAS**: Required. The backup path. Only a single path is supported. To back up the /a path, enter /a. To back up the root path, enter /.
	//
	// - **OTS**: The data tables to back up. If not specified, all data tables are backed up. Multiple data tables can be specified at the same time. To back up data table a and data table b, enter ["a", "b"].
	//
	// - **CPFS**: Required. The backup paths. Multiple paths can be specified at the same time. To back up the /a and /b paths, enter ["/a", "/b"]. To back up the root path, enter ["/"].
	//
	// example:
	//
	// /src
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The data source type. Valid values:
	//
	// - **UDM_ECS**: ECS instance backup.
	//
	// - **OSS**: OSS backup.
	//
	// - **NAS**: Alibaba Cloud NAS backup.
	//
	// - **COMMON_NAS**: On-premises NAS backup.
	//
	// - **ECS_FILE**: ECS File Backup Standard Edition.
	//
	// - **File**: On-premises file backup.
	//
	// - **COMMON_FILE_SYSTEM**: CPFS agent-based backup.
	//
	// - **OTS**: Tablestore backup.
	//
	// - **CPFS**: CPFS agentless backup.
	//
	// This parameter is required.
	//
	// example:
	//
	// UDM_ECS
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The backup traffic throttling. This parameter is required when **SourceType*	- is set to **ECS_FILE*	- or **File**. The format is `{start}{end}{bandwidth}`. Multiple traffic throttling configurations are separated by commas, and the configured time periods cannot overlap.
	//
	// - **start**: The start hour.
	//
	// - **end**: The end hour.
	//
	// - **bandwidth**: The bandwidth limit. Unit: KB/s.
	//
	// example:
	//
	// 0:24:5120
	SpeedLimit *string `json:"SpeedLimit,omitempty" xml:"SpeedLimit,omitempty"`
}

func (s UpdatePolicyBindingRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePolicyBindingRequest) GoString() string {
	return s.String()
}

func (s *UpdatePolicyBindingRequest) GetAdvancedOptions() *UpdatePolicyBindingRequestAdvancedOptions {
	return s.AdvancedOptions
}

func (s *UpdatePolicyBindingRequest) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *UpdatePolicyBindingRequest) GetDisabled() *bool {
	return s.Disabled
}

func (s *UpdatePolicyBindingRequest) GetExclude() *string {
	return s.Exclude
}

func (s *UpdatePolicyBindingRequest) GetInclude() *string {
	return s.Include
}

func (s *UpdatePolicyBindingRequest) GetPolicyBindingDescription() *string {
	return s.PolicyBindingDescription
}

func (s *UpdatePolicyBindingRequest) GetPolicyId() *string {
	return s.PolicyId
}

func (s *UpdatePolicyBindingRequest) GetSource() *string {
	return s.Source
}

func (s *UpdatePolicyBindingRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *UpdatePolicyBindingRequest) GetSpeedLimit() *string {
	return s.SpeedLimit
}

func (s *UpdatePolicyBindingRequest) SetAdvancedOptions(v *UpdatePolicyBindingRequestAdvancedOptions) *UpdatePolicyBindingRequest {
	s.AdvancedOptions = v
	return s
}

func (s *UpdatePolicyBindingRequest) SetDataSourceId(v string) *UpdatePolicyBindingRequest {
	s.DataSourceId = &v
	return s
}

func (s *UpdatePolicyBindingRequest) SetDisabled(v bool) *UpdatePolicyBindingRequest {
	s.Disabled = &v
	return s
}

func (s *UpdatePolicyBindingRequest) SetExclude(v string) *UpdatePolicyBindingRequest {
	s.Exclude = &v
	return s
}

func (s *UpdatePolicyBindingRequest) SetInclude(v string) *UpdatePolicyBindingRequest {
	s.Include = &v
	return s
}

func (s *UpdatePolicyBindingRequest) SetPolicyBindingDescription(v string) *UpdatePolicyBindingRequest {
	s.PolicyBindingDescription = &v
	return s
}

func (s *UpdatePolicyBindingRequest) SetPolicyId(v string) *UpdatePolicyBindingRequest {
	s.PolicyId = &v
	return s
}

func (s *UpdatePolicyBindingRequest) SetSource(v string) *UpdatePolicyBindingRequest {
	s.Source = &v
	return s
}

func (s *UpdatePolicyBindingRequest) SetSourceType(v string) *UpdatePolicyBindingRequest {
	s.SourceType = &v
	return s
}

func (s *UpdatePolicyBindingRequest) SetSpeedLimit(v string) *UpdatePolicyBindingRequest {
	s.SpeedLimit = &v
	return s
}

func (s *UpdatePolicyBindingRequest) Validate() error {
	if s.AdvancedOptions != nil {
		if err := s.AdvancedOptions.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdatePolicyBindingRequestAdvancedOptions struct {
	// The details of the large-scale file system backup.
	CommonFileSystemDetail *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail `json:"CommonFileSystemDetail,omitempty" xml:"CommonFileSystemDetail,omitempty" type:"Struct"`
	// The details of the OSS backup.
	OssDetail *UpdatePolicyBindingRequestAdvancedOptionsOssDetail `json:"OssDetail,omitempty" xml:"OssDetail,omitempty" type:"Struct"`
	// The details of the ECS instance backup.
	UdmDetail *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail `json:"UdmDetail,omitempty" xml:"UdmDetail,omitempty" type:"Struct"`
}

func (s UpdatePolicyBindingRequestAdvancedOptions) String() string {
	return dara.Prettify(s)
}

func (s UpdatePolicyBindingRequestAdvancedOptions) GoString() string {
	return s.String()
}

func (s *UpdatePolicyBindingRequestAdvancedOptions) GetCommonFileSystemDetail() *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail {
	return s.CommonFileSystemDetail
}

func (s *UpdatePolicyBindingRequestAdvancedOptions) GetOssDetail() *UpdatePolicyBindingRequestAdvancedOptionsOssDetail {
	return s.OssDetail
}

func (s *UpdatePolicyBindingRequestAdvancedOptions) GetUdmDetail() *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	return s.UdmDetail
}

func (s *UpdatePolicyBindingRequestAdvancedOptions) SetCommonFileSystemDetail(v *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail) *UpdatePolicyBindingRequestAdvancedOptions {
	s.CommonFileSystemDetail = v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptions) SetOssDetail(v *UpdatePolicyBindingRequestAdvancedOptionsOssDetail) *UpdatePolicyBindingRequestAdvancedOptions {
	s.OssDetail = v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptions) SetUdmDetail(v *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) *UpdatePolicyBindingRequestAdvancedOptions {
	s.UdmDetail = v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptions) Validate() error {
	if s.CommonFileSystemDetail != nil {
		if err := s.CommonFileSystemDetail.Validate(); err != nil {
			return err
		}
	}
	if s.OssDetail != nil {
		if err := s.OssDetail.Validate(); err != nil {
			return err
		}
	}
	if s.UdmDetail != nil {
		if err := s.UdmDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail struct {
	// The sub-task slice size. Unit: number of files.
	//
	// example:
	//
	// 100000
	FetchSliceSize *int64 `json:"FetchSliceSize,omitempty" xml:"FetchSliceSize,omitempty"`
	// Specifies whether to switch to a full backup when an incremental backup fails. Valid values:
	//
	// - **true**: Switches to a full backup upon failure.
	//
	// - **false**: Does not switch to a full backup upon failure.
	//
	// example:
	//
	// true
	FullOnIncrementFail *bool `json:"FullOnIncrementFail,omitempty" xml:"FullOnIncrementFail,omitempty"`
}

func (s UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail) String() string {
	return dara.Prettify(s)
}

func (s UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail) GoString() string {
	return s.String()
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail) GetFetchSliceSize() *int64 {
	return s.FetchSliceSize
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail) GetFullOnIncrementFail() *bool {
	return s.FullOnIncrementFail
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail) SetFetchSliceSize(v int64) *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail {
	s.FetchSliceSize = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail) SetFullOnIncrementFail(v bool) *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail {
	s.FullOnIncrementFail = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsCommonFileSystemDetail) Validate() error {
	return dara.Validate(s)
}

type UpdatePolicyBindingRequestAdvancedOptionsOssDetail struct {
	// Specifies whether to exclude archive objects from task statistics and failed file lists.
	//
	// example:
	//
	// true
	IgnoreArchiveObject *bool `json:"IgnoreArchiveObject,omitempty" xml:"IgnoreArchiveObject,omitempty"`
	// Specifies whether to delete the inventory file after the backup. This parameter is valid only when an OSS inventory is used. Valid values:
	//
	// - **NO_CLEANUP**: Does not delete the file.
	//
	// - **DELETE_CURRENT**: Deletes the current file.
	//
	// - **DELETE_CURRENT_AND_PREVIOUS**: Deletes all files.
	//
	// example:
	//
	// NO_CLEANUP
	InventoryCleanupPolicy *string `json:"InventoryCleanupPolicy,omitempty" xml:"InventoryCleanupPolicy,omitempty"`
	// The name of the OSS inventory. If this value is not empty, the OSS inventory is used for performance tuning.
	//
	// - Use an inventory to improve incremental backup performance when backing up more than 100 million OSS objects. Storage fees generated by inventory files are charged separately by OSS.
	//
	// - Generating an OSS inventory file takes time. Backups may fail before the inventory file is generated. Wait for the next backup cycle.
	//
	// example:
	//
	// 30663060
	InventoryId *string `json:"InventoryId,omitempty" xml:"InventoryId,omitempty"`
}

func (s UpdatePolicyBindingRequestAdvancedOptionsOssDetail) String() string {
	return dara.Prettify(s)
}

func (s UpdatePolicyBindingRequestAdvancedOptionsOssDetail) GoString() string {
	return s.String()
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsOssDetail) GetIgnoreArchiveObject() *bool {
	return s.IgnoreArchiveObject
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsOssDetail) GetInventoryCleanupPolicy() *string {
	return s.InventoryCleanupPolicy
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsOssDetail) GetInventoryId() *string {
	return s.InventoryId
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsOssDetail) SetIgnoreArchiveObject(v bool) *UpdatePolicyBindingRequestAdvancedOptionsOssDetail {
	s.IgnoreArchiveObject = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsOssDetail) SetInventoryCleanupPolicy(v string) *UpdatePolicyBindingRequestAdvancedOptionsOssDetail {
	s.InventoryCleanupPolicy = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsOssDetail) SetInventoryId(v string) *UpdatePolicyBindingRequestAdvancedOptionsOssDetail {
	s.InventoryId = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsOssDetail) Validate() error {
	return dara.Validate(s)
}

type UpdatePolicyBindingRequestAdvancedOptionsUdmDetail struct {
	// Specifies whether to enable application consistency. Application-consistent snapshots are supported only when all cloud disks are ESSDs.
	//
	// example:
	//
	// false
	AppConsistent *bool `json:"AppConsistent,omitempty" xml:"AppConsistent,omitempty"`
	// The IDs of the cloud disks to be protected. This value is empty when all cloud disks are protected.
	DiskIdList []*string `json:"DiskIdList,omitempty" xml:"DiskIdList,omitempty" type:"Repeated"`
	// Specifies whether to use the Linux FsFreeze mechanism to ensure read consistency of the file system before creating an application-consistent snapshot. This parameter is required when **AppConsistent*	- is set to **true**. Default value: true.
	//
	// example:
	//
	// true
	EnableFsFreeze *bool `json:"EnableFsFreeze,omitempty" xml:"EnableFsFreeze,omitempty"`
	// Specifies whether to configure application-consistent snapshots. This parameter is required when **AppConsistent*	- is set to **true**. Valid values:
	//
	// - true: Creates application-consistent snapshots.
	//
	// - false: Creates file system-consistent snapshots.
	//
	// Default value: true.
	//
	// example:
	//
	// true
	EnableWriters *bool `json:"EnableWriters,omitempty" xml:"EnableWriters,omitempty"`
	// The IDs of the cloud disks that do not need to be protected. This parameter is ignored if DiskIdList is not empty.
	ExcludeDiskIdList []*string `json:"ExcludeDiskIdList,omitempty" xml:"ExcludeDiskIdList,omitempty" type:"Repeated"`
	// The path of the post-thaw script to execute after creating an application-consistent snapshot. This parameter is required when **AppConsistent*	- is set to **true**.
	//
	// example:
	//
	// /tmp/postscript.sh
	PostScriptPath *string `json:"PostScriptPath,omitempty" xml:"PostScriptPath,omitempty"`
	// The path of the pre-freeze script to execute before creating an application-consistent snapshot. This parameter is required when **AppConsistent*	- is set to **true**.
	//
	// example:
	//
	// /tmp/prescript.sh
	PreScriptPath *string `json:"PreScriptPath,omitempty" xml:"PreScriptPath,omitempty"`
	// The name of the RAM role configured for creating application-consistent snapshots. This parameter is required when **AppConsistent*	- is set to **true**.
	//
	// example:
	//
	// AliyunECSInstanceForHbrRole
	RamRoleName *string `json:"RamRoleName,omitempty" xml:"RamRoleName,omitempty"`
	// Specifies whether to create a snapshot-consistent group. Snapshot-consistent groups are supported only when all cloud disks are ESSDs.
	//
	// example:
	//
	// true
	SnapshotGroup *bool `json:"SnapshotGroup,omitempty" xml:"SnapshotGroup,omitempty"`
	// The I/O freeze timeout period. Unit: seconds. This parameter is required when **AppConsistent*	- is set to **true**. Default value: 30.
	//
	// example:
	//
	// 30
	TimeoutInSeconds *int64 `json:"TimeoutInSeconds,omitempty" xml:"TimeoutInSeconds,omitempty"`
}

func (s UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) String() string {
	return dara.Prettify(s)
}

func (s UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GoString() string {
	return s.String()
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetAppConsistent() *bool {
	return s.AppConsistent
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetDiskIdList() []*string {
	return s.DiskIdList
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetEnableFsFreeze() *bool {
	return s.EnableFsFreeze
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetEnableWriters() *bool {
	return s.EnableWriters
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetExcludeDiskIdList() []*string {
	return s.ExcludeDiskIdList
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetPostScriptPath() *string {
	return s.PostScriptPath
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetPreScriptPath() *string {
	return s.PreScriptPath
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetRamRoleName() *string {
	return s.RamRoleName
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetSnapshotGroup() *bool {
	return s.SnapshotGroup
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) GetTimeoutInSeconds() *int64 {
	return s.TimeoutInSeconds
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetAppConsistent(v bool) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.AppConsistent = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetDiskIdList(v []*string) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.DiskIdList = v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetEnableFsFreeze(v bool) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.EnableFsFreeze = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetEnableWriters(v bool) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.EnableWriters = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetExcludeDiskIdList(v []*string) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.ExcludeDiskIdList = v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetPostScriptPath(v string) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.PostScriptPath = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetPreScriptPath(v string) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.PreScriptPath = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetRamRoleName(v string) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.RamRoleName = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetSnapshotGroup(v bool) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.SnapshotGroup = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) SetTimeoutInSeconds(v int64) *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail {
	s.TimeoutInSeconds = &v
	return s
}

func (s *UpdatePolicyBindingRequestAdvancedOptionsUdmDetail) Validate() error {
	return dara.Validate(s)
}
