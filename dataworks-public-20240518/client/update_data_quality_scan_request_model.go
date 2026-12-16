// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDataQualityScanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComputeResource(v *UpdateDataQualityScanRequestComputeResource) *UpdateDataQualityScanRequest
	GetComputeResource() *UpdateDataQualityScanRequestComputeResource
	SetDescription(v string) *UpdateDataQualityScanRequest
	GetDescription() *string
	SetHooks(v []*UpdateDataQualityScanRequestHooks) *UpdateDataQualityScanRequest
	GetHooks() []*UpdateDataQualityScanRequestHooks
	SetId(v int64) *UpdateDataQualityScanRequest
	GetId() *int64
	SetName(v string) *UpdateDataQualityScanRequest
	GetName() *string
	SetOwner(v string) *UpdateDataQualityScanRequest
	GetOwner() *string
	SetParameters(v []*UpdateDataQualityScanRequestParameters) *UpdateDataQualityScanRequest
	GetParameters() []*UpdateDataQualityScanRequestParameters
	SetProjectId(v int64) *UpdateDataQualityScanRequest
	GetProjectId() *int64
	SetRuntimeResource(v *UpdateDataQualityScanRequestRuntimeResource) *UpdateDataQualityScanRequest
	GetRuntimeResource() *UpdateDataQualityScanRequestRuntimeResource
	SetSpec(v string) *UpdateDataQualityScanRequest
	GetSpec() *string
	SetTrigger(v *UpdateDataQualityScanRequestTrigger) *UpdateDataQualityScanRequest
	GetTrigger() *UpdateDataQualityScanRequestTrigger
}

type UpdateDataQualityScanRequest struct {
	// The compute engine used when the data quality scan runs. This parameter is optional. If you do not specify this parameter, the data source connection specified in the spec is used.
	ComputeResource *UpdateDataQualityScanRequestComputeResource `json:"ComputeResource,omitempty" xml:"ComputeResource,omitempty" type:"Struct"`
	// The description of the data quality scan.
	//
	// example:
	//
	// Daily data quality scanning of ods tables.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The hook configurations that take effect after the data quality scan finishes running.
	Hooks []*UpdateDataQualityScanRequestHooks `json:"Hooks,omitempty" xml:"Hooks,omitempty" type:"Repeated"`
	// The ID of the data quality scan. You can obtain the ID from the `PageInfo.DataQualityScans[].Id` parameter returned by the [ListDataQualityScans](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListDataQualityScans) operation.
	//
	// example:
	//
	// 10001
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the data quality scan.
	//
	// example:
	//
	// data_quality_scan_001
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the owner of the data quality scan.
	//
	// example:
	//
	// 231263586109857423
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The execution parameters defined for the data quality scan.
	Parameters []*UpdateDataQualityScanRequestParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Repeated"`
	// The ID of the DataWorks workspace to which the data quality scan belongs. You can call the [ListProjects](https://help.aliyun.com/document_detail/2852607.html) operation to obtain the workspace ID.
	//
	// example:
	//
	// 101
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The resource group used when the data quality scan runs.
	RuntimeResource *UpdateDataQualityScanRequestRuntimeResource `json:"RuntimeResource,omitempty" xml:"RuntimeResource,omitempty" type:"Struct"`
	// The spec code of the data quality scan. This parameter is required. For more information, see [Data quality spec configuration guide](https://help.aliyun.com/document_detail/2963394.html).
	//
	// example:
	//
	// {
	//
	//     "datasets": [
	//
	//         {
	//
	//             "type": "Table",
	//
	//             "dataSource": {
	//
	//                 "name": "odps_first",
	//
	//                 "envType": "Prod"
	//
	//             },
	//
	//             "tables": [
	//
	//                 "ods_d_user_info"
	//
	//             ],
	//
	//             "filter": "pt = $[yyyymmdd-1]"
	//
	//         }
	//
	//     ],
	//
	//     "rules": [
	//
	//         {
	//
	//             "assertion": "row_count > 0"
	//
	//         }, {
	//
	//             "templateId": "SYSTEM:field:null_value:fixed",
	//
	//             "pass": "when = 0",
	//
	//             "name": "The id cannot be empty.",
	//
	//             "severity": "High",
	//
	//              "identity": "a-customized-data-quality-rule-uuid"
	//
	//         }
	//
	//     ]
	//
	// }
	Spec *string `json:"Spec,omitempty" xml:"Spec,omitempty"`
	// The trigger settings for the data quality scan.
	Trigger *UpdateDataQualityScanRequestTrigger `json:"Trigger,omitempty" xml:"Trigger,omitempty" type:"Struct"`
}

