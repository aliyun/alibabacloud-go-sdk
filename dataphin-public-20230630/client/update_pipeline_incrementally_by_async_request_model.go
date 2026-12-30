// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePipelineIncrementallyByAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContext(v *UpdatePipelineIncrementallyByAsyncRequestContext) *UpdatePipelineIncrementallyByAsyncRequest
	GetContext() *UpdatePipelineIncrementallyByAsyncRequestContext
	SetOpTenantId(v int64) *UpdatePipelineIncrementallyByAsyncRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdatePipelineIncrementallyByAsyncRequest
	GetOpUserId() *string
	SetUpdateCommand(v *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) *UpdatePipelineIncrementallyByAsyncRequest
	GetUpdateCommand() *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand
}

type UpdatePipelineIncrementallyByAsyncRequest struct {
	// The request context information.
	//
	// This parameter is required.
	Context *UpdatePipelineIncrementallyByAsyncRequestContext `json:"Context,omitempty" xml:"Context,omitempty" type:"Struct"`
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
	UpdateCommand *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand `json:"UpdateCommand,omitempty" xml:"UpdateCommand,omitempty" type:"Struct"`
}

func (s UpdatePipelineIncrementallyByAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncRequest) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) GetContext() *UpdatePipelineIncrementallyByAsyncRequestContext {
	return s.Context
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) GetUpdateCommand() *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	return s.UpdateCommand
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) SetContext(v *UpdatePipelineIncrementallyByAsyncRequestContext) *UpdatePipelineIncrementallyByAsyncRequest {
	s.Context = v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) SetOpTenantId(v int64) *UpdatePipelineIncrementallyByAsyncRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) SetOpUserId(v string) *UpdatePipelineIncrementallyByAsyncRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) SetUpdateCommand(v *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) *UpdatePipelineIncrementallyByAsyncRequest {
	s.UpdateCommand = v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequest) Validate() error {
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

type UpdatePipelineIncrementallyByAsyncRequestContext struct {
	// The current operation environment. Valid values: DEV for the development environment, and PROD for the production environment.
	//
	// This parameter is required.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the project to which the task to be operated belongs. Workflows only support BASIC projects.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdatePipelineIncrementallyByAsyncRequestContext) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncRequestContext) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncRequestContext) GetEnv() *string {
	return s.Env
}

func (s *UpdatePipelineIncrementallyByAsyncRequestContext) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdatePipelineIncrementallyByAsyncRequestContext) SetEnv(v string) *UpdatePipelineIncrementallyByAsyncRequestContext {
	s.Env = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestContext) SetProjectId(v int64) *UpdatePipelineIncrementallyByAsyncRequestContext {
	s.ProjectId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestContext) Validate() error {
	return dara.Validate(s)
}

