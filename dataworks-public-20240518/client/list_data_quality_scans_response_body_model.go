// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataQualityScansResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageInfo(v *ListDataQualityScansResponseBodyPageInfo) *ListDataQualityScansResponseBody
	GetPageInfo() *ListDataQualityScansResponseBodyPageInfo
	SetRequestId(v string) *ListDataQualityScansResponseBody
	GetRequestId() *string
}

type ListDataQualityScansResponseBody struct {
	// The pagination information.
	PageInfo *ListDataQualityScansResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 0bc14115***159376359
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListDataQualityScansResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBody) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBody) GetPageInfo() *ListDataQualityScansResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListDataQualityScansResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDataQualityScansResponseBody) SetPageInfo(v *ListDataQualityScansResponseBodyPageInfo) *ListDataQualityScansResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListDataQualityScansResponseBody) SetRequestId(v string) *ListDataQualityScansResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDataQualityScansResponseBody) Validate() error {
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDataQualityScansResponseBodyPageInfo struct {
	// The list of data quality checks.
	DataQualityScans []*ListDataQualityScansResponseBodyPageInfoDataQualityScans `json:"DataQualityScans,omitempty" xml:"DataQualityScans,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of data quality checks that meet the query conditions.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDataQualityScansResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBodyPageInfo) GetDataQualityScans() []*ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	return s.DataQualityScans
}

func (s *ListDataQualityScansResponseBodyPageInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListDataQualityScansResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDataQualityScansResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListDataQualityScansResponseBodyPageInfo) SetDataQualityScans(v []*ListDataQualityScansResponseBodyPageInfoDataQualityScans) *ListDataQualityScansResponseBodyPageInfo {
	s.DataQualityScans = v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfo) SetPageNumber(v int32) *ListDataQualityScansResponseBodyPageInfo {
	s.PageNumber = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfo) SetPageSize(v int32) *ListDataQualityScansResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfo) SetTotalCount(v int32) *ListDataQualityScansResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfo) Validate() error {
	if s.DataQualityScans != nil {
		for _, item := range s.DataQualityScans {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataQualityScansResponseBodyPageInfoDataQualityScans struct {
	// The compute engine used when the data quality check runs. This parameter can be empty. If it is not specified, the data source connection specified in the spec is used.
	ComputeResource *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource `json:"ComputeResource,omitempty" xml:"ComputeResource,omitempty" type:"Struct"`
	// The creation time of the data quality check. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1694512304000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The user who created the data quality check.
	//
	// example:
	//
	// 7892346529452
	CreateUser *string `json:"CreateUser,omitempty" xml:"CreateUser,omitempty"`
	// The description of the data quality check task. The description can be up to 65,535 characters in length.
	//
	// example:
	//
	// This is a hourly run data quality evaluation plan.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The hook configurations after the data quality check finishes running.
	Hooks []*ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks `json:"Hooks,omitempty" xml:"Hooks,omitempty" type:"Repeated"`
	// The data quality check ID.
	//
	// example:
	//
	// 26433
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The update time of the data quality check. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1731550150000
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The user ID of the user who last updated the data quality check.
	//
	// example:
	//
	// 23782382795249
	ModifyUser *string `json:"ModifyUser,omitempty" xml:"ModifyUser,omitempty"`
	// The name of the data quality check task. The name can contain digits, letters, Chinese characters, and half-width or full-width punctuation marks. It can be up to 255 characters in length.
	//
	// example:
	//
	// Hourly partition quality monitoring
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the owner of the data quality check.
	//
	// example:
	//
	// 23782382795249
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The execution parameters of the data quality check.
	Parameters []*ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Repeated"`
	// The project ID.
	//
	// example:
	//
	// 59094
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The resource group used when the data quality check runs.
	RuntimeResource *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource `json:"RuntimeResource,omitempty" xml:"RuntimeResource,omitempty" type:"Struct"`
	// The trigger settings of the data quality check.
	Trigger *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger `json:"Trigger,omitempty" xml:"Trigger,omitempty" type:"Struct"`
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScans) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScans) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetComputeResource() *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource {
	return s.ComputeResource
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetCreateUser() *string {
	return s.CreateUser
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetDescription() *string {
	return s.Description
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetHooks() []*ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks {
	return s.Hooks
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetId() *int64 {
	return s.Id
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetModifyUser() *string {
	return s.ModifyUser
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetName() *string {
	return s.Name
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetOwner() *string {
	return s.Owner
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetParameters() []*ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters {
	return s.Parameters
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetRuntimeResource() *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource {
	return s.RuntimeResource
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) GetTrigger() *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger {
	return s.Trigger
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetComputeResource(v *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.ComputeResource = v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetCreateTime(v int64) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.CreateTime = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetCreateUser(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.CreateUser = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetDescription(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.Description = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetHooks(v []*ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.Hooks = v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetId(v int64) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.Id = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetModifyTime(v int64) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.ModifyTime = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetModifyUser(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.ModifyUser = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetName(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.Name = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetOwner(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.Owner = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetParameters(v []*ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.Parameters = v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetProjectId(v int64) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.ProjectId = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetRuntimeResource(v *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.RuntimeResource = v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) SetTrigger(v *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger) *ListDataQualityScansResponseBodyPageInfoDataQualityScans {
	s.Trigger = v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScans) Validate() error {
	if s.ComputeResource != nil {
		if err := s.ComputeResource.Validate(); err != nil {
			return err
		}
	}
	if s.Hooks != nil {
		for _, item := range s.Hooks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Parameters != nil {
		for _, item := range s.Parameters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RuntimeResource != nil {
		if err := s.RuntimeResource.Validate(); err != nil {
			return err
		}
	}
	if s.Trigger != nil {
		if err := s.Trigger.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource struct {
	// The workspace environment to which the compute engine belongs. Valid values:
	//
	// - Prod: production environment
	//
	// - Dev: development environment
	//
	// example:
	//
	// Prod
	EnvType *string `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	// The name of the compute engine, which serves as a unique identifier.
	//
	// example:
	//
	// emr_cluster_001
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The advanced settings for the runtime of the data quality check.
	Runtime *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime `json:"Runtime,omitempty" xml:"Runtime,omitempty" type:"Struct"`
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) GetEnvType() *string {
	return s.EnvType
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) GetName() *string {
	return s.Name
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) GetRuntime() *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime {
	return s.Runtime
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) SetEnvType(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource {
	s.EnvType = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) SetName(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource {
	s.Name = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) SetRuntime(v *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource {
	s.Runtime = v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResource) Validate() error {
	if s.Runtime != nil {
		if err := s.Runtime.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime struct {
	// The type of the engine used. Only the E-MapReduce (EMR) compute engine supports this setting. Valid values:
	//
	// - Hive: Hive SQL
	//
	// - Spark: Spark SQL
	//
	// - Kyuubi
	//
	// example:
	//
	// Hive
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The advanced parameter settings when the Hive engine is used. Currently, only the queue can be configured by using mapreduce.job.queuename.
	//
	// example:
	//
	// mapreduce.job.queuename=dq_queue
	HiveConf *string `json:"HiveConf,omitempty" xml:"HiveConf,omitempty"`
	// The advanced parameter settings when the Spark engine is used. Currently, only the queue can be configured by using spark.yarn.queue.
	//
	// example:
	//
	// spark.yarn.queue=dq_queue
	SparkConf *string `json:"SparkConf,omitempty" xml:"SparkConf,omitempty"`
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) GetEngine() *string {
	return s.Engine
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) GetHiveConf() *string {
	return s.HiveConf
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) GetSparkConf() *string {
	return s.SparkConf
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) SetEngine(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime {
	s.Engine = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) SetHiveConf(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime {
	s.HiveConf = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) SetSparkConf(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime {
	s.SparkConf = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansComputeResourceRuntime) Validate() error {
	return dara.Validate(s)
}

type ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks struct {
	// The trigger condition of the hook. When this condition is met, the hook is triggered. Currently, only one expression syntax is supported:
	//
	// Specify multiple groups of rule severity levels and rule check statuses. For example, `results.any { r -> r.status == \"Fail\" && r.rule.severity == \"Normal\" || r.status == \"Error\" && r.rule.severity == \"High\" || r.status == \"Warn\" && r.rule.severity == \"High\" }` indicates that among the rules that execute, if the check result of a rule with the severity of Normal is Fail, the check result of a rule with the severity of High is Error, or the check result of a rule with the severity of High is Warn, the condition is met. The valid values of severity in the conditional expression are the same as those in the spec. The valid values of status are the same as those in DataQualityResult.
	//
	// example:
	//
	// results.any { r -> r.status == \"Fail\" && r.rule.severity == \"Normal\" || r.status == \"Error\" && r.rule.severity == \"High\" || r.status == \"Warn\" && r.rule.severity == \"High\" }
	Condition *string `json:"Condition,omitempty" xml:"Condition,omitempty"`
	// The hook type. Valid values:
	//
	// - BlockTaskInstance: blocks the scheduling of the task instance.
	//
	// example:
	//
	// BlockTaskInstance
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks) GetCondition() *string {
	return s.Condition
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks) GetType() *string {
	return s.Type
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks) SetCondition(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks {
	s.Condition = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks) SetType(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks {
	s.Type = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansHooks) Validate() error {
	return dara.Validate(s)
}

type ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters struct {
	// The parameter name.
	//
	// example:
	//
	// dt
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The parameter value.
	//
	// example:
	//
	// $[yyyy-mm-dd-1]
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters) GetName() *string {
	return s.Name
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters) GetValue() *string {
	return s.Value
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters) SetName(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters {
	s.Name = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters) SetValue(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters {
	s.Value = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansParameters) Validate() error {
	return dara.Validate(s)
}

type ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource struct {
	// The number of compute units (CUs) consumed by the task runtime configuration.
	//
	// example:
	//
	// 0.25
	Cu *float32 `json:"Cu,omitempty" xml:"Cu,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// Serverless_resource_group_xxxxx
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The image ID of the task runtime configuration.
	//
	// example:
	//
	// i-xxxxx
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) GetCu() *float32 {
	return s.Cu
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) GetId() *string {
	return s.Id
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) GetImage() *string {
	return s.Image
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) SetCu(v float32) *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource {
	s.Cu = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) SetId(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource {
	s.Id = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) SetImage(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource {
	s.Image = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansRuntimeResource) Validate() error {
	return dara.Validate(s)
}

type ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger struct {
	// The IDs of the scheduled tasks that trigger the data quality check when the trigger method is set to BySchedule.
	TaskIds []*int64 `json:"TaskIds,omitempty" xml:"TaskIds,omitempty" type:"Repeated"`
	// The trigger method of the data quality check. Valid values:
	//
	// - ByManual: manual trigger. This is the default value.
	//
	// - BySchedule: scheduled task instance trigger.
	//
	// example:
	//
	// BySchedule
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger) String() string {
	return dara.Prettify(s)
}

func (s ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger) GoString() string {
	return s.String()
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger) GetTaskIds() []*int64 {
	return s.TaskIds
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger) GetType() *string {
	return s.Type
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger) SetTaskIds(v []*int64) *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger {
	s.TaskIds = v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger) SetType(v string) *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger {
	s.Type = &v
	return s
}

func (s *ListDataQualityScansResponseBodyPageInfoDataQualityScansTrigger) Validate() error {
	return dara.Validate(s)
}