func (s UpdateDataQualityScanRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityScanRequest) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityScanRequest) GetComputeResource() *UpdateDataQualityScanRequestComputeResource {
	return s.ComputeResource
}

func (s *UpdateDataQualityScanRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateDataQualityScanRequest) GetHooks() []*UpdateDataQualityScanRequestHooks {
	return s.Hooks
}

func (s *UpdateDataQualityScanRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateDataQualityScanRequest) GetName() *string {
	return s.Name
}

func (s *UpdateDataQualityScanRequest) GetOwner() *string {
	return s.Owner
}

func (s *UpdateDataQualityScanRequest) GetParameters() []*UpdateDataQualityScanRequestParameters {
	return s.Parameters
}

func (s *UpdateDataQualityScanRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDataQualityScanRequest) GetRuntimeResource() *UpdateDataQualityScanRequestRuntimeResource {
	return s.RuntimeResource
}

func (s *UpdateDataQualityScanRequest) GetSpec() *string {
	return s.Spec
}

func (s *UpdateDataQualityScanRequest) GetTrigger() *UpdateDataQualityScanRequestTrigger {
	return s.Trigger
}

func (s *UpdateDataQualityScanRequest) SetComputeResource(v *UpdateDataQualityScanRequestComputeResource) *UpdateDataQualityScanRequest {
	s.ComputeResource = v
	return s
}

func (s *UpdateDataQualityScanRequest) SetDescription(v string) *UpdateDataQualityScanRequest {
	s.Description = &v
	return s
}

func (s *UpdateDataQualityScanRequest) SetHooks(v []*UpdateDataQualityScanRequestHooks) *UpdateDataQualityScanRequest {
	s.Hooks = v
	return s
}

func (s *UpdateDataQualityScanRequest) SetId(v int64) *UpdateDataQualityScanRequest {
	s.Id = &v
	return s
}

func (s *UpdateDataQualityScanRequest) SetName(v string) *UpdateDataQualityScanRequest {
	s.Name = &v
	return s
}

func (s *UpdateDataQualityScanRequest) SetOwner(v string) *UpdateDataQualityScanRequest {
	s.Owner = &v
	return s
}

func (s *UpdateDataQualityScanRequest) SetParameters(v []*UpdateDataQualityScanRequestParameters) *UpdateDataQualityScanRequest {
	s.Parameters = v
	return s
}

func (s *UpdateDataQualityScanRequest) SetProjectId(v int64) *UpdateDataQualityScanRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDataQualityScanRequest) SetRuntimeResource(v *UpdateDataQualityScanRequestRuntimeResource) *UpdateDataQualityScanRequest {
	s.RuntimeResource = v
	return s
}

func (s *UpdateDataQualityScanRequest) SetSpec(v string) *UpdateDataQualityScanRequest {
	s.Spec = &v
	return s
}

func (s *UpdateDataQualityScanRequest) SetTrigger(v *UpdateDataQualityScanRequestTrigger) *UpdateDataQualityScanRequest {
	s.Trigger = v
	return s
}

func (s *UpdateDataQualityScanRequest) Validate() error {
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

type UpdateDataQualityScanRequestComputeResource struct {
	// The project environment to which the compute engine belongs. Valid values:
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
	// auto_createAlertRule_Finished_1kUTk6
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The advanced settings for using the compute engine.
	Runtime *UpdateDataQualityScanRequestComputeResourceRuntime `json:"Runtime,omitempty" xml:"Runtime,omitempty" type:"Struct"`
}

func (s UpdateDataQualityScanRequestComputeResource) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityScanRequestComputeResource) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityScanRequestComputeResource) GetEnvType() *string {
	return s.EnvType
}

func (s *UpdateDataQualityScanRequestComputeResource) GetName() *string {
	return s.Name
}

func (s *UpdateDataQualityScanRequestComputeResource) GetRuntime() *UpdateDataQualityScanRequestComputeResourceRuntime {
	return s.Runtime
}