type UpdatePipelineIncrementallyByAsyncRequestUpdateCommand struct {
	// The description for this submission. Fill in this parameter when you submit the task.
	//
	// example:
	//
	// Adjust the daily scheduling time to 04:00
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The current configuration mode of the task. PIPELINE indicates graph mode, and JSON indicates script mode. This parameter is used only for verification. You cannot switch modes.
	//
	// example:
	//
	// PIPELINE
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// Used to locate the task and modify basic information. You must and can only specify one of PipelineId, FileId, and NodeId. You can specify NodeName and Directory at the same time. The Java parameter model is com.alibaba.dataphin.pipeline.common.facade.openapi.model.OANodeIncrementallyInfo.
	//
	// This parameter is required.
	NodeInfo *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo `json:"NodeInfo,omitempty" xml:"NodeInfo,omitempty" type:"Struct"`
	// The complete configuration in graph mode. If this parameter is not passed or both steps and hops are empty, the original graph is retained. As long as steps or hops are provided, the entire graph is replaced. Provide all the steps and hops to be retained at the same time. The Java model is com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAPipelineConfig.
	PipelineConfig *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig `json:"PipelineConfig,omitempty" xml:"PipelineConfig,omitempty" type:"Struct"`
	// Applicable only to integration pipelines in script mode. For workflows, use PipelineConfig. The complete JSON script string in script mode. It must contain the steps and order.hops arrays. After it is passed, the original script is replaced. You cannot pass a non-empty PipelineConfig at the same time.
	//
	// example:
	//
	// {"steps":[{"name":"read_orders","category":"reader","stepType":"mysql","parameter":{"table":"orders","column":["id"]}},{"name":"write_orders","category":"writer","stepType":"mysql","parameter":{"table":"orders_copy","column":["id"]}}],"order":{"hops":[{"from":"read_orders","to":"write_orders"}]}}
	PipelineJson *string `json:"PipelineJson,omitempty" xml:"PipelineJson,omitempty"`
	// Used only to verify the task type. The value must be the same as that of the original task. If this parameter is not passed, the original type is used. A value of 0 indicates offline integration. Values of 14, 15, and 16 indicate offline, real-time, and online workflows, respectively.
	//
	// example:
	//
	// 0
	PipelineType *int32 `json:"PipelineType,omitempty" xml:"PipelineType,omitempty"`
	// The JSON object string for scheduling configuration, where internal key names use lower camel case. For Java, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAScheduleConfig. Use incrementalBuilder() to set only the items to be changed, and then call build().toJsonString(). The regular builder() may bring in default values. Nested objects are merged by key, arrays are replaced as a whole, and null does not clear the original values. Omit this parameter when scheduling does not need to be modified. An empty object or an object containing only null will cause an error. You can modify only cronExpression within the same cycle. When switching cycles, you must specify both scheduleIntervalType and the matching cronExpression. For field combinations, see the operation description.
	//
	// example:
	//
	// {"cronExpression":"0 0 4 	- 	- ?"}
	ScheduleConfig *string `json:"ScheduleConfig,omitempty" xml:"ScheduleConfig,omitempty"`
	// The JSON object string for runtime settings. For Java, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAPipelineSetting. speed.concurrent is the concurrency. requiredResource.cpus and requiredResource.memoryInMb are the number of CPU cores and the memory size in MB, respectively. errorLimit.record is the threshold for the number of error records. sqlTimeout and noFlowTimeout are the SQL timeout and no-flow timeout in minutes, respectively. timeZone is the runtime zone. Objects are recursively merged by key, arrays are replaced as a whole, and null is ignored. Serialize only the keys to be modified, because the complete model may bring in default values.
	//
	// example:
	//
	// {"speed":{"concurrent":5}}
	Settings *string `json:"Settings,omitempty" xml:"Settings,omitempty"`
	// Specifies whether to submit the task. If this parameter is omitted or set to false, configuration changes only save the draft, and pure directory changes only move the task. If this parameter is set to true, the system verifies and submits the draft first, and then performs the directory move in this request. For dual-environment projects, you must still publish the task separately.
	//
	// example:
	//
	// false
	Submit *bool `json:"Submit,omitempty" xml:"Submit,omitempty"`
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetComment() *string {
	return s.Comment
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetMode() *string {
	return s.Mode
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetNodeInfo() *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo {
	return s.NodeInfo
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetPipelineConfig() *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig {
	return s.PipelineConfig
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetPipelineJson() *string {
	return s.PipelineJson
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetPipelineType() *int32 {
	return s.PipelineType
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetScheduleConfig() *string {
	return s.ScheduleConfig
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetSettings() *string {
	return s.Settings
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) GetSubmit() *bool {
	return s.Submit
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetComment(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.Comment = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetMode(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.Mode = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetNodeInfo(v *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.NodeInfo = v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetPipelineConfig(v *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.PipelineConfig = v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetPipelineJson(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.PipelineJson = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetPipelineType(v int32) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.PipelineType = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetScheduleConfig(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.ScheduleConfig = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetSettings(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.Settings = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) SetSubmit(v bool) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand {
	s.Submit = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommand) Validate() error {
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

type UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo struct {
	// The existing directory path to which the task is to be moved, such as /orders. If this parameter is not passed, the original directory is retained. You cannot pass an empty string. When you only move the task, specify one task identifier and Directory in NodeInfo. You can rename the task, modify the configuration, or submit the task at the same time. The system saves or submits the changes first, and then moves the task after success. If the move fails, the saved or submitted changes are not rolled back.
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

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) GetDirectory() *string {
	return s.Directory
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) GetFileId() *int64 {
	return s.FileId
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) GetNodeId() *string {
	return s.NodeId
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) GetNodeName() *string {
	return s.NodeName
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) GetPipelineId() *int64 {
	return s.PipelineId
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) SetDirectory(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo {
	s.Directory = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) SetFileId(v int64) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo {
	s.FileId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) SetNodeId(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo {
	s.NodeId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) SetNodeName(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo {
	s.NodeName = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) SetPipelineId(v int64) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo {
	s.PipelineId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandNodeInfo) Validate() error {
	return dara.Validate(s)
}

type UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig struct {
	// The complete list of directed hops. For the structure, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAHopConfig. Pass an empty array when there are no hops. Each hop must reference two different steps in the current Steps. Hops in the same direction cannot be duplicated.
	Hops []*UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops `json:"Hops,omitempty" xml:"Hops,omitempty" type:"Repeated"`
	// The complete list of steps, which must contain at least one step. Provide StepName, StepType, Key, and PluginConfig for each item. For Java, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAStepConfig. Call the pluginConfig(OABasePluginConfig) method of its constructor to generate the last three items from the same configuration object.
	Steps []*UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps `json:"Steps,omitempty" xml:"Steps,omitempty" type:"Repeated"`
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig) GetHops() []*UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops {
	return s.Hops
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig) GetSteps() []*UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps {
	return s.Steps
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig) SetHops(v []*UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig {
	s.Hops = v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig) SetSteps(v []*UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig {
	s.Steps = v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfig) Validate() error {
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

type UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops struct {
	// Used only for conditional distribution components. Fill in true for the hop taken when the condition is met, and false for the hop taken when the condition is not met. This parameter can be omitted for workflows.
	//
	// example:
	//
	// true
	SendTo *bool `json:"SendTo,omitempty" xml:"SendTo,omitempty"`
	// The start point of the hop. Fill in the StepName of the upstream step.
	//
	// example:
	//
	// read_orders
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The end point of the hop. Fill in the StepName of the downstream step.
	//
	// example:
	//
	// write_orders
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) GetSendTo() *bool {
	return s.SendTo
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) GetSource() *string {
	return s.Source
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) GetTarget() *string {
	return s.Target
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) SetSendTo(v bool) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops {
	s.SendTo = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) SetSource(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops {
	s.Source = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) SetTarget(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops {
	s.Target = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigHops) Validate() error {
	return dara.Validate(s)
}

type UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps struct {
	// The data distribution method when there are multiple downstream nodes. A value of true indicates round-robin distribution, and false indicates sending all data to each downstream node. For example, if 100 data records are distributed to two downstream nodes, the former receives 50 records each, and the latter receives 100 records each. Default value: true. This parameter can be omitted for workflows.
	//
	// example:
	//
	// true
	IsDistribute *bool `json:"IsDistribute,omitempty" xml:"IsDistribute,omitempty"`
	// The plugin identifier of the component or operator, which is obtained from com.alibaba.dataphin.pipeline.common.facade.openapi.model.plugin.OABasePluginConfig#stepKey(). For example, fill in mysqlinput for MySQL input and input for StepType. Fill in chinese_conversion for traditional and simplified Chinese conversion and text for StepType.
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
	// The name of the step, which must be unique in the current task regardless of case. The Source and Target of hops both reference the name here.
	//
	// example:
	//
	// read_orders
	StepName *string `json:"StepName,omitempty" xml:"StepName,omitempty"`
	// The type of the step, which is obtained from com.alibaba.dataphin.pipeline.common.facade.openapi.model.plugin.OABasePluginConfig#stepType(). input indicates input, output indicates output, transform indicates transformation, and process indicates flow control. For workflows, fill in the operator type, such as text for text and image for images. For optional types, refer to com.alibaba.dataphin.pipeline.common.facade.openapi.model.OAStepConfig.OAStepType.
	//
	// example:
	//
	// input
	StepType *string `json:"StepType,omitempty" xml:"StepType,omitempty"`
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) GetIsDistribute() *bool {
	return s.IsDistribute
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) GetKey() *string {
	return s.Key
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) GetPluginConfig() *string {
	return s.PluginConfig
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) GetStepName() *string {
	return s.StepName
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) GetStepType() *string {
	return s.StepType
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) SetIsDistribute(v bool) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps {
	s.IsDistribute = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) SetKey(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps {
	s.Key = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) SetPluginConfig(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps {
	s.PluginConfig = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) SetStepName(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps {
	s.StepName = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) SetStepType(v string) *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps {
	s.StepType = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncRequestUpdateCommandPipelineConfigSteps) Validate() error {
	return dara.Validate(s)
}
