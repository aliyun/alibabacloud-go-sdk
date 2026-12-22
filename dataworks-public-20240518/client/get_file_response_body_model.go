// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetFileResponseBodyData) *GetFileResponseBody
	GetData() *GetFileResponseBodyData
	SetErrorCode(v string) *GetFileResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetFileResponseBody
	GetErrorMessage() *string
	SetHttpStatusCode(v int32) *GetFileResponseBody
	GetHttpStatusCode() *int32
	SetRequestId(v string) *GetFileResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetFileResponseBody
	GetSuccess() *bool
}

type GetFileResponseBody struct {
	// The details of the file.
	Data *GetFileResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// Invalid.Tenant.ConnectionNotExists
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// The connection does not exist.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The request ID. You can use the ID to troubleshoot issues.
	//
	// example:
	//
	// 0000-ABCD-EFG****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. Valid values:
	//
	// - true: The call was successful.
	//
	// - false: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBody) GoString() string {
	return s.String()
}

func (s *GetFileResponseBody) GetData() *GetFileResponseBodyData {
	return s.Data
}

func (s *GetFileResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetFileResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetFileResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetFileResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetFileResponseBody) SetData(v *GetFileResponseBodyData) *GetFileResponseBody {
	s.Data = v
	return s
}

func (s *GetFileResponseBody) SetErrorCode(v string) *GetFileResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetFileResponseBody) SetErrorMessage(v string) *GetFileResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetFileResponseBody) SetHttpStatusCode(v int32) *GetFileResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetFileResponseBody) SetRequestId(v string) *GetFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetFileResponseBody) SetSuccess(v bool) *GetFileResponseBody {
	s.Success = &v
	return s
}