func (s *UpdateDataQualityScanRequestComputeResource) SetEnvType(v string) *UpdateDataQualityScanRequestComputeResource {
	s.EnvType = &v
	return s
}

func (s *UpdateDataQualityScanRequestComputeResource) SetName(v string) *UpdateDataQualityScanRequestComputeResource {
	s.Name = &v
	return s
}

func (s *UpdateDataQualityScanRequestComputeResource) SetRuntime(v *UpdateDataQualityScanRequestComputeResourceRuntime) *UpdateDataQualityScanRequestComputeResource {
	s.Runtime = v
	return s
}

func (s *UpdateDataQualityScanRequestComputeResource) Validate() error {
	if s.Runtime != nil {
		if err := s.Runtime.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataQualityScanRequestComputeResourceRuntime struct {
	// The type of the engine. Only the E-MapReduce (EMR) compute engine supports this setting. Valid values:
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
	// The advanced parameter settings for the Hive engine. Currently, you can only use mapreduce.job.queuename to specify a queue.
	//
	// example:
	//
	// {"mapreduce.job.queuename": "dq_queue"}
	HiveConf map[string]interface{} `json:"HiveConf,omitempty" xml:"HiveConf,omitempty"`
	// The advanced parameter settings for the Spark engine. Currently, you can only use spark.yarn.queue to specify a queue.
	//
	// example:
	//
	// {"spark.yarn.queue": "dq_queue"}
	SparkConf map[string]interface{} `json:"SparkConf,omitempty" xml:"SparkConf,omitempty"`
}

func (s UpdateDataQualityScanRequestComputeResourceRuntime) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityScanRequestComputeResourceRuntime) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityScanRequestComputeResourceRuntime) GetEngine() *string {
	return s.Engine
}

func (s *UpdateDataQualityScanRequestComputeResourceRuntime) GetHiveConf() map[string]interface{} {
	return s.HiveConf
}

func (s *UpdateDataQualityScanRequestComputeResourceRuntime) GetSparkConf() map[string]interface{} {
	return s.SparkConf
}

func (s *UpdateDataQualityScanRequestComputeResourceRuntime) SetEngine(v string) *UpdateDataQualityScanRequestComputeResourceRuntime {
	s.Engine = &v
	return s
}

func (s *UpdateDataQualityScanRequestComputeResourceRuntime) SetHiveConf(v map[string]interface{}) *UpdateDataQualityScanRequestComputeResourceRuntime {
	s.HiveConf = v
	return s
}

func (s *UpdateDataQualityScanRequestComputeResourceRuntime) SetSparkConf(v map[string]interface{}) *UpdateDataQualityScanRequestComputeResourceRuntime {
	s.SparkConf = v
	return s
}

func (s *UpdateDataQualityScanRequestComputeResourceRuntime) Validate() error {
	return dara.Validate(s)
}

type UpdateDataQualityScanRequestHooks struct {
	// The trigger condition of the hook. When this condition is met, the hook is triggered. Currently, only one expression syntax is supported:
	//
	// Specify multiple groups of rule severity levels and rule check statuses. For example, `results.any { r -> r.status == \"Fail\" && r.rule.severity == \"Normal\" || r.status == \"Error\" && r.rule.severity == \"High\" || r.status == \"Warn\" && r.rule.severity == \"High\" }` indicates that the condition is met if any of the executed rules meet the following criteria: a rule with a severity of Normal has a check status of Fail, a rule with a severity of High has a check status of Error, or a rule with a severity of High has a check status of Warn. The enum values for severity in the conditional expression are the same as those in the spec, and the enum values for status are the same as those in DataQualityResult.
	//
	// example:
	//
	// results.any { r -> r.status == \"Fail\" && r.rule.severity == \"Normal\" || r.status == \"Error\" && r.rule.severity == \"High\" || r.status == \"Warn\" && r.rule.severity == \"High\" }
	Condition *string `json:"Condition,omitempty" xml:"Condition,omitempty"`
	// The type of the hook. Valid values:
	//
	// - BlockTaskInstance: Blocks the scheduling of the task instance.
	//
	// example:
	//
	// BlockTaskInstance
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateDataQualityScanRequestHooks) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityScanRequestHooks) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityScanRequestHooks) GetCondition() *string {
	return s.Condition
}

