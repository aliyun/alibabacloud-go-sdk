// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePipelineIncrementallyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContext(v *UpdatePipelineIncrementallyRequestContext) *UpdatePipelineIncrementallyRequest
	GetContext() *UpdatePipelineIncrementallyRequestContext
	SetOpTenantId(v int64) *UpdatePipelineIncrementallyRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdatePipelineIncrementallyRequest
	GetOpUserId() *string
	SetUpdateCommand(v *UpdatePipelineIncrementallyRequestUpdateCommand) *UpdatePipelineIncrementallyRequest
	GetUpdateCommand() *UpdatePipelineIncrementallyRequestUpdateCommand
}

type UpdatePipelineIncrementallyRequest struct {
	// The request context information.
	//
	// This parameter is required.
	Context *UpdatePipelineIncrementallyRequestContext `json:"Context,omitempty" xml:"Context,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the user who performs the operation.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Specifies the existing task and the content to be updated. Provide at least one actual change. Configurations that are not passed retain their original values.
	//
	// This parameter is required.
	UpdateCommand *UpdatePipelineIncrementallyRequestUpdateCommand `json:"UpdateCommand,omitempty" xml:"UpdateCommand,omitempty" type:"Struct"`
}

func (s UpdatePipelineIncrementallyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyRequest) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyRequest) GetContext() *UpdatePipelineIncrementallyRequestContext {
	return s.Context
}

func (s *UpdatePipelineIncrementallyRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdatePipelineIncrementallyRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdatePipelineIncrementallyRequest) GetUpdateCommand() *UpdatePipelineIncrementallyRequestUpdateCommand {
	return s.UpdateCommand
}

func (s *UpdatePipelineIncrementallyRequest) SetContext(v *UpdatePipelineIncrementallyRequestContext) *UpdatePipelineIncrementallyRequest {
	s.Context = v
	return s
}

func (s *UpdatePipelineIncrementallyRequest) SetOpTenantId(v int64) *UpdatePipelineIncrementallyRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequest) SetOpUserId(v string) *UpdatePipelineIncrementallyRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequest) SetUpdateCommand(v *UpdatePipelineIncrementallyRequestUpdateCommand) *UpdatePipelineIncrementallyRequest {
	s.UpdateCommand = v
	return s
}

func (s *UpdatePipelineIncrementallyRequest) Validate() error {
	if s.Context != nil {
		if err := s.Context.Validate(); err != nil {
			return err
		}
	}
	if s.UpdateCommand != nil {
		if err := s.UpdateCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdatePipelineIncrementallyRequestContext struct {
	// The current operation environment. Valid values: DEV: the development environment. PROD: the production environment.
	//
	// This parameter is required.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the project to which the task to be operated belongs. Workflows are supported only in BASIC projects.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdatePipelineIncrementallyRequestContext) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyRequestContext) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyRequestContext) GetEnv() *string {
	return s.Env
}

func (s *UpdatePipelineIncrementallyRequestContext) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdatePipelineIncrementallyRequestContext) SetEnv(v string) *UpdatePipelineIncrementallyRequestContext {
	s.Env = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestContext) SetProjectId(v int64) *UpdatePipelineIncrementallyRequestContext {
	s.ProjectId = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestContext) Validate() error {
	return dara.Validate(s)
}

type UpdatePipelineIncrementallyRequestUpdateCommand struct {
	// The description of the current submission. Fill in this parameter when you submit the task.
	//
	// example:
	//
	// Adjust the daily scheduling time to 04:00
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The current configuration mode of the task. Valid values: PIPELINE: graph mode. JSON: script mode. This parameter is used only for validation and cannot be used to switch modes.
	//
	// example:
	//
	// PIPELINE
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// Used to locate the task and modify basic information. You must and can only specify one of PipelineId, FileId, and NodeId. You can specify NodeName and Directory at the same time. The Java parameter model is com.alibaba.dataphin.pipeline.common.facade.openapi.model.OANodeIncrementallyInfo.
	//
	// This parameter is required.
	NodeInfo *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo `json:"NodeInfo,omitempty" xml:"NodeInfo,omitempty" type:"Struct"`
	// The complete configuration in graph mode. If this parameter is not passed or both steps and hops are empty, the original graph is retained. As long as steps or hops are provided, the entire graph is replaced. Provide all the steps and hops that you want to retain. The Java model is com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAPipelineConfig.
	PipelineConfig *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig `json:"PipelineConfig,omitempty" xml:"PipelineConfig,omitempty" type:"Struct"`
	// Applies only to integration pipelines in script mode. For workflows, use PipelineConfig. The complete JSON script string in script mode. It must contain the steps and order.hops arrays. After it is passed, it replaces the original script. You cannot pass a non-empty PipelineConfig at the same time.
	//
	// example:
	//
	// {"steps":[{"name":"read_orders","category":"reader","stepType":"mysql","parameter":{"table":"orders","column":["id"]}},{"name":"write_orders","category":"writer","stepType":"mysql","parameter":{"table":"orders_copy","column":["id"]}}],"order":{"hops":[{"from":"read_orders","to":"write_orders"}]}}
	PipelineJson *string `json:"PipelineJson,omitempty" xml:"PipelineJson,omitempty"`
	// Used only to validate the task type. The value must be the same as that of the original task. If this parameter is not passed, the original type is used. Valid values: 0: offline integration. 14, 15, and 16: offline, real-time, and online workflows, respectively.
	//
	// example:
	//
	// 0
	PipelineType *int32 `json:"PipelineType,omitempty" xml:"PipelineType,omitempty"`
	// The JSON object string of the scheduling configuration. Internal key names use lower camel case. For Java, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAScheduleConfig. Use incrementalBuilder() to set only the items to be changed, and then call build().toJsonString(). A regular builder() may bring in default values. Nested objects are merged by key, arrays are replaced as a whole, and null does not clear the original values. Omit this parameter if you do not need to modify the scheduling. An empty object or an object containing only null causes an error. Within the same cycle, you can modify only the cronExpression. When switching cycles, you must specify both scheduleIntervalType and the matching cronExpression. For field combinations, see the operation description.
	//
	// example:
	//
	// {"cronExpression":"0 0 4 	- 	- ?"}
	ScheduleConfig *string `json:"ScheduleConfig,omitempty" xml:"ScheduleConfig,omitempty"`
	// The JSON object string of the runtime settings. For Java, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAPipelineSetting. speed.concurrent is the concurrency. requiredResource.cpus and requiredResource.memoryInMb are the number of CPU cores and the memory size in MB, respectively. errorLimit.record is the threshold for the number of error records. sqlTimeout and noFlowTimeout are the SQL timeout and no-flow timeout in minutes, respectively. timeZone is the runtime time zone. Objects are recursively merged by key, arrays are replaced as a whole, and null is ignored. Serialize only the keys to be modified. The complete model may bring in default values.
	//
	// example:
	//
	// {"speed":{"concurrent":5}}
	Settings *string `json:"Settings,omitempty" xml:"Settings,omitempty"`
	// Specifies whether to submit the task. If this parameter is omitted or set to false, configuration changes only save the draft, and pure directory changes only move the task. If this parameter is set to true, the system validates and submits the draft first, and then performs the directory move in the current request. For dual-environment projects, you must still publish the task separately.
	//
	// example:
	//
	// false
	Submit *bool `json:"Submit,omitempty" xml:"Submit,omitempty"`
}

func (s UpdatePipelineIncrementallyRequestUpdateCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyRequestUpdateCommand) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetComment() *string {
	return s.Comment
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetMode() *string {
	return s.Mode
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetNodeInfo() *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo {
	return s.NodeInfo
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetPipelineConfig() *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig {
	return s.PipelineConfig
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetPipelineJson() *string {
	return s.PipelineJson
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetPipelineType() *int32 {
	return s.PipelineType
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetScheduleConfig() *string {
	return s.ScheduleConfig
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetSettings() *string {
	return s.Settings
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) GetSubmit() *bool {
	return s.Submit
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetComment(v string) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.Comment = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetMode(v string) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.Mode = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetNodeInfo(v *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.NodeInfo = v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetPipelineConfig(v *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.PipelineConfig = v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetPipelineJson(v string) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.PipelineJson = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetPipelineType(v int32) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.PipelineType = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetScheduleConfig(v string) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.ScheduleConfig = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetSettings(v string) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.Settings = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) SetSubmit(v bool) *UpdatePipelineIncrementallyRequestUpdateCommand {
	s.Submit = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommand) Validate() error {
	if s.NodeInfo != nil {
		if err := s.NodeInfo.Validate(); err != nil {
			return err
		}
	}
	if s.PipelineConfig != nil {
		if err := s.PipelineConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo struct {
	// The existing directory path to which the task is to be moved, such as /orders. If this parameter is not passed, the original directory is retained. You cannot pass an empty string. When you only move the task, specify a task identifier and Directory in NodeInfo. You can rename the task, modify the configuration, or submit the task at the same time. The system saves or submits the changes first, and then moves the task after the save or submission succeeds. If the move fails, the saved or submitted changes are not rolled back.
	//
	// example:
	//
	// /orders
	Directory *string `json:"Directory,omitempty" xml:"Directory,omitempty"`
	// The file ID corresponding to the task. This parameter is mutually exclusive with the other two task identifiers. Pass only one of the three.
	//
	// example:
	//
	// 23456
	FileId *int64 `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The scheduling node ID corresponding to the task. This parameter is mutually exclusive with the other two task identifiers. Pass only one of the three.
	//
	// example:
	//
	// n_12345
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The new name of the task. Omit this parameter if you do not change the name. You cannot pass an empty string.
	//
	// example:
	//
	// orders_daily
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The pipeline ID of the task. This parameter is mutually exclusive with the other two task identifiers. Pass only one of the three.
	//
	// example:
	//
	// 12345
	PipelineId *int64 `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
}

func (s UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) GetDirectory() *string {
	return s.Directory
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) GetFileId() *int64 {
	return s.FileId
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) GetNodeId() *string {
	return s.NodeId
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) GetNodeName() *string {
	return s.NodeName
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) GetPipelineId() *int64 {
	return s.PipelineId
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) SetDirectory(v string) *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo {
	s.Directory = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) SetFileId(v int64) *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo {
	s.FileId = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) SetNodeId(v string) *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo {
	s.NodeId = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) SetNodeName(v string) *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo {
	s.NodeName = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) SetPipelineId(v int64) *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo {
	s.PipelineId = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandNodeInfo) Validate() error {
	return dara.Validate(s)
}

type UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig struct {
	// The complete list of directed hops. For the structure, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAHopConfig. Pass an empty array if there are no hops. Each hop must reference two different steps in the current Steps. Hops in the same direction cannot be duplicated.
	Hops []*UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops `json:"Hops,omitempty" xml:"Hops,omitempty" type:"Repeated"`
	// The complete list of steps, which must contain at least one step. Provide StepName, StepType, Key, and PluginConfig for each step. For Java, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAStepConfig. Call the pluginConfig(OABasePluginConfig) method of its constructor to generate the last three items from the same configuration object.
	Steps []*UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps `json:"Steps,omitempty" xml:"Steps,omitempty" type:"Repeated"`
}

func (s UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig) GetHops() []*UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops {
	return s.Hops
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig) GetSteps() []*UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps {
	return s.Steps
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig) SetHops(v []*UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig {
	s.Hops = v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig) SetSteps(v []*UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig {
	s.Steps = v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfig) Validate() error {
	if s.Hops != nil {
		for _, item := range s.Hops {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Steps != nil {
		for _, item := range s.Steps {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops struct {
	// Used only for conditional distribution components. Enter true for the hop taken when the condition is met, and false for the hop taken when the condition is not met. This parameter can be omitted for workflows.
	//
	// example:
	//
	// true
	SendTo *bool `json:"SendTo,omitempty" xml:"SendTo,omitempty"`
	// The start point of the hop. Enter the StepName of the upstream step.
	//
	// example:
	//
	// read_orders
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The end point of the hop. Enter the StepName of the downstream step.
	//
	// example:
	//
	// write_orders
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
}

func (s UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) GetSendTo() *bool {
	return s.SendTo
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) GetSource() *string {
	return s.Source
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) GetTarget() *string {
	return s.Target
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) SetSendTo(v bool) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops {
	s.SendTo = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) SetSource(v string) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops {
	s.Source = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) SetTarget(v string) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops {
	s.Target = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigHops) Validate() error {
	return dara.Validate(s)
}

type UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps struct {
	// The data distribution method when there are multiple downstream nodes. Valid values: true: distributes data in turn. false: sends all data to each downstream node. For example, if 100 data records are distributed to two downstream nodes, the former method sends 50 records to each node, and the latter method sends 100 records to each node. Default value: true. This parameter can be omitted for workflows.
	//
	// example:
	//
	// true
	IsDistribute *bool `json:"IsDistribute,omitempty" xml:"IsDistribute,omitempty"`
	// The plugin identifier of the component or operator, which is obtained from com.alibaba.dataphin.pipeline.common.facade.openapi.model.plugin.OABasePluginConfig#stepKey(). For example, for MySQL input, enter mysqlinput and set StepType to input. For traditional and simplified Chinese conversion, enter chinese_conversion and set StepType to text.
	//
	// example:
	//
	// mysqlinput
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The complete configuration corresponding to Key, in the format of a JSON object string. For Java, refer to the specific subclass of com.alibaba.dataphin.pipeline.common.facade.openapi.model.plugin.OABasePluginConfig, and call toJsonString() after filling in the configuration. For MySQL input, use com.alibaba.dataphin.pipeline.common.facade.openapi.model.plugin.input.OAMysqlInputConfig, and fill in fields such as dsId, tables, and column based on the actual data source. For workflow operators, refer to the corresponding subclass of com.alibaba.dataphin.pipeline.common.facade.openapi.model.plugin.unstructured.BaseOAUnstructuredNeuronConfig.
	//
	// example:
	//
	// {"column":[{"name":"id","type":"BIGINT"}],"dataSourceCategory":"DATA_SOURCE","dsId":"123","multiTable":false,"prefix":"orders","tables":["orders"],"timeZoneFrom":"datasource"}
	PluginConfig *string `json:"PluginConfig,omitempty" xml:"PluginConfig,omitempty"`
	// The name of the step. The name must be unique in the current task regardless of case. The Source and Target of hops both reference the name here.
	//
	// example:
	//
	// read_orders
	StepName *string `json:"StepName,omitempty" xml:"StepName,omitempty"`
	// The type of the step, which is obtained from com.alibaba.dataphin.pipeline.common.facade.openapi.model.plugin.OABasePluginConfig#stepType(). Valid values: input: input. output: output. transform: transformation. process: flow control. For workflows, fill in the value based on the operator type. For example, text indicates text and image indicates image. For optional types, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAStepConfig.OAStepType.
	//
	// example:
	//
	// input
	StepType *string `json:"StepType,omitempty" xml:"StepType,omitempty"`
}

func (s UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) GetIsDistribute() *bool {
	return s.IsDistribute
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) GetKey() *string {
	return s.Key
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) GetPluginConfig() *string {
	return s.PluginConfig
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) GetStepName() *string {
	return s.StepName
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) GetStepType() *string {
	return s.StepType
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) SetIsDistribute(v bool) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps {
	s.IsDistribute = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) SetKey(v string) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps {
	s.Key = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) SetPluginConfig(v string) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps {
	s.PluginConfig = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) SetStepName(v string) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps {
	s.StepName = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) SetStepType(v string) *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps {
	s.StepType = &v
	return s
}

func (s *UpdatePipelineIncrementallyRequestUpdateCommandPipelineConfigSteps) Validate() error {
	return dara.Validate(s)
}
