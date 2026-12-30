// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListInstancesResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListInstancesResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListInstancesResponseBody
	GetMessage() *string
	SetPageResult(v *ListInstancesResponseBodyPageResult) *ListInstancesResponseBody
	GetPageResult() *ListInstancesResponseBodyPageResult
	SetRequestId(v string) *ListInstancesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListInstancesResponseBody
	GetSuccess() *bool
}

type ListInstancesResponseBody struct {
	// The error code. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code returned by the backend.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The pagination result.
	PageResult *ListInstancesResponseBodyPageResult `json:"PageResult,omitempty" xml:"PageResult,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListInstancesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListInstancesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListInstancesResponseBody) GetPageResult() *ListInstancesResponseBodyPageResult {
	return s.PageResult
}

func (s *ListInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListInstancesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListInstancesResponseBody) SetCode(v string) *ListInstancesResponseBody {
	s.Code = &v
	return s
}

func (s *ListInstancesResponseBody) SetHttpStatusCode(v int32) *ListInstancesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListInstancesResponseBody) SetMessage(v string) *ListInstancesResponseBody {
	s.Message = &v
	return s
}

func (s *ListInstancesResponseBody) SetPageResult(v *ListInstancesResponseBodyPageResult) *ListInstancesResponseBody {
	s.PageResult = v
	return s
}

func (s *ListInstancesResponseBody) SetRequestId(v string) *ListInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListInstancesResponseBody) SetSuccess(v bool) *ListInstancesResponseBody {
	s.Success = &v
	return s
}

func (s *ListInstancesResponseBody) Validate() error {
	if s.PageResult != nil {
		if err := s.PageResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListInstancesResponseBodyPageResult struct {
	// The paginated records.
	Data []*ListInstancesResponseBodyPageResultData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The total number of records.
	//
	// example:
	//
	// 107
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListInstancesResponseBodyPageResult) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResult) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResult) GetData() []*ListInstancesResponseBodyPageResultData {
	return s.Data
}

func (s *ListInstancesResponseBodyPageResult) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListInstancesResponseBodyPageResult) SetData(v []*ListInstancesResponseBodyPageResultData) *ListInstancesResponseBodyPageResult {
	s.Data = v
	return s
}

func (s *ListInstancesResponseBodyPageResult) SetTotalCount(v int32) *ListInstancesResponseBodyPageResult {
	s.TotalCount = &v
	return s
}

func (s *ListInstancesResponseBodyPageResult) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListInstancesResponseBodyPageResultData struct {
	// The number of automatic retries by the system.
	//
	// example:
	//
	// 1
	AutoRetryTimes *int32 `json:"AutoRetryTimes,omitempty" xml:"AutoRetryTimes,omitempty"`
	// The name of the baseline to which the instance belongs.
	//
	// example:
	//
	// ["基线A"]
	BelongBaselineName []*string `json:"BelongBaselineName,omitempty" xml:"BelongBaselineName,omitempty" type:"Repeated"`
	// The business date. The format is YYYY-MM-DD.
	//
	// example:
	//
	// 2024-05-30
	BizDate *string `json:"BizDate,omitempty" xml:"BizDate,omitempty"`
	// The scheduled time. The format is YYYY-MM-DD HH:mm:ss.
	//
	// example:
	//
	// 2024-05-30 16:47:13
	DueTime *string `json:"DueTime,omitempty" xml:"DueTime,omitempty"`
	// The execution duration, in seconds.
	//
	// example:
	//
	// 60s
	Duration *string `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The execution end time.
	//
	// example:
	//
	// 1767323105000
	EndExecuteTime *int64 `json:"EndExecuteTime,omitempty" xml:"EndExecuteTime,omitempty"`
	// The node extension information, which includes specific information for instances of different business systems, such as the file ID of a pipeline, whether a logical table is a hierarchy dimension, mid node information, and the instance output name.
	//
	// example:
	//
	// {"originalTaskTag":"fileId=7879062140670328","env":"prod","sop_output_name":["yn08zs2l6ak86ie53asam81k82cgm3x3"],"fileId":"7879062140670328"}
	ExtendInfo *string `json:"ExtendInfo,omitempty" xml:"ExtendInfo,omitempty"`
	// Indicates whether a related baseline exists.
	HasRelatedBaseline *bool `json:"HasRelatedBaseline,omitempty" xml:"HasRelatedBaseline,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// t_23231
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// Indicates whether the instance is a daily instance in a non-scheduling period.
	InNonSchedulePeriod *bool `json:"InNonSchedulePeriod,omitempty" xml:"InNonSchedulePeriod,omitempty"`
	// The sequence number of the hourly or minutely instance.
	//
	// example:
	//
	// 1
	Index *int32 `json:"Index,omitempty" xml:"Index,omitempty"`
	// The node details.
	NodeInfo *ListInstancesResponseBodyPageResultDataNodeInfo `json:"NodeInfo,omitempty" xml:"NodeInfo,omitempty" type:"Struct"`
	// The number of retries, which is equal to the number of runs minus one.
	//
	// example:
	//
	// 0
	RetryTimes *int32 `json:"RetryTimes,omitempty" xml:"RetryTimes,omitempty"`
	// Indicates whether the instance is scheduled within a scheduling period. The elements are true or false strings.
	//
	// example:
	//
	// ["true"]
	ScheduleInPeriod []*string `json:"ScheduleInPeriod,omitempty" xml:"ScheduleInPeriod,omitempty" type:"Repeated"`
	// The execution start time.
	//
	// example:
	//
	// 1767323045000
	StartExecuteTime *int64 `json:"StartExecuteTime,omitempty" xml:"StartExecuteTime,omitempty"`
	// The instance status.
	StatusList []*string `json:"StatusList,omitempty" xml:"StatusList,omitempty" type:"Repeated"`
	// The type of the instance, such as data backfill, periodic, or manual.
	//
	// example:
	//
	// NORMAL
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListInstancesResponseBodyPageResultData) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultData) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultData) GetAutoRetryTimes() *int32 {
	return s.AutoRetryTimes
}

func (s *ListInstancesResponseBodyPageResultData) GetBelongBaselineName() []*string {
	return s.BelongBaselineName
}

func (s *ListInstancesResponseBodyPageResultData) GetBizDate() *string {
	return s.BizDate
}

func (s *ListInstancesResponseBodyPageResultData) GetDueTime() *string {
	return s.DueTime
}

func (s *ListInstancesResponseBodyPageResultData) GetDuration() *string {
	return s.Duration
}

func (s *ListInstancesResponseBodyPageResultData) GetEndExecuteTime() *int64 {
	return s.EndExecuteTime
}

func (s *ListInstancesResponseBodyPageResultData) GetExtendInfo() *string {
	return s.ExtendInfo
}

func (s *ListInstancesResponseBodyPageResultData) GetHasRelatedBaseline() *bool {
	return s.HasRelatedBaseline
}

func (s *ListInstancesResponseBodyPageResultData) GetId() *string {
	return s.Id
}

func (s *ListInstancesResponseBodyPageResultData) GetInNonSchedulePeriod() *bool {
	return s.InNonSchedulePeriod
}

func (s *ListInstancesResponseBodyPageResultData) GetIndex() *int32 {
	return s.Index
}

func (s *ListInstancesResponseBodyPageResultData) GetNodeInfo() *ListInstancesResponseBodyPageResultDataNodeInfo {
	return s.NodeInfo
}

func (s *ListInstancesResponseBodyPageResultData) GetRetryTimes() *int32 {
	return s.RetryTimes
}

func (s *ListInstancesResponseBodyPageResultData) GetScheduleInPeriod() []*string {
	return s.ScheduleInPeriod
}

func (s *ListInstancesResponseBodyPageResultData) GetStartExecuteTime() *int64 {
	return s.StartExecuteTime
}

func (s *ListInstancesResponseBodyPageResultData) GetStatusList() []*string {
	return s.StatusList
}

func (s *ListInstancesResponseBodyPageResultData) GetType() *string {
	return s.Type
}

func (s *ListInstancesResponseBodyPageResultData) SetAutoRetryTimes(v int32) *ListInstancesResponseBodyPageResultData {
	s.AutoRetryTimes = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetBelongBaselineName(v []*string) *ListInstancesResponseBodyPageResultData {
	s.BelongBaselineName = v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetBizDate(v string) *ListInstancesResponseBodyPageResultData {
	s.BizDate = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetDueTime(v string) *ListInstancesResponseBodyPageResultData {
	s.DueTime = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetDuration(v string) *ListInstancesResponseBodyPageResultData {
	s.Duration = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetEndExecuteTime(v int64) *ListInstancesResponseBodyPageResultData {
	s.EndExecuteTime = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetExtendInfo(v string) *ListInstancesResponseBodyPageResultData {
	s.ExtendInfo = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetHasRelatedBaseline(v bool) *ListInstancesResponseBodyPageResultData {
	s.HasRelatedBaseline = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetId(v string) *ListInstancesResponseBodyPageResultData {
	s.Id = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetInNonSchedulePeriod(v bool) *ListInstancesResponseBodyPageResultData {
	s.InNonSchedulePeriod = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetIndex(v int32) *ListInstancesResponseBodyPageResultData {
	s.Index = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetNodeInfo(v *ListInstancesResponseBodyPageResultDataNodeInfo) *ListInstancesResponseBodyPageResultData {
	s.NodeInfo = v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetRetryTimes(v int32) *ListInstancesResponseBodyPageResultData {
	s.RetryTimes = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetScheduleInPeriod(v []*string) *ListInstancesResponseBodyPageResultData {
	s.ScheduleInPeriod = v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetStartExecuteTime(v int64) *ListInstancesResponseBodyPageResultData {
	s.StartExecuteTime = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetStatusList(v []*string) *ListInstancesResponseBodyPageResultData {
	s.StatusList = v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) SetType(v string) *ListInstancesResponseBodyPageResultData {
	s.Type = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultData) Validate() error {
	if s.NodeInfo != nil {
		if err := s.NodeInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListInstancesResponseBodyPageResultDataNodeInfo struct {
	// The business unit ID.
	//
	// example:
	//
	// 123
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// The business unit.
	//
	// example:
	//
	// xx test
	BizUnitName *string `json:"BizUnitName,omitempty" xml:"BizUnitName,omitempty"`
	// The resource group information.
	BriefResourceGroupDto *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto `json:"BriefResourceGroupDto,omitempty" xml:"BriefResourceGroupDto,omitempty" type:"Struct"`
	// The configured resource group information.
	ConfigBriefResourceGroupDto *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto `json:"ConfigBriefResourceGroupDto,omitempty" xml:"ConfigBriefResourceGroupDto,omitempty" type:"Struct"`
	// The creation time in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2024-05-30 16:47:13
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The creator of the node.
	Creator *ListInstancesResponseBodyPageResultDataNodeInfoCreator `json:"Creator,omitempty" xml:"Creator,omitempty" type:"Struct"`
	// The description of the node.
	//
	// example:
	//
	// xx test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The directory configuration.
	DirectoryConfig *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig `json:"DirectoryConfig,omitempty" xml:"DirectoryConfig,omitempty" type:"Struct"`
	// Specifies whether dry-run mode is enabled.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The source of the node.
	//
	// example:
	//
	// DATA_PROCES
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// Specifies whether the development environment is available.
	//
	// example:
	//
	// false
	HasDev *bool `json:"HasDev,omitempty" xml:"HasDev,omitempty"`
	// Specifies whether the production environment is available.
	//
	// example:
	//
	// true
	HasProd *bool `json:"HasProd,omitempty" xml:"HasProd,omitempty"`
	// HTTP path
	//
	// example:
	//
	// /api/example
	HttpPath *string `json:"HttpPath,omitempty" xml:"HttpPath,omitempty"`
	// The node ID.
	//
	// example:
	//
	// n_132331
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The last modified time.
	//
	// example:
	//
	// 2024-05-30 16:47:13
	LastModifiedTime *string `json:"LastModifiedTime,omitempty" xml:"LastModifiedTime,omitempty"`
	// The modifier.
	Modifier *ListInstancesResponseBodyPageResultDataNodeInfoModifier `json:"Modifier,omitempty" xml:"Modifier,omitempty" type:"Struct"`
	// The name of the node.
	//
	// example:
	//
	// xx test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The task tag list.
	NodeTaskTagList []*ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList `json:"NodeTaskTagList,omitempty" xml:"NodeTaskTagList,omitempty" type:"Repeated"`
	// The output table information.
	//
	// example:
	//
	// ["project.schema.table"]
	OutputTables []*string `json:"OutputTables,omitempty" xml:"OutputTables,omitempty" type:"Repeated"`
	// The owner.
	OwnerList []*ListInstancesResponseBodyPageResultDataNodeInfoOwnerList `json:"OwnerList,omitempty" xml:"OwnerList,omitempty" type:"Repeated"`
	// The priorities. Valid values:
	//
	// - HIGHEST
	//
	// - HIGH
	//
	// - MIDDLE
	//
	// - LOW
	//
	// - LOWEST
	PriorityList []*string `json:"PriorityList,omitempty" xml:"PriorityList,omitempty" type:"Repeated"`
	// The processing method.
	//
	// example:
	//
	// ["SQL"]
	ProcessWays []*string `json:"ProcessWays,omitempty" xml:"ProcessWays,omitempty" type:"Repeated"`
	// The project information.
	ProjectDTO *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO `json:"ProjectDTO,omitempty" xml:"ProjectDTO,omitempty" type:"Struct"`
	// The resource groups used for running the node.
	ResourceGroupList []*string `json:"ResourceGroupList,omitempty" xml:"ResourceGroupList,omitempty" type:"Repeated"`
	// Specifies whether scheduling is paused.
	//
	// example:
	//
	// false
	SchedulePaused *bool `json:"SchedulePaused,omitempty" xml:"SchedulePaused,omitempty"`
	// The scheduling period.
	SchedulePeriodList []*string `json:"SchedulePeriodList,omitempty" xml:"SchedulePeriodList,omitempty" type:"Repeated"`
	// The source systems.
	//
	// example:
	//
	// ["ODPS"]
	SourceSystems []*string `json:"SourceSystems,omitempty" xml:"SourceSystems,omitempty" type:"Repeated"`
	// The sub-business types. Valid values:
	//
	// - MAX_COMPUTE_SQL
	//
	// - HIVE_SQL
	//
	// - SHELL
	//
	// - PYTHON
	//
	// - ONE_SERVICE_SQL
	//
	// - DATABASE_SQL
	//
	// example:
	//
	// SHELL
	SubDetailType *string `json:"SubDetailType,omitempty" xml:"SubDetailType,omitempty"`
	// The tag information.
	//
	// example:
	//
	// {"originalTaskTag":"mode=NORMAL"}
	Tag *string `json:"Tag,omitempty" xml:"Tag,omitempty"`
	// The task group.
	//
	// example:
	//
	// Default task group
	TaskGroup *string `json:"TaskGroup,omitempty" xml:"TaskGroup,omitempty"`
	// The task tag ID list.
	//
	// example:
	//
	// [123]
	TaskTagIdList []*int64 `json:"TaskTagIdList,omitempty" xml:"TaskTagIdList,omitempty" type:"Repeated"`
	// The tenant ID.
	//
	// example:
	//
	// 30001011
	Tenant *int64 `json:"Tenant,omitempty" xml:"Tenant,omitempty"`
	// The business type of the node. Valid values:
	//
	// - SCRIPT: script
	//
	// - LOGICAL_TABLE: logical table
	//
	// example:
	//
	// DATA_PROCES
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfo) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfo) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetBriefResourceGroupDto() *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto {
	return s.BriefResourceGroupDto
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetConfigBriefResourceGroupDto() *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto {
	return s.ConfigBriefResourceGroupDto
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetCreator() *ListInstancesResponseBodyPageResultDataNodeInfoCreator {
	return s.Creator
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetDescription() *string {
	return s.Description
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetDirectoryConfig() *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig {
	return s.DirectoryConfig
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetDryRun() *bool {
	return s.DryRun
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetFrom() *string {
	return s.From
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetHasDev() *bool {
	return s.HasDev
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetHasProd() *bool {
	return s.HasProd
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetHttpPath() *string {
	return s.HttpPath
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetId() *string {
	return s.Id
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetLastModifiedTime() *string {
	return s.LastModifiedTime
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetModifier() *ListInstancesResponseBodyPageResultDataNodeInfoModifier {
	return s.Modifier
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetName() *string {
	return s.Name
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetNodeTaskTagList() []*ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList {
	return s.NodeTaskTagList
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetOutputTables() []*string {
	return s.OutputTables
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetOwnerList() []*ListInstancesResponseBodyPageResultDataNodeInfoOwnerList {
	return s.OwnerList
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetPriorityList() []*string {
	return s.PriorityList
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetProcessWays() []*string {
	return s.ProcessWays
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetProjectDTO() *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO {
	return s.ProjectDTO
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetResourceGroupList() []*string {
	return s.ResourceGroupList
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetSchedulePaused() *bool {
	return s.SchedulePaused
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetSchedulePeriodList() []*string {
	return s.SchedulePeriodList
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetSourceSystems() []*string {
	return s.SourceSystems
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetSubDetailType() *string {
	return s.SubDetailType
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetTag() *string {
	return s.Tag
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetTaskGroup() *string {
	return s.TaskGroup
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetTaskTagIdList() []*int64 {
	return s.TaskTagIdList
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetTenant() *int64 {
	return s.Tenant
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) GetType() *string {
	return s.Type
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetBizUnitId(v int64) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.BizUnitId = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetBizUnitName(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.BizUnitName = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetBriefResourceGroupDto(v *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.BriefResourceGroupDto = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetConfigBriefResourceGroupDto(v *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.ConfigBriefResourceGroupDto = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetCreateTime(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.CreateTime = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetCreator(v *ListInstancesResponseBodyPageResultDataNodeInfoCreator) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.Creator = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetDescription(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.Description = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetDirectoryConfig(v *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.DirectoryConfig = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetDryRun(v bool) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.DryRun = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetFrom(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.From = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetHasDev(v bool) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.HasDev = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetHasProd(v bool) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.HasProd = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetHttpPath(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.HttpPath = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetId(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.Id = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetLastModifiedTime(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.LastModifiedTime = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetModifier(v *ListInstancesResponseBodyPageResultDataNodeInfoModifier) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.Modifier = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetName(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.Name = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetNodeTaskTagList(v []*ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.NodeTaskTagList = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetOutputTables(v []*string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.OutputTables = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetOwnerList(v []*ListInstancesResponseBodyPageResultDataNodeInfoOwnerList) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.OwnerList = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetPriorityList(v []*string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.PriorityList = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetProcessWays(v []*string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.ProcessWays = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetProjectDTO(v *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.ProjectDTO = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetResourceGroupList(v []*string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.ResourceGroupList = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetSchedulePaused(v bool) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.SchedulePaused = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetSchedulePeriodList(v []*string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.SchedulePeriodList = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetSourceSystems(v []*string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.SourceSystems = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetSubDetailType(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.SubDetailType = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetTag(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.Tag = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetTaskGroup(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.TaskGroup = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetTaskTagIdList(v []*int64) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.TaskTagIdList = v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetTenant(v int64) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.Tenant = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) SetType(v string) *ListInstancesResponseBodyPageResultDataNodeInfo {
	s.Type = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfo) Validate() error {
	if s.BriefResourceGroupDto != nil {
		if err := s.BriefResourceGroupDto.Validate(); err != nil {
			return err
		}
	}
	if s.ConfigBriefResourceGroupDto != nil {
		if err := s.ConfigBriefResourceGroupDto.Validate(); err != nil {
			return err
		}
	}
	if s.Creator != nil {
		if err := s.Creator.Validate(); err != nil {
			return err
		}
	}
	if s.DirectoryConfig != nil {
		if err := s.DirectoryConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Modifier != nil {
		if err := s.Modifier.Validate(); err != nil {
			return err
		}
	}
	if s.NodeTaskTagList != nil {
		for _, item := range s.NodeTaskTagList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OwnerList != nil {
		for _, item := range s.OwnerList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ProjectDTO != nil {
		if err := s.ProjectDTO.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto struct {
	// The resource group ID.
	//
	// example:
	//
	// rg-123456
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The resource group name.
	//
	// example:
	//
	// Default resource group
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The resource group status.
	//
	// example:
	//
	// NORMAL
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) GetId() *string {
	return s.Id
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) GetName() *string {
	return s.Name
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) GetStatus() *string {
	return s.Status
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) SetId(v string) *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto {
	s.Id = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) SetName(v string) *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto {
	s.Name = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) SetStatus(v string) *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto {
	s.Status = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoBriefResourceGroupDto) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto struct {
	// The resource group ID.
	//
	// example:
	//
	// rg-123456
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The resource group name.
	//
	// example:
	//
	// Default resource group
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The resource group status.
	//
	// example:
	//
	// NORMAL
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) GetId() *string {
	return s.Id
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) GetName() *string {
	return s.Name
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) GetStatus() *string {
	return s.Status
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) SetId(v string) *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto {
	s.Id = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) SetName(v string) *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto {
	s.Name = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) SetStatus(v string) *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto {
	s.Status = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoConfigBriefResourceGroupDto) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyPageResultDataNodeInfoCreator struct {
	// The user ID.
	//
	// example:
	//
	// 21313112
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The username.
	//
	// example:
	//
	// xx test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoCreator) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoCreator) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoCreator) GetId() *string {
	return s.Id
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoCreator) GetName() *string {
	return s.Name
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoCreator) SetId(v string) *ListInstancesResponseBodyPageResultDataNodeInfoCreator {
	s.Id = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoCreator) SetName(v string) *ListInstancesResponseBodyPageResultDataNodeInfoCreator {
	s.Name = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoCreator) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig struct {
	// The directory path.
	//
	// example:
	//
	// /Default directory
	Directory *string `json:"Directory,omitempty" xml:"Directory,omitempty"`
	// The menu tree type, which is consistent with the enumeration defined in the resource subdomain.
	//
	// example:
	//
	// 3
	TreeNodeCategory *int32 `json:"TreeNodeCategory,omitempty" xml:"TreeNodeCategory,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig) GetDirectory() *string {
	return s.Directory
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig) GetTreeNodeCategory() *int32 {
	return s.TreeNodeCategory
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig) SetDirectory(v string) *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig {
	s.Directory = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig) SetTreeNodeCategory(v int32) *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig {
	s.TreeNodeCategory = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoDirectoryConfig) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyPageResultDataNodeInfoModifier struct {
	// The username.
	//
	// example:
	//
	// 21313112
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The username.
	//
	// example:
	//
	// xx test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoModifier) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoModifier) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoModifier) GetId() *string {
	return s.Id
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoModifier) GetName() *string {
	return s.Name
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoModifier) SetId(v string) *ListInstancesResponseBodyPageResultDataNodeInfoModifier {
	s.Id = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoModifier) SetName(v string) *ListInstancesResponseBodyPageResultDataNodeInfoModifier {
	s.Name = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoModifier) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList struct {
	// The tag ID.
	//
	// example:
	//
	// 123
	TagId *int64 `json:"TagId,omitempty" xml:"TagId,omitempty"`
	// The task tag name.
	//
	// example:
	//
	// Key task
	TaskTagName *string `json:"TaskTagName,omitempty" xml:"TaskTagName,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList) GetTagId() *int64 {
	return s.TagId
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList) GetTaskTagName() *string {
	return s.TaskTagName
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList) SetTagId(v int64) *ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList {
	s.TagId = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList) SetTaskTagName(v string) *ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList {
	s.TaskTagName = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoNodeTaskTagList) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyPageResultDataNodeInfoOwnerList struct {
	// The user ID.
	//
	// example:
	//
	// 21313112
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The username.
	//
	// example:
	//
	// xx test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoOwnerList) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoOwnerList) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoOwnerList) GetId() *string {
	return s.Id
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoOwnerList) GetName() *string {
	return s.Name
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoOwnerList) SetId(v string) *ListInstancesResponseBodyPageResultDataNodeInfoOwnerList {
	s.Id = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoOwnerList) SetName(v string) *ListInstancesResponseBodyPageResultDataNodeInfoOwnerList {
	s.Name = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoOwnerList) Validate() error {
	return dara.Validate(s)
}

type ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO struct {
	// The project mode.
	//
	// example:
	//
	// DEV
	ModeEnum *string `json:"ModeEnum,omitempty" xml:"ModeEnum,omitempty"`
	// The project ID.
	//
	// example:
	//
	// 123456789
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The project name.
	//
	// example:
	//
	// Sample project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The Chinese project name.
	//
	// example:
	//
	// Sample project
	ProjectNameCn *string `json:"ProjectNameCn,omitempty" xml:"ProjectNameCn,omitempty"`
	// The project type.
	//
	// example:
	//
	// NORMAL
	ProjectType *string `json:"ProjectType,omitempty" xml:"ProjectType,omitempty"`
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) GetModeEnum() *string {
	return s.ModeEnum
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) GetProjectNameCn() *string {
	return s.ProjectNameCn
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) GetProjectType() *string {
	return s.ProjectType
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) SetModeEnum(v string) *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO {
	s.ModeEnum = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) SetProjectId(v int64) *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO {
	s.ProjectId = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) SetProjectName(v string) *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO {
	s.ProjectName = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) SetProjectNameCn(v string) *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO {
	s.ProjectNameCn = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) SetProjectType(v string) *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO {
	s.ProjectType = &v
	return s
}

func (s *ListInstancesResponseBodyPageResultDataNodeInfoProjectDTO) Validate() error {
	return dara.Validate(s)
}