func (s *GetFileResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFileResponseBodyData struct {
	// The basic information about the file.
	File *GetFileResponseBodyDataFile `json:"File,omitempty" xml:"File,omitempty" type:"Struct"`
	// The scheduling configurations of the file.
	NodeConfiguration *GetFileResponseBodyDataNodeConfiguration `json:"NodeConfiguration,omitempty" xml:"NodeConfiguration,omitempty" type:"Struct"`
	// The resource download URL.
	ResourceDownloadLink *GetFileResponseBodyDataResourceDownloadLink `json:"ResourceDownloadLink,omitempty" xml:"ResourceDownloadLink,omitempty" type:"Struct"`
}

func (s GetFileResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetFileResponseBodyData) GetFile() *GetFileResponseBodyDataFile {
	return s.File
}

func (s *GetFileResponseBodyData) GetNodeConfiguration() *GetFileResponseBodyDataNodeConfiguration {
	return s.NodeConfiguration
}

func (s *GetFileResponseBodyData) GetResourceDownloadLink() *GetFileResponseBodyDataResourceDownloadLink {
	return s.ResourceDownloadLink
}

func (s *GetFileResponseBodyData) SetFile(v *GetFileResponseBodyDataFile) *GetFileResponseBodyData {
	s.File = v
	return s
}

func (s *GetFileResponseBodyData) SetNodeConfiguration(v *GetFileResponseBodyDataNodeConfiguration) *GetFileResponseBodyData {
	s.NodeConfiguration = v
	return s
}

func (s *GetFileResponseBodyData) SetResourceDownloadLink(v *GetFileResponseBodyDataResourceDownloadLink) *GetFileResponseBodyData {
	s.ResourceDownloadLink = v
	return s
}

func (s *GetFileResponseBodyData) Validate() error {
	if s.File != nil {
		if err := s.File.Validate(); err != nil {
			return err
		}
	}
	if s.NodeConfiguration != nil {
		if err := s.NodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.ResourceDownloadLink != nil {
		if err := s.ResourceDownloadLink.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFileResponseBodyDataFile struct {
	// The advanced settings of the node.
	//
	// This parameter corresponds to the Advanced Settings section in the right-side navigation bar of the editing page for an EMR data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// > Advanced parameters are not supported for EMR Shell nodes.
	//
	// For more information about the advanced metric description for different EMR nodes, see [Develop EMR nodes](https://help.aliyun.com/document_detail/473077.html).
	//
	// example:
	//
	// {\"priority\":\"1\",\"ENABLE_SPARKSQL_JDBC\":false,\"FLOW_SKIP_SQL_ANALYZE\":false,\"queue\":\"default\"}
	AdvancedSettings *string `json:"AdvancedSettings,omitempty" xml:"AdvancedSettings,omitempty"`
	// Indicates whether the automatic parsing feature is enabled for the file. Valid values:
	//
	// - true: The system automatically parses the code in the file.
	//
	// - false: The system does not automatically parse the code in the file.
	//
	// This parameter corresponds to the Code Parsing setting when you select Same Cycle for Scheduling Dependencies in the Scheduling Configuration section of a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// true
	AutoParsing *bool `json:"AutoParsing,omitempty" xml:"AutoParsing,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- The ID of the workflow to which the file belongs. Use the BusinessId parameter instead.
	//
	// example:
	//
	// 1000001
	BizId *int64 `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The ID of the workflow to which the file belongs.
	//
	// example:
	//
	// 1000001
	BusinessId *int64 `json:"BusinessId,omitempty" xml:"BusinessId,omitempty"`
	// The current commit status of the file. A value of 0 indicates that the latest code is not committed. A value of 1 indicates that the latest code is committed.
	//
	// example:
	//
	// 0
	CommitStatus *int32 `json:"CommitStatus,omitempty" xml:"CommitStatus,omitempty"`
	// The name of the data source used when the node corresponding to the file is executed.
	//
	// example:
	//
	// odps_source
	ConnectionName *string `json:"ConnectionName,omitempty" xml:"ConnectionName,omitempty"`
	// The code in the file.
	//
	// example:
	//
	// SHOW TABLES;
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The timestamp when the file was created. Unit: milliseconds.
	//
	// example:
	//
	// 1593879116000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The Alibaba Cloud user ID of the user who created the file.
	//
	// example:
	//
	// 424732****
	CreateUser *string `json:"CreateUser,omitempty" xml:"CreateUser,omitempty"`
	// The latest committed version number of the file.
	//
	// example:
	//
	// 3
	CurrentVersion *int32 `json:"CurrentVersion,omitempty" xml:"CurrentVersion,omitempty"`
	// The deletion status of the file. Valid values:
	//
	// - NORMAL: Not deleted.
	//
	// - RECYCLE_BIN: In the recycle bin.
	//
	// - DELETED: Deleted.
	//
	// example:
	//
	// RECYCLE
	DeletedStatus *string `json:"DeletedStatus,omitempty" xml:"DeletedStatus,omitempty"`
	// The description of the file.
	//
	// example:
	//
	// My first DataWorks file
	FileDescription *string `json:"FileDescription,omitempty" xml:"FileDescription,omitempty"`
	// The ID of the folder to which the file belongs.
	//
	// example:
	//
	// 2735c2****
	FileFolderId *string `json:"FileFolderId,omitempty" xml:"FileFolderId,omitempty"`
	// The ID of the file.
	//
	// example:
	//
	// 100000001
	FileId *int64 `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The name of the file.
	//
	// example:
	//
	// ods_user_info_d
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The code type of the file. Different file types use different code. For more information, see [DataWorks node types](https://help.aliyun.com/document_detail/600169.html).
	//
	// example:
	//
	// 10
	FileType *int32 `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// Indicates whether the resource file needs to be uploaded to MaxCompute.
	//
	// This parameter is required only when the file is a MaxCompute resource file.
	//
	// example:
	//
	// true
	IsMaxCompute *bool `json:"IsMaxCompute,omitempty" xml:"IsMaxCompute,omitempty"`
	// The timestamp when the file was last edited. Unit: milliseconds.
	//
	// example:
	//
	// 1593879116000
	LastEditTime *int64 `json:"LastEditTime,omitempty" xml:"LastEditTime,omitempty"`
	// The Alibaba Cloud user ID of the user who last edited the file.
	//
	// example:
	//
	// 424732****
	LastEditUser *string `json:"LastEditUser,omitempty" xml:"LastEditUser,omitempty"`
	// The ID of the scheduling node generated in the scheduling system after the file is committed.
	//
	// example:
	//
	// 300001
	NodeId *int64 `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The Alibaba Cloud user ID of the file owner.
	//
	// example:
	//
	// 7775674356****
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The ID of the combo node file to which the current file belongs, if the current file is an internal file of a combo node.
	//
	// example:
	//
	// -1
	ParentId *int64 `json:"ParentId,omitempty" xml:"ParentId,omitempty"`
	// The functional module to which the file belongs. Valid values:
	//
	// - NORMAL: Data development.
	//
	// - MANUAL: Manually triggered node.
	//
	// - MANUAL_BIZ: Manually triggered workflow.
	//
	// - SKIP: Dry-run scheduling in data development.
	//
	// - ADHOCQUERY: Ad hoc query.
	//
	// - COMPONENT: Component management.
	//
	// example:
	//
	// NORMAL
	UseType *string `json:"UseType,omitempty" xml:"UseType,omitempty"`
}

func (s GetFileResponseBodyDataFile) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBodyDataFile) GoString() string {
	return s.String()
}

func (s *GetFileResponseBodyDataFile) GetAdvancedSettings() *string {
	return s.AdvancedSettings
}

func (s *GetFileResponseBodyDataFile) GetAutoParsing() *bool {
	return s.AutoParsing
}

func (s *GetFileResponseBodyDataFile) GetBizId() *int64 {
	return s.BizId
}

func (s *GetFileResponseBodyDataFile) GetBusinessId() *int64 {
	return s.BusinessId
}

func (s *GetFileResponseBodyDataFile) GetCommitStatus() *int32 {
	return s.CommitStatus
}

func (s *GetFileResponseBodyDataFile) GetConnectionName() *string {
	return s.ConnectionName
}

func (s *GetFileResponseBodyDataFile) GetContent() *string {
	return s.Content
}

func (s *GetFileResponseBodyDataFile) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetFileResponseBodyDataFile) GetCreateUser() *string {
	return s.CreateUser
}

func (s *GetFileResponseBodyDataFile) GetCurrentVersion() *int32 {
	return s.CurrentVersion
}

func (s *GetFileResponseBodyDataFile) GetDeletedStatus() *string {
	return s.DeletedStatus
}

func (s *GetFileResponseBodyDataFile) GetFileDescription() *string {
	return s.FileDescription
}

func (s *GetFileResponseBodyDataFile) GetFileFolderId() *string {
	return s.FileFolderId
}

func (s *GetFileResponseBodyDataFile) GetFileId() *int64 {
	return s.FileId
}

func (s *GetFileResponseBodyDataFile) GetFileName() *string {
	return s.FileName
}

func (s *GetFileResponseBodyDataFile) GetFileType() *int32 {
	return s.FileType
}

func (s *GetFileResponseBodyDataFile) GetIsMaxCompute() *bool {
	return s.IsMaxCompute
}

func (s *GetFileResponseBodyDataFile) GetLastEditTime() *int64 {
	return s.LastEditTime
}

func (s *GetFileResponseBodyDataFile) GetLastEditUser() *string {
	return s.LastEditUser
}

func (s *GetFileResponseBodyDataFile) GetNodeId() *int64 {
	return s.NodeId
}

func (s *GetFileResponseBodyDataFile) GetOwner() *string {
	return s.Owner
}

func (s *GetFileResponseBodyDataFile) GetParentId() *int64 {
	return s.ParentId
}

func (s *GetFileResponseBodyDataFile) GetUseType() *string {
	return s.UseType
}

func (s *GetFileResponseBodyDataFile) SetAdvancedSettings(v string) *GetFileResponseBodyDataFile {
	s.AdvancedSettings = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetAutoParsing(v bool) *GetFileResponseBodyDataFile {
	s.AutoParsing = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetBizId(v int64) *GetFileResponseBodyDataFile {
	s.BizId = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetBusinessId(v int64) *GetFileResponseBodyDataFile {
	s.BusinessId = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetCommitStatus(v int32) *GetFileResponseBodyDataFile {
	s.CommitStatus = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetConnectionName(v string) *GetFileResponseBodyDataFile {
	s.ConnectionName = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetContent(v string) *GetFileResponseBodyDataFile {
	s.Content = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetCreateTime(v int64) *GetFileResponseBodyDataFile {
	s.CreateTime = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetCreateUser(v string) *GetFileResponseBodyDataFile {
	s.CreateUser = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetCurrentVersion(v int32) *GetFileResponseBodyDataFile {
	s.CurrentVersion = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetDeletedStatus(v string) *GetFileResponseBodyDataFile {
	s.DeletedStatus = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetFileDescription(v string) *GetFileResponseBodyDataFile {
	s.FileDescription = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetFileFolderId(v string) *GetFileResponseBodyDataFile {
	s.FileFolderId = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetFileId(v int64) *GetFileResponseBodyDataFile {
	s.FileId = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetFileName(v string) *GetFileResponseBodyDataFile {
	s.FileName = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetFileType(v int32) *GetFileResponseBodyDataFile {
	s.FileType = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetIsMaxCompute(v bool) *GetFileResponseBodyDataFile {
	s.IsMaxCompute = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetLastEditTime(v int64) *GetFileResponseBodyDataFile {
	s.LastEditTime = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetLastEditUser(v string) *GetFileResponseBodyDataFile {
	s.LastEditUser = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetNodeId(v int64) *GetFileResponseBodyDataFile {
	s.NodeId = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetOwner(v string) *GetFileResponseBodyDataFile {
	s.Owner = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetParentId(v int64) *GetFileResponseBodyDataFile {
	s.ParentId = &v
	return s
}

func (s *GetFileResponseBodyDataFile) SetUseType(v string) *GetFileResponseBodyDataFile {
	s.UseType = &v
	return s
}

func (s *GetFileResponseBodyDataFile) Validate() error {
	return dara.Validate(s)
}

type GetFileResponseBodyDataNodeConfiguration struct {
	// Indicates whether the scheduling configurations take effect immediately after the node is published.
	//
	// example:
	//
	// true
	ApplyScheduleImmediately *string `json:"ApplyScheduleImmediately,omitempty" xml:"ApplyScheduleImmediately,omitempty"`
	// The interval between automatic reruns after an error occurs. Unit: milliseconds.
	//
	// This parameter corresponds to the Rerun Interval setting in the Auto Rerun upon Error section of the Scheduling Configuration tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// The time unit for the Rerun Interval setting in the console is minutes. Convert the time unit when you call the operation.
	//
	// example:
	//
	// 120000
	AutoRerunIntervalMillis *int32 `json:"AutoRerunIntervalMillis,omitempty" xml:"AutoRerunIntervalMillis,omitempty"`
	// The number of automatic reruns after an error occurs.
	//
	// example:
	//
	// 3
	AutoRerunTimes *int32 `json:"AutoRerunTimes,omitempty" xml:"AutoRerunTimes,omitempty"`
	// The cron expression for the timed scheduling of the file.
	//
	// example:
	//
	// 00 05 00 	- 	- ?
	CronExpress *string `json:"CronExpress,omitempty" xml:"CronExpress,omitempty"`
	// The type of the scheduling cycle. Valid values: NOT_DAY (minute and hour) and DAY (day, week, and month).
	//
	// This parameter corresponds to the Scheduling Cycle setting in the Schedule section of the Scheduling Configuration tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// DAY
	CycleType *string `json:"CycleType,omitempty" xml:"CycleType,omitempty"`
	// When the parameter settings for DependentType are USER_DEFINE, this parameter is used to specify the Settings for the node IDs on which the current file depends. Separate multiple node IDs with commas (,).
	//
	// This parameter corresponds to the configuration when you select the previous epoch for Scheduling Dependencies and then select Other Nodes for the dependent item of a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// 5,10,15,20
	DependentNodeIdList *string `json:"DependentNodeIdList,omitempty" xml:"DependentNodeIdList,omitempty"`
	// The dependency on the previous cycle. Valid values:
	//
	// - SELF: The node depends on itself.
	//
	// - CHILD: The node depends on its level-1 child nodes.
	//
	// - USER_DEFINE: The node depends on other nodes.
	//
	// - NONE: The node does not depend on the previous cycle.
	//
	// example:
	//
	// USER_DEFINE
	DependentType *string `json:"DependentType,omitempty" xml:"DependentType,omitempty"`
	// The timestamp when automatic scheduling stops. Unit: milliseconds.
	//
	// This parameter corresponds to the end time in the Effective Date setting in the Schedule section of the Scheduling Configuration tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// 4155787800000
	EndEffectDate *int64 `json:"EndEffectDate,omitempty" xml:"EndEffectDate,omitempty"`
	// Indicates whether to skip the dry-run property of upstream nodes in the previous cycle.
	//
	// example:
	//
	// true
	IgnoreParentSkipRunningProperty *string `json:"IgnoreParentSkipRunningProperty,omitempty" xml:"IgnoreParentSkipRunningProperty,omitempty"`
	// The ID of the custom image.
	//
	// example:
	//
	// m-bp1h4b5a8ogkbll2f3tr
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The output information of the upstream files on which the file depends.
	InputList []*GetFileResponseBodyDataNodeConfigurationInputList `json:"InputList,omitempty" xml:"InputList,omitempty" type:"Repeated"`
	// The returned result.
	InputParameters []*GetFileResponseBodyDataNodeConfigurationInputParameters `json:"InputParameters,omitempty" xml:"InputParameters,omitempty" type:"Repeated"`
	// The output information of the file.
	OutputList []*GetFileResponseBodyDataNodeConfigurationOutputList `json:"OutputList,omitempty" xml:"OutputList,omitempty" type:"Repeated"`
	// The returned result.
	OutputParameters []*GetFileResponseBodyDataNodeConfigurationOutputParameters `json:"OutputParameters,omitempty" xml:"OutputParameters,omitempty" type:"Repeated"`
	// The scheduling parameters.
	//
	// This parameter corresponds to the Parameters section of the Scheduling Configuration tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console). For more information, see [Configure scheduling parameters](https://help.aliyun.com/document_detail/137548.html).
	//
	// example:
	//
	// a=x b=y
	ParaValue *string `json:"ParaValue,omitempty" xml:"ParaValue,omitempty"`
	// The rerun policy. Valid values:
	//
	// - ALL_ALLOWED: The node can be rerun after it succeeds or fails.
	//
	// - FAILURE_ALLOWED: The node cannot be rerun after it succeeds, but can be rerun after it fails.
	//
	// - ALL_DENIED: The node cannot be rerun regardless of whether it succeeds or fails.
	//
	// This parameter corresponds to the Rerun parameter in the Schedule section of the Scheduling Configuration tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// ALL_ALLOWED
	RerunMode *string `json:"RerunMode,omitempty" xml:"RerunMode,omitempty"`
	// The resource group used when the node is executed after the file is published as a node. You can call the [ListResourceGroups](https://help.aliyun.com/document_detail/173913.html) operation to query the available resource groups in the workspace.
	//
	// example:
	//
	// 375827434852437
	ResourceGroupId *int64 `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The scheduling type. Valid values:
	//
	// - NORMAL: Regular scheduling node.
	//
	// - MANUAL: Manually triggered node. It is not triggered by routine scheduling and corresponds to a node in a manually triggered workflow.
	//
	// - PAUSE: Paused node.
	//
	// - SKIP: Dry-run node. It is triggered by routine scheduling, but its status is directly set to successful when the scheduling is started.
	//
	// example:
	//
	// NORMAL
	SchedulerType *string `json:"SchedulerType,omitempty" xml:"SchedulerType,omitempty"`
	// The timestamp when automatic scheduling starts. Unit: milliseconds.
	//
	// This parameter corresponds to the start time in the Effective Date setting in the Schedule section of the Scheduling Configuration tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// 936923400000
	StartEffectDate *int64 `json:"StartEffectDate,omitempty" xml:"StartEffectDate,omitempty"`
	// Indicates whether the node starts immediately after it is published.
	//
	// This parameter corresponds to the Startup Method setting in the Schedule section of the Configuration tab for an EMR Spark Streaming or EMR Streaming SQL data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// true
	StartImmediately *bool `json:"StartImmediately,omitempty" xml:"StartImmediately,omitempty"`
	// Indicates whether scheduling is paused. Valid values:
	//
	// - true: Scheduling is paused.
	//
	// - false: Scheduling is not paused.
	//
	// This parameter corresponds to the Pause Scheduling setting in the Schedule section of the Scheduling Configuration tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// false
	Stop *bool `json:"Stop,omitempty" xml:"Stop,omitempty"`
	// The timeout definition in the scheduling configurations.
	//
	// example:
	//
	// 1
	Timeout *int32 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s GetFileResponseBodyDataNodeConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBodyDataNodeConfiguration) GoString() string {
	return s.String()
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetApplyScheduleImmediately() *string {
	return s.ApplyScheduleImmediately
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetAutoRerunIntervalMillis() *int32 {
	return s.AutoRerunIntervalMillis
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetAutoRerunTimes() *int32 {
	return s.AutoRerunTimes
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetCronExpress() *string {
	return s.CronExpress
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetCycleType() *string {
	return s.CycleType
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetDependentNodeIdList() *string {
	return s.DependentNodeIdList
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetDependentType() *string {
	return s.DependentType
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetEndEffectDate() *int64 {
	return s.EndEffectDate
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetIgnoreParentSkipRunningProperty() *string {
	return s.IgnoreParentSkipRunningProperty
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetImageId() *string {
	return s.ImageId
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetInputList() []*GetFileResponseBodyDataNodeConfigurationInputList {
	return s.InputList
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetInputParameters() []*GetFileResponseBodyDataNodeConfigurationInputParameters {
	return s.InputParameters
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetOutputList() []*GetFileResponseBodyDataNodeConfigurationOutputList {
	return s.OutputList
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetOutputParameters() []*GetFileResponseBodyDataNodeConfigurationOutputParameters {
	return s.OutputParameters
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetParaValue() *string {
	return s.ParaValue
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetRerunMode() *string {
	return s.RerunMode
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetResourceGroupId() *int64 {
	return s.ResourceGroupId
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetSchedulerType() *string {
	return s.SchedulerType
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetStartEffectDate() *int64 {
	return s.StartEffectDate
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetStartImmediately() *bool {
	return s.StartImmediately
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetStop() *bool {
	return s.Stop
}

func (s *GetFileResponseBodyDataNodeConfiguration) GetTimeout() *int32 {
	return s.Timeout
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetApplyScheduleImmediately(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.ApplyScheduleImmediately = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetAutoRerunIntervalMillis(v int32) *GetFileResponseBodyDataNodeConfiguration {
	s.AutoRerunIntervalMillis = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetAutoRerunTimes(v int32) *GetFileResponseBodyDataNodeConfiguration {
	s.AutoRerunTimes = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetCronExpress(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.CronExpress = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetCycleType(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.CycleType = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetDependentNodeIdList(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.DependentNodeIdList = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetDependentType(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.DependentType = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetEndEffectDate(v int64) *GetFileResponseBodyDataNodeConfiguration {
	s.EndEffectDate = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetIgnoreParentSkipRunningProperty(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.IgnoreParentSkipRunningProperty = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetImageId(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.ImageId = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetInputList(v []*GetFileResponseBodyDataNodeConfigurationInputList) *GetFileResponseBodyDataNodeConfiguration {
	s.InputList = v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetInputParameters(v []*GetFileResponseBodyDataNodeConfigurationInputParameters) *GetFileResponseBodyDataNodeConfiguration {
	s.InputParameters = v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetOutputList(v []*GetFileResponseBodyDataNodeConfigurationOutputList) *GetFileResponseBodyDataNodeConfiguration {
	s.OutputList = v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetOutputParameters(v []*GetFileResponseBodyDataNodeConfigurationOutputParameters) *GetFileResponseBodyDataNodeConfiguration {
	s.OutputParameters = v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetParaValue(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.ParaValue = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetRerunMode(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.RerunMode = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetResourceGroupId(v int64) *GetFileResponseBodyDataNodeConfiguration {
	s.ResourceGroupId = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetSchedulerType(v string) *GetFileResponseBodyDataNodeConfiguration {
	s.SchedulerType = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetStartEffectDate(v int64) *GetFileResponseBodyDataNodeConfiguration {
	s.StartEffectDate = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetStartImmediately(v bool) *GetFileResponseBodyDataNodeConfiguration {
	s.StartImmediately = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetStop(v bool) *GetFileResponseBodyDataNodeConfiguration {
	s.Stop = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) SetTimeout(v int32) *GetFileResponseBodyDataNodeConfiguration {
	s.Timeout = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfiguration) Validate() error {
	if s.InputList != nil {
		for _, item := range s.InputList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.InputParameters != nil {
		for _, item := range s.InputParameters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OutputList != nil {
		for _, item := range s.OutputList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OutputParameters != nil {
		for _, item := range s.OutputParameters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetFileResponseBodyDataNodeConfigurationInputList struct {
	// The output name of the upstream file on which the file depends.
	//
	// This parameter corresponds to the Parent Node Output Name setting when you select Same Cycle for Scheduling Dependencies of a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// project.001_out
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The method used to configure the dependencies of the file. Valid values:
	//
	// - MANUAL: Manual configuration.
	//
	// - AUTO: Automatic parsing.
	//
	// example:
	//
	// MANUAL
	ParseType *string `json:"ParseType,omitempty" xml:"ParseType,omitempty"`
}

func (s GetFileResponseBodyDataNodeConfigurationInputList) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBodyDataNodeConfigurationInputList) GoString() string {
	return s.String()
}

func (s *GetFileResponseBodyDataNodeConfigurationInputList) GetInput() *string {
	return s.Input
}

func (s *GetFileResponseBodyDataNodeConfigurationInputList) GetParseType() *string {
	return s.ParseType
}

func (s *GetFileResponseBodyDataNodeConfigurationInputList) SetInput(v string) *GetFileResponseBodyDataNodeConfigurationInputList {
	s.Input = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationInputList) SetParseType(v string) *GetFileResponseBodyDataNodeConfigurationInputList {
	s.ParseType = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationInputList) Validate() error {
	return dara.Validate(s)
}

type GetFileResponseBodyDataNodeConfigurationInputParameters struct {
	// The name of the input parameter in the node context. You can reference this parameter in the code by using the ${...} format.
	//
	// This parameter corresponds to the Parameter Name setting in the Input Parameters of Current Node section of the Node Context tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// input
	ParameterName *string `json:"ParameterName,omitempty" xml:"ParameterName,omitempty"`
	// The value source of the input parameter in the node context.
	//
	// This parameter corresponds to the Value Source setting in the Input Parameters of Current Node section of the Node Context tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// project_001.parent_node:outputs
	ValueSource *string `json:"ValueSource,omitempty" xml:"ValueSource,omitempty"`
}

func (s GetFileResponseBodyDataNodeConfigurationInputParameters) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBodyDataNodeConfigurationInputParameters) GoString() string {
	return s.String()
}

func (s *GetFileResponseBodyDataNodeConfigurationInputParameters) GetParameterName() *string {
	return s.ParameterName
}

func (s *GetFileResponseBodyDataNodeConfigurationInputParameters) GetValueSource() *string {
	return s.ValueSource
}

func (s *GetFileResponseBodyDataNodeConfigurationInputParameters) SetParameterName(v string) *GetFileResponseBodyDataNodeConfigurationInputParameters {
	s.ParameterName = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationInputParameters) SetValueSource(v string) *GetFileResponseBodyDataNodeConfigurationInputParameters {
	s.ValueSource = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationInputParameters) Validate() error {
	return dara.Validate(s)
}

type GetFileResponseBodyDataNodeConfigurationOutputList struct {
	// The output name of the file.
	//
	// This parameter corresponds to the value in the Output Name of Current Node column when you select Same Cycle for Scheduling Dependencies of a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// dw_project.002_out
	Output *string `json:"Output,omitempty" xml:"Output,omitempty"`
	// The output value of the file.
	//
	// This parameter corresponds to the value in the Output Table of Current Node column when you select Same Cycle for Scheduling Dependencies of a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// ods_user_info_d
	RefTableName *string `json:"RefTableName,omitempty" xml:"RefTableName,omitempty"`
}

func (s GetFileResponseBodyDataNodeConfigurationOutputList) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBodyDataNodeConfigurationOutputList) GoString() string {
	return s.String()
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputList) GetOutput() *string {
	return s.Output
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputList) GetRefTableName() *string {
	return s.RefTableName
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputList) SetOutput(v string) *GetFileResponseBodyDataNodeConfigurationOutputList {
	s.Output = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputList) SetRefTableName(v string) *GetFileResponseBodyDataNodeConfigurationOutputList {
	s.RefTableName = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputList) Validate() error {
	return dara.Validate(s)
}

type GetFileResponseBodyDataNodeConfigurationOutputParameters struct {
	// The description of the output parameter in the node context.
	//
	// example:
	//
	// It\"s a context output parameter.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the output parameter in the node context.
	//
	// This parameter corresponds to the Parameter Name setting in the Output Parameters of Current Node section of the Node Context tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// output
	ParameterName *string `json:"ParameterName,omitempty" xml:"ParameterName,omitempty"`
	// The type of the expression for the output parameter in the node context. Valid values:
	//
	// - 1: Constant.
	//
	// - 2: Variable.
	//
	// - 3: Pass-through variable of a parameter node.
	//
	// This parameter corresponds to the Type setting in the Output Parameters of Current Node section of the Node Context tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// 1
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The expression of the output parameter in the node context.
	//
	// This parameter corresponds to the Value setting in the Output Parameters of Current Node section of the Node Context tab for a data development node in the [DataWorks console](https://workbench.data.aliyun.com/console).
	//
	// example:
	//
	// ${bizdate}
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetFileResponseBodyDataNodeConfigurationOutputParameters) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBodyDataNodeConfigurationOutputParameters) GoString() string {
	return s.String()
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) GetDescription() *string {
	return s.Description
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) GetParameterName() *string {
	return s.ParameterName
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) GetType() *string {
	return s.Type
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) GetValue() *string {
	return s.Value
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) SetDescription(v string) *GetFileResponseBodyDataNodeConfigurationOutputParameters {
	s.Description = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) SetParameterName(v string) *GetFileResponseBodyDataNodeConfigurationOutputParameters {
	s.ParameterName = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) SetType(v string) *GetFileResponseBodyDataNodeConfigurationOutputParameters {
	s.Type = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) SetValue(v string) *GetFileResponseBodyDataNodeConfigurationOutputParameters {
	s.Value = &v
	return s
}

func (s *GetFileResponseBodyDataNodeConfigurationOutputParameters) Validate() error {
	return dara.Validate(s)
}

type GetFileResponseBodyDataResourceDownloadLink struct {
	// The link to the resource download URL.
	//
	// example:
	//
	// http://xx
	DownloadLink *string `json:"downloadLink,omitempty" xml:"downloadLink,omitempty"`
}

func (s GetFileResponseBodyDataResourceDownloadLink) String() string {
	return dara.Prettify(s)
}

func (s GetFileResponseBodyDataResourceDownloadLink) GoString() string {
	return s.String()
}

func (s *GetFileResponseBodyDataResourceDownloadLink) GetDownloadLink() *string {
	return s.DownloadLink
}

func (s *GetFileResponseBodyDataResourceDownloadLink) SetDownloadLink(v string) *GetFileResponseBodyDataResourceDownloadLink {
	s.DownloadLink = &v
	return s
}

func (s *GetFileResponseBodyDataResourceDownloadLink) Validate() error {
	return dara.Validate(s)
}