func (s *UpdateDataQualityScanRequestHooks) GetType() *string {
	return s.Type
}

func (s *UpdateDataQualityScanRequestHooks) SetCondition(v string) *UpdateDataQualityScanRequestHooks {
	s.Condition = &v
	return s
}

func (s *UpdateDataQualityScanRequestHooks) SetType(v string) *UpdateDataQualityScanRequestHooks {
	s.Type = &v
	return s
}

func (s *UpdateDataQualityScanRequestHooks) Validate() error {
	return dara.Validate(s)
}

type UpdateDataQualityScanRequestParameters struct {
	// The name of the parameter.
	//
	// example:
	//
	// dt
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The value of the parameter.
	//
	// example:
	//
	// $[yyyy-mm-dd-1]
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s UpdateDataQualityScanRequestParameters) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityScanRequestParameters) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityScanRequestParameters) GetName() *string {
	return s.Name
}

func (s *UpdateDataQualityScanRequestParameters) GetValue() *string {
	return s.Value
}

func (s *UpdateDataQualityScanRequestParameters) SetName(v string) *UpdateDataQualityScanRequestParameters {
	s.Name = &v
	return s
}

func (s *UpdateDataQualityScanRequestParameters) SetValue(v string) *UpdateDataQualityScanRequestParameters {
	s.Value = &v
	return s
}

func (s *UpdateDataQualityScanRequestParameters) Validate() error {
	return dara.Validate(s)
}

type UpdateDataQualityScanRequestRuntimeResource struct {
	// The number of compute units (CUs) consumed by the runtime configuration.
	//
	// example:
	//
	// 0.25
	Cu *float32 `json:"Cu,omitempty" xml:"Cu,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// 20315
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the image used in the task runtime configuration.
	//
	// example:
	//
	// i-xxxxxx
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
}

func (s UpdateDataQualityScanRequestRuntimeResource) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityScanRequestRuntimeResource) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityScanRequestRuntimeResource) GetCu() *float32 {
	return s.Cu
}

func (s *UpdateDataQualityScanRequestRuntimeResource) GetId() *string {
	return s.Id
}

func (s *UpdateDataQualityScanRequestRuntimeResource) GetImage() *string {
	return s.Image
}

func (s *UpdateDataQualityScanRequestRuntimeResource) SetCu(v float32) *UpdateDataQualityScanRequestRuntimeResource {
	s.Cu = &v
	return s
}

func (s *UpdateDataQualityScanRequestRuntimeResource) SetId(v string) *UpdateDataQualityScanRequestRuntimeResource {
	s.Id = &v
	return s
}

func (s *UpdateDataQualityScanRequestRuntimeResource) SetImage(v string) *UpdateDataQualityScanRequestRuntimeResource {
	s.Image = &v
	return s
}

func (s *UpdateDataQualityScanRequestRuntimeResource) Validate() error {
	return dara.Validate(s)
}

type UpdateDataQualityScanRequestTrigger struct {
	// The IDs of the scheduled tasks that trigger the data quality scan when the trigger method is set to BySchedule.
	TaskIds []*int64 `json:"TaskIds,omitempty" xml:"TaskIds,omitempty" type:"Repeated"`
	// The trigger method for the data quality scan. Valid values:
	//
	// - ByManual: Triggered manually. This is the default value.
	//
	// - BySchedule: Triggered by a scheduled task instance.
	//
	// example:
	//
	// BySchedule
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateDataQualityScanRequestTrigger) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityScanRequestTrigger) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityScanRequestTrigger) GetTaskIds() []*int64 {
	return s.TaskIds
}

func (s *UpdateDataQualityScanRequestTrigger) GetType() *string {
	return s.Type
}

func (s *UpdateDataQualityScanRequestTrigger) SetTaskIds(v []*int64) *UpdateDataQualityScanRequestTrigger {
	s.TaskIds = v
	return s
}

func (s *UpdateDataQualityScanRequestTrigger) SetType(v string) *UpdateDataQualityScanRequestTrigger {
	s.Type = &v
	return s
}

func (s *UpdateDataQualityScanRequestTrigger) Validate() error {
	return dara.Validate(s)
}
