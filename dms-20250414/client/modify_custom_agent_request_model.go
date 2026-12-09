// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCustomAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallbackConfig(v *ModifyCustomAgentRequestCallbackConfig) *ModifyCustomAgentRequest
	GetCallbackConfig() *ModifyCustomAgentRequestCallbackConfig
	SetCustomAgentId(v string) *ModifyCustomAgentRequest
	GetCustomAgentId() *string
	SetDMSUnit(v string) *ModifyCustomAgentRequest
	GetDMSUnit() *string
	SetDataJson(v string) *ModifyCustomAgentRequest
	GetDataJson() *string
	SetDescription(v string) *ModifyCustomAgentRequest
	GetDescription() *string
	SetExecutionConfig(v *ModifyCustomAgentRequestExecutionConfig) *ModifyCustomAgentRequest
	GetExecutionConfig() *ModifyCustomAgentRequestExecutionConfig
	SetInstruction(v string) *ModifyCustomAgentRequest
	GetInstruction() *string
	SetKnowledge(v string) *ModifyCustomAgentRequest
	GetKnowledge() *string
	SetKnowledgeConfigList(v []*ModifyCustomAgentRequestKnowledgeConfigList) *ModifyCustomAgentRequest
	GetKnowledgeConfigList() []*ModifyCustomAgentRequestKnowledgeConfigList
	SetKnowledgeSemanticConfigList(v []*ModifyCustomAgentRequestKnowledgeSemanticConfigList) *ModifyCustomAgentRequest
	GetKnowledgeSemanticConfigList() []*ModifyCustomAgentRequestKnowledgeSemanticConfigList
	SetName(v string) *ModifyCustomAgentRequest
	GetName() *string
	SetOntologyConfigList(v []*ModifyCustomAgentRequestOntologyConfigList) *ModifyCustomAgentRequest
	GetOntologyConfigList() []*ModifyCustomAgentRequestOntologyConfigList
	SetRecommendQuestionList(v []*string) *ModifyCustomAgentRequest
	GetRecommendQuestionList() []*string
	SetRelatedSessionId(v string) *ModifyCustomAgentRequest
	GetRelatedSessionId() *string
	SetScheduleTaskConfig(v *ModifyCustomAgentRequestScheduleTaskConfig) *ModifyCustomAgentRequest
	GetScheduleTaskConfig() *ModifyCustomAgentRequestScheduleTaskConfig
	SetTextReportConfig(v string) *ModifyCustomAgentRequest
	GetTextReportConfig() *string
	SetUserSpecifiedSkillList(v []*string) *ModifyCustomAgentRequest
	GetUserSpecifiedSkillList() []*string
	SetWebReportConfig(v string) *ModifyCustomAgentRequest
	GetWebReportConfig() *string
	SetWebReportTheme(v string) *ModifyCustomAgentRequest
	GetWebReportTheme() *string
	SetWorkspaceId(v string) *ModifyCustomAgentRequest
	GetWorkspaceId() *string
}

type ModifyCustomAgentRequest struct {
	// The callback feature configuration.
	CallbackConfig *ModifyCustomAgentRequestCallbackConfig `json:"CallbackConfig,omitempty" xml:"CallbackConfig,omitempty" type:"Struct"`
	// The custom agent ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ca-4y3ca4khkcu**********ysf
	CustomAgentId *string `json:"CustomAgentId,omitempty" xml:"CustomAgentId,omitempty"`
	// The current DMS unit.
	//
	// example:
	//
	// cn-hangzhou
	DMSUnit *string `json:"DMSUnit,omitempty" xml:"DMSUnit,omitempty"`
	// The specified data scope in **JSON character string format**.
	//
	// - General parameter description:
	//
	//   - tableFlag: true indicates a specified data scope.
	//
	//   - scope: personal is a fixed value.
	//
	//   - personal: parameters for file and database types.
	//
	// **File type**, pass parameters in the following format:
	//
	// - DataSourceType: remote_data_center is a fixed value.
	//
	// - FileId: the file ID.
	//
	// - Database: the database name returned by the ListDataCenterTable operation, which is usually the file name.
	//
	// - Tables: the table names returned by the ListDataCenterTable operation.
	//
	// - TableIds: the table IDs returned by the ListDataCenterTable operation.
	//
	// - RegionId: the current region.
	//
	// ```
	//
	// {
	//
	//   "tableFlag": true,
	//
	//   "scope": "personal",
	//
	//   "personal": {
	//
	//     "DataSourceType": "remote_data_center",
	//
	//     "FileId": "f-f0jksn001ibmkoo********6v2zn6",
	//
	//     "Database": "diamonds.csv",
	//
	//     "Tables": [
	//
	//       "diamonds"
	//
	//     ],
	//
	//     "TableIds": [
	//
	//       "35hfn94pxl********50pi"
	//
	//     ],
	//
	//     "RegionId": "cn-hangzhou"
	//
	//   }
	//
	// }
	//
	// ```
	//
	// **Database type**, pass parameters in the following format:
	//
	// - DataSourceType: database is a fixed value.
	//
	// - DmsInstanceId: the DMS instance ID returned by the data center operation.
	//
	// - DmsDatabaseId: the DMS database ID returned by the data center operation.
	//
	// - FileId: the instance name (deprecated).
	//
	// - DbName: the database name returned by the data center operation.
	//
	// - Database: the database name returned by the data center operation.
	//
	// - Tables: the table names returned by the data center operation.
	//
	// - TableIds: the table IDs returned by the data center operation.
	//
	// - Engine: the engine type (mysql, postgresql).
	//
	// - RegionId: the current region.
	//
	// ```
	//
	// {
	//
	//   "tableFlag": true,
	//
	//   "scope": "personal",
	//
	//   "personal": {
	//
	//     "DataSourceType": "database",
	//
	//     "DmsInstanceId": "284***8",
	//
	//     "DmsDatabaseId": "769***45",
	//
	//     "FileId": "pgm-bp15095e*******6t",
	//
	//     "DbName": "pg_catalog",
	//
	//     "Database": "pg_catalog",
	//
	//     "Tables": [
	//
	//       "pg_aggregate"
	//
	//     ],
	//
	//     "TableIds": [
	//
	//       "5263****31"
	//
	//     ],
	//
	//     "Engine": "postgresql",
	//
	//     "RegionId": "cn-hangzhou"
	//
	//   }
	//
	// }
	//
	// ```
	//
	// example:
	//
	// {
	//
	//   "tableFlag" : true,
	//
	//   "scope" : "personal",
	//
	//   "personal" : {
	//
	//     "DataSourceType" : "remote_data_center",
	//
	//     "FileId" : "f-5qlrwaw10********s3gpw1z",
	//
	//     "Database" : "Test table******.xlsx",
	//
	//     "Tables" : [ "Sheet1" ],
	//
	//     "TableIds" : [ "******" ],
	//
	//     "RegionId" : "cn-hangzhou"
	//
	//   }
	//
	// }
	DataJson *string `json:"DataJson,omitempty" xml:"DataJson,omitempty"`
	// The description of the custom agent.
	//
	// example:
	//
	// Agent test description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The execution configuration.
	ExecutionConfig *ModifyCustomAgentRequestExecutionConfig `json:"ExecutionConfig,omitempty" xml:"ExecutionConfig,omitempty" type:"Struct"`
	// The instructions.
	//
	// - Input limit: up to 10,000 characters.
	//
	// example:
	//
	// Analysis framework:
	//
	// 1. Monitor core metrics (GMV, order volume, UV, conversion rate) on a daily, weekly, and monthly basis to analyze trend changes and year-over-year or month-over-month fluctuations.
	//
	// 2. Segment by new and existing customers, channels, and regions to identify growth drivers and weaknesses.
	//
	// 3. Conduct funnel analysis based on user behavior paths (browse -> add to cart -> pay) to locate churn points
	Instruction *string `json:"Instruction,omitempty" xml:"Instruction,omitempty"`
	// The knowledge.
	//
	// - Input limit: up to 10,000 characters.
	//
	// example:
	//
	// Core metric definitions:
	//
	// 1. GMV (Gross Merchandise Volume) refers to the total order amount, including both successfully paid and unpaid orders.
	//
	// 2. Order volume is the number of valid orders placed per day.
	//
	// 3. UV (Unique Visitors) refers to the number of deduplicated users visiting the website or app.
	//
	// 4. Conversion rate = paid orders / UV, reflecting the traffic conversion efficiency
	Knowledge *string `json:"Knowledge,omitempty" xml:"Knowledge,omitempty"`
	// The external knowledge bases.
	KnowledgeConfigList []*ModifyCustomAgentRequestKnowledgeConfigList `json:"KnowledgeConfigList,omitempty" xml:"KnowledgeConfigList,omitempty" type:"Repeated"`
	// The knowledge semantic configuration list.
	KnowledgeSemanticConfigList []*ModifyCustomAgentRequestKnowledgeSemanticConfigList `json:"KnowledgeSemanticConfigList,omitempty" xml:"KnowledgeSemanticConfigList,omitempty" type:"Repeated"`
	// The name of the custom agent.
	//
	// example:
	//
	// Agent test name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ontology configuration list.
	OntologyConfigList []*ModifyCustomAgentRequestOntologyConfigList `json:"OntologyConfigList,omitempty" xml:"OntologyConfigList,omitempty" type:"Repeated"`
	// The list of recommended questions.
	//
	// - You can configure up to 10 recommended questions.
	RecommendQuestionList []*string `json:"RecommendQuestionList,omitempty" xml:"RecommendQuestionList,omitempty" type:"Repeated"`
	// The ID of the referenced historical session.
	//
	// example:
	//
	// ski-sldk8v******3owd
	RelatedSessionId *string `json:"RelatedSessionId,omitempty" xml:"RelatedSessionId,omitempty"`
	// The scheduled task configuration.
	ScheduleTaskConfig *ModifyCustomAgentRequestScheduleTaskConfig `json:"ScheduleTaskConfig,omitempty" xml:"ScheduleTaskConfig,omitempty" type:"Struct"`
	// The text report format.
	//
	//  - Input limit: up to 10,000 characters.
	//
	// example:
	//
	// The text report requires that all numbers be spelled out as words instead of using Arabic numerals
	TextReportConfig *string `json:"TextReportConfig,omitempty" xml:"TextReportConfig,omitempty"`
	// The list of user-specified skills.
	UserSpecifiedSkillList []*string `json:"UserSpecifiedSkillList,omitempty" xml:"UserSpecifiedSkillList,omitempty" type:"Repeated"`
	// The web report format.
	//
	// - Input limit: up to 50,000 characters.
	//
	// example:
	//
	// The web report requires that all numbers be spelled out as words instead of using Arabic numerals
	WebReportConfig *string `json:"WebReportConfig,omitempty" xml:"WebReportConfig,omitempty"`
	// The web report theme. Valid values:
	//
	// - default: default
	//
	// - journal: journal
	//
	// - legacy: legacy
	//
	// - neobrutalism: neobrutalism
	//
	// - infographic: infographic
	//
	// example:
	//
	// default
	WebReportTheme *string `json:"WebReportTheme,omitempty" xml:"WebReportTheme,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 56kv1pvl9uvt9**********bb
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ModifyCustomAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyCustomAgentRequest) GoString() string {
	return s.String()
}

func (s *ModifyCustomAgentRequest) GetCallbackConfig() *ModifyCustomAgentRequestCallbackConfig {
	return s.CallbackConfig
}

func (s *ModifyCustomAgentRequest) GetCustomAgentId() *string {
	return s.CustomAgentId
}

func (s *ModifyCustomAgentRequest) GetDMSUnit() *string {
	return s.DMSUnit
}

func (s *ModifyCustomAgentRequest) GetDataJson() *string {
	return s.DataJson
}

func (s *ModifyCustomAgentRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyCustomAgentRequest) GetExecutionConfig() *ModifyCustomAgentRequestExecutionConfig {
	return s.ExecutionConfig
}

func (s *ModifyCustomAgentRequest) GetInstruction() *string {
	return s.Instruction
}

func (s *ModifyCustomAgentRequest) GetKnowledge() *string {
	return s.Knowledge
}

func (s *ModifyCustomAgentRequest) GetKnowledgeConfigList() []*ModifyCustomAgentRequestKnowledgeConfigList {
	return s.KnowledgeConfigList
}

func (s *ModifyCustomAgentRequest) GetKnowledgeSemanticConfigList() []*ModifyCustomAgentRequestKnowledgeSemanticConfigList {
	return s.KnowledgeSemanticConfigList
}

func (s *ModifyCustomAgentRequest) GetName() *string {
	return s.Name
}

func (s *ModifyCustomAgentRequest) GetOntologyConfigList() []*ModifyCustomAgentRequestOntologyConfigList {
	return s.OntologyConfigList
}

func (s *ModifyCustomAgentRequest) GetRecommendQuestionList() []*string {
	return s.RecommendQuestionList
}

func (s *ModifyCustomAgentRequest) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *ModifyCustomAgentRequest) GetScheduleTaskConfig() *ModifyCustomAgentRequestScheduleTaskConfig {
	return s.ScheduleTaskConfig
}

func (s *ModifyCustomAgentRequest) GetTextReportConfig() *string {
	return s.TextReportConfig
}

func (s *ModifyCustomAgentRequest) GetUserSpecifiedSkillList() []*string {
	return s.UserSpecifiedSkillList
}

func (s *ModifyCustomAgentRequest) GetWebReportConfig() *string {
	return s.WebReportConfig
}

func (s *ModifyCustomAgentRequest) GetWebReportTheme() *string {
	return s.WebReportTheme
}

func (s *ModifyCustomAgentRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ModifyCustomAgentRequest) SetCallbackConfig(v *ModifyCustomAgentRequestCallbackConfig) *ModifyCustomAgentRequest {
	s.CallbackConfig = v
	return s
}

func (s *ModifyCustomAgentRequest) SetCustomAgentId(v string) *ModifyCustomAgentRequest {
	s.CustomAgentId = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetDMSUnit(v string) *ModifyCustomAgentRequest {
	s.DMSUnit = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetDataJson(v string) *ModifyCustomAgentRequest {
	s.DataJson = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetDescription(v string) *ModifyCustomAgentRequest {
	s.Description = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetExecutionConfig(v *ModifyCustomAgentRequestExecutionConfig) *ModifyCustomAgentRequest {
	s.ExecutionConfig = v
	return s
}

func (s *ModifyCustomAgentRequest) SetInstruction(v string) *ModifyCustomAgentRequest {
	s.Instruction = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetKnowledge(v string) *ModifyCustomAgentRequest {
	s.Knowledge = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetKnowledgeConfigList(v []*ModifyCustomAgentRequestKnowledgeConfigList) *ModifyCustomAgentRequest {
	s.KnowledgeConfigList = v
	return s
}

func (s *ModifyCustomAgentRequest) SetKnowledgeSemanticConfigList(v []*ModifyCustomAgentRequestKnowledgeSemanticConfigList) *ModifyCustomAgentRequest {
	s.KnowledgeSemanticConfigList = v
	return s
}

func (s *ModifyCustomAgentRequest) SetName(v string) *ModifyCustomAgentRequest {
	s.Name = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetOntologyConfigList(v []*ModifyCustomAgentRequestOntologyConfigList) *ModifyCustomAgentRequest {
	s.OntologyConfigList = v
	return s
}

func (s *ModifyCustomAgentRequest) SetRecommendQuestionList(v []*string) *ModifyCustomAgentRequest {
	s.RecommendQuestionList = v
	return s
}

func (s *ModifyCustomAgentRequest) SetRelatedSessionId(v string) *ModifyCustomAgentRequest {
	s.RelatedSessionId = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetScheduleTaskConfig(v *ModifyCustomAgentRequestScheduleTaskConfig) *ModifyCustomAgentRequest {
	s.ScheduleTaskConfig = v
	return s
}

func (s *ModifyCustomAgentRequest) SetTextReportConfig(v string) *ModifyCustomAgentRequest {
	s.TextReportConfig = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetUserSpecifiedSkillList(v []*string) *ModifyCustomAgentRequest {
	s.UserSpecifiedSkillList = v
	return s
}

func (s *ModifyCustomAgentRequest) SetWebReportConfig(v string) *ModifyCustomAgentRequest {
	s.WebReportConfig = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetWebReportTheme(v string) *ModifyCustomAgentRequest {
	s.WebReportTheme = &v
	return s
}

func (s *ModifyCustomAgentRequest) SetWorkspaceId(v string) *ModifyCustomAgentRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ModifyCustomAgentRequest) Validate() error {
	if s.CallbackConfig != nil {
		if err := s.CallbackConfig.Validate(); err != nil {
			return err
		}
	}
	if s.ExecutionConfig != nil {
		if err := s.ExecutionConfig.Validate(); err != nil {
			return err
		}
	}
	if s.KnowledgeConfigList != nil {
		for _, item := range s.KnowledgeConfigList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.KnowledgeSemanticConfigList != nil {
		for _, item := range s.KnowledgeSemanticConfigList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OntologyConfigList != nil {
		for _, item := range s.OntologyConfigList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ScheduleTaskConfig != nil {
		if err := s.ScheduleTaskConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModifyCustomAgentRequestCallbackConfig struct {
	// The parameters to invoke the callback tool.
	//
	// example:
	//
	// {"ID":"test"}
	CallbackArgs *string `json:"CallbackArgs,omitempty" xml:"CallbackArgs,omitempty"`
	// The prompt for generating parameters to invoke the callback tool.
	//
	// example:
	//
	// send web report to 123456@163.com
	CallbackPrompt *string `json:"CallbackPrompt,omitempty" xml:"CallbackPrompt,omitempty"`
	// The timing to invoke the callback tool.
	//
	// example:
	//
	// 0
	CallbackTime *int32 `json:"CallbackTime,omitempty" xml:"CallbackTime,omitempty"`
	// The callback tool identifier.
	//
	// example:
	//
	// Mcp serverId (6te...g7a)
	ToolId *string `json:"ToolId,omitempty" xml:"ToolId,omitempty"`
	// The callback tool type.
	//
	// example:
	//
	// Mcp
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifyCustomAgentRequestCallbackConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyCustomAgentRequestCallbackConfig) GoString() string {
	return s.String()
}

func (s *ModifyCustomAgentRequestCallbackConfig) GetCallbackArgs() *string {
	return s.CallbackArgs
}

func (s *ModifyCustomAgentRequestCallbackConfig) GetCallbackPrompt() *string {
	return s.CallbackPrompt
}

func (s *ModifyCustomAgentRequestCallbackConfig) GetCallbackTime() *int32 {
	return s.CallbackTime
}

func (s *ModifyCustomAgentRequestCallbackConfig) GetToolId() *string {
	return s.ToolId
}

func (s *ModifyCustomAgentRequestCallbackConfig) GetType() *string {
	return s.Type
}

func (s *ModifyCustomAgentRequestCallbackConfig) SetCallbackArgs(v string) *ModifyCustomAgentRequestCallbackConfig {
	s.CallbackArgs = &v
	return s
}

func (s *ModifyCustomAgentRequestCallbackConfig) SetCallbackPrompt(v string) *ModifyCustomAgentRequestCallbackConfig {
	s.CallbackPrompt = &v
	return s
}

func (s *ModifyCustomAgentRequestCallbackConfig) SetCallbackTime(v int32) *ModifyCustomAgentRequestCallbackConfig {
	s.CallbackTime = &v
	return s
}

func (s *ModifyCustomAgentRequestCallbackConfig) SetToolId(v string) *ModifyCustomAgentRequestCallbackConfig {
	s.ToolId = &v
	return s
}

func (s *ModifyCustomAgentRequestCallbackConfig) SetType(v string) *ModifyCustomAgentRequestCallbackConfig {
	s.Type = &v
	return s
}

func (s *ModifyCustomAgentRequestCallbackConfig) Validate() error {
	return dara.Validate(s)
}

type ModifyCustomAgentRequestExecutionConfig struct {
	// The tendency of the agent to ask follow-up questions to clarify requirements. **This parameter takes effect only when SkipAskHuman is set to false and SkipPlan is set to false**. Valid values: [0, 1].
	//
	// The following are descriptions of some tendency values:
	//
	// - 0.0: Do not ask questions at all. The agent does not ask the user any questions, skips confirmation after generating the plan, and executes it directly.
	//
	// - 0.1: Confirm the plan only. The agent confirms the generated plan only once and does not ask additional questions about requirements or details.
	//
	// - 0.4: Ask questions when the task is blocked. The agent handles the task autonomously by default and asks questions only when the task cannot proceed or be completed.
	//
	// - 0.7: Ask questions when key criteria are uncertain. The agent proactively asks questions when there are critical ambiguities in the goals, scope, business criteria, or acceptance standards.
	//
	// - 1.0: Fully align throughout the process. The agent proactively clarifies requirements during planning and execution, and continuously confirms when encountering important ambiguities, assumptions, or solution branches.
	//
	// example:
	//
	// 1.0
	ClarificationTendency *float64 `json:"ClarificationTendency,omitempty" xml:"ClarificationTendency,omitempty"`
	// Specifies whether to prohibit appending data sources in the session.
	//
	// example:
	//
	// true
	ForbiddenAppendDataSource *bool `json:"ForbiddenAppendDataSource,omitempty" xml:"ForbiddenAppendDataSource,omitempty"`
	// Specifies whether to disable user inquiries during the process.
	//
	// example:
	//
	// true
	SkipAskHuman *bool `json:"SkipAskHuman,omitempty" xml:"SkipAskHuman,omitempty"`
	// Specifies whether to skip the plan confirmation step.
	//
	// example:
	//
	// true
	SkipPlan *bool `json:"SkipPlan,omitempty" xml:"SkipPlan,omitempty"`
	// Specifies whether to skip all SQL confirmations.
	//
	// example:
	//
	// true
	SkipSqlConfirm *bool `json:"SkipSqlConfirm,omitempty" xml:"SkipSqlConfirm,omitempty"`
	// Specifies whether to skip the web report generation confirmation.
	//
	// example:
	//
	// true
	SkipWebReportConfirm *bool `json:"SkipWebReportConfirm,omitempty" xml:"SkipWebReportConfirm,omitempty"`
}

func (s ModifyCustomAgentRequestExecutionConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyCustomAgentRequestExecutionConfig) GoString() string {
	return s.String()
}

func (s *ModifyCustomAgentRequestExecutionConfig) GetClarificationTendency() *float64 {
	return s.ClarificationTendency
}

func (s *ModifyCustomAgentRequestExecutionConfig) GetForbiddenAppendDataSource() *bool {
	return s.ForbiddenAppendDataSource
}

func (s *ModifyCustomAgentRequestExecutionConfig) GetSkipAskHuman() *bool {
	return s.SkipAskHuman
}

func (s *ModifyCustomAgentRequestExecutionConfig) GetSkipPlan() *bool {
	return s.SkipPlan
}

func (s *ModifyCustomAgentRequestExecutionConfig) GetSkipSqlConfirm() *bool {
	return s.SkipSqlConfirm
}

func (s *ModifyCustomAgentRequestExecutionConfig) GetSkipWebReportConfirm() *bool {
	return s.SkipWebReportConfirm
}

func (s *ModifyCustomAgentRequestExecutionConfig) SetClarificationTendency(v float64) *ModifyCustomAgentRequestExecutionConfig {
	s.ClarificationTendency = &v
	return s
}

func (s *ModifyCustomAgentRequestExecutionConfig) SetForbiddenAppendDataSource(v bool) *ModifyCustomAgentRequestExecutionConfig {
	s.ForbiddenAppendDataSource = &v
	return s
}

func (s *ModifyCustomAgentRequestExecutionConfig) SetSkipAskHuman(v bool) *ModifyCustomAgentRequestExecutionConfig {
	s.SkipAskHuman = &v
	return s
}

func (s *ModifyCustomAgentRequestExecutionConfig) SetSkipPlan(v bool) *ModifyCustomAgentRequestExecutionConfig {
	s.SkipPlan = &v
	return s
}

func (s *ModifyCustomAgentRequestExecutionConfig) SetSkipSqlConfirm(v bool) *ModifyCustomAgentRequestExecutionConfig {
	s.SkipSqlConfirm = &v
	return s
}

func (s *ModifyCustomAgentRequestExecutionConfig) SetSkipWebReportConfirm(v bool) *ModifyCustomAgentRequestExecutionConfig {
	s.SkipWebReportConfirm = &v
	return s
}

func (s *ModifyCustomAgentRequestExecutionConfig) Validate() error {
	return dara.Validate(s)
}

type ModifyCustomAgentRequestKnowledgeConfigList struct {
	// The access type. If you do not specify this parameter, the default value is mcp. Valid values:
	//
	// - mcp: Access through MCP. You must pass the McpServerId parameter.
	//
	// - dms_kb: Access through DMS knowledge base. You must pass the KbUuid parameter.
	//
	// example:
	//
	// mcp
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The knowledge base ID.
	//
	// example:
	//
	// kb-HZ-6anhdzx7hddf9*******obx
	KbUuid *string `json:"KbUuid,omitempty" xml:"KbUuid,omitempty"`
	// The ID of the MCP server.
	//
	// example:
	//
	// nhdpt9adf6ac**********ca
	McpServerId *string `json:"McpServerId,omitempty" xml:"McpServerId,omitempty"`
}

func (s ModifyCustomAgentRequestKnowledgeConfigList) String() string {
	return dara.Prettify(s)
}

func (s ModifyCustomAgentRequestKnowledgeConfigList) GoString() string {
	return s.String()
}

func (s *ModifyCustomAgentRequestKnowledgeConfigList) GetAccessType() *string {
	return s.AccessType
}

func (s *ModifyCustomAgentRequestKnowledgeConfigList) GetKbUuid() *string {
	return s.KbUuid
}

func (s *ModifyCustomAgentRequestKnowledgeConfigList) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *ModifyCustomAgentRequestKnowledgeConfigList) SetAccessType(v string) *ModifyCustomAgentRequestKnowledgeConfigList {
	s.AccessType = &v
	return s
}

func (s *ModifyCustomAgentRequestKnowledgeConfigList) SetKbUuid(v string) *ModifyCustomAgentRequestKnowledgeConfigList {
	s.KbUuid = &v
	return s
}

func (s *ModifyCustomAgentRequestKnowledgeConfigList) SetMcpServerId(v string) *ModifyCustomAgentRequestKnowledgeConfigList {
	s.McpServerId = &v
	return s
}

func (s *ModifyCustomAgentRequestKnowledgeConfigList) Validate() error {
	return dara.Validate(s)
}

type ModifyCustomAgentRequestKnowledgeSemanticConfigList struct {
	// The DMS database ID.
	//
	// example:
	//
	// 69305251
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The DMS instance ID.
	//
	// example:
	//
	// 2086427
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The knowledge UUID.
	//
	// example:
	//
	// 7ca8f50d78*****1f4b8410f02e87
	KnowledgeUuid *string `json:"KnowledgeUuid,omitempty" xml:"KnowledgeUuid,omitempty"`
	// The knowledge semantic type. Valid values:
	//
	// - sql_template: SQL template
	//
	// - ossie_model: Ossie semantic view
	//
	// example:
	//
	// sql_template
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifyCustomAgentRequestKnowledgeSemanticConfigList) String() string {
	return dara.Prettify(s)
}

func (s ModifyCustomAgentRequestKnowledgeSemanticConfigList) GoString() string {
	return s.String()
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) GetDbId() *string {
	return s.DbId
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) GetKnowledgeUuid() *string {
	return s.KnowledgeUuid
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) GetType() *string {
	return s.Type
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) SetDbId(v string) *ModifyCustomAgentRequestKnowledgeSemanticConfigList {
	s.DbId = &v
	return s
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) SetInstanceId(v string) *ModifyCustomAgentRequestKnowledgeSemanticConfigList {
	s.InstanceId = &v
	return s
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) SetKnowledgeUuid(v string) *ModifyCustomAgentRequestKnowledgeSemanticConfigList {
	s.KnowledgeUuid = &v
	return s
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) SetType(v string) *ModifyCustomAgentRequestKnowledgeSemanticConfigList {
	s.Type = &v
	return s
}

func (s *ModifyCustomAgentRequestKnowledgeSemanticConfigList) Validate() error {
	return dara.Validate(s)
}

type ModifyCustomAgentRequestOntologyConfigList struct {
	// The business space ID.
	//
	// example:
	//
	// sp_43bd****9ef
	BusinessSpaceId *string `json:"BusinessSpaceId,omitempty" xml:"BusinessSpaceId,omitempty"`
	// The ontology instance ID.
	//
	// example:
	//
	// 4z9dcgqhz*******t2bgu
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
	// The ontology knowledge space ID.
	//
	// example:
	//
	// sp_d2bbf****986
	KnowledgeSpaceId *string `json:"KnowledgeSpaceId,omitempty" xml:"KnowledgeSpaceId,omitempty"`
}

func (s ModifyCustomAgentRequestOntologyConfigList) String() string {
	return dara.Prettify(s)
}

func (s ModifyCustomAgentRequestOntologyConfigList) GoString() string {
	return s.String()
}

func (s *ModifyCustomAgentRequestOntologyConfigList) GetBusinessSpaceId() *string {
	return s.BusinessSpaceId
}

func (s *ModifyCustomAgentRequestOntologyConfigList) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *ModifyCustomAgentRequestOntologyConfigList) GetKnowledgeSpaceId() *string {
	return s.KnowledgeSpaceId
}

func (s *ModifyCustomAgentRequestOntologyConfigList) SetBusinessSpaceId(v string) *ModifyCustomAgentRequestOntologyConfigList {
	s.BusinessSpaceId = &v
	return s
}

func (s *ModifyCustomAgentRequestOntologyConfigList) SetInstanceUuid(v string) *ModifyCustomAgentRequestOntologyConfigList {
	s.InstanceUuid = &v
	return s
}

func (s *ModifyCustomAgentRequestOntologyConfigList) SetKnowledgeSpaceId(v string) *ModifyCustomAgentRequestOntologyConfigList {
	s.KnowledgeSpaceId = &v
	return s
}

func (s *ModifyCustomAgentRequestOntologyConfigList) Validate() error {
	return dara.Validate(s)
}

type ModifyCustomAgentRequestScheduleTaskConfig struct {
	// The cron expression for time-based scheduling.
	//
	// example:
	//
	// 0 0 0,1 ? 	- 1-7
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// The query for the scheduled task.
	//
	// example:
	//
	// Analyze this data and provide a brief report
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The ID of the referenced historical session.
	//
	// example:
	//
	// 4m24*****mg7j2v
	RelatedSessionId *string `json:"RelatedSessionId,omitempty" xml:"RelatedSessionId,omitempty"`
}

func (s ModifyCustomAgentRequestScheduleTaskConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyCustomAgentRequestScheduleTaskConfig) GoString() string {
	return s.String()
}

func (s *ModifyCustomAgentRequestScheduleTaskConfig) GetCronExpression() *string {
	return s.CronExpression
}

func (s *ModifyCustomAgentRequestScheduleTaskConfig) GetQuery() *string {
	return s.Query
}

func (s *ModifyCustomAgentRequestScheduleTaskConfig) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *ModifyCustomAgentRequestScheduleTaskConfig) SetCronExpression(v string) *ModifyCustomAgentRequestScheduleTaskConfig {
	s.CronExpression = &v
	return s
}

func (s *ModifyCustomAgentRequestScheduleTaskConfig) SetQuery(v string) *ModifyCustomAgentRequestScheduleTaskConfig {
	s.Query = &v
	return s
}

func (s *ModifyCustomAgentRequestScheduleTaskConfig) SetRelatedSessionId(v string) *ModifyCustomAgentRequestScheduleTaskConfig {
	s.RelatedSessionId = &v
	return s
}

func (s *ModifyCustomAgentRequestScheduleTaskConfig) Validate() error {
	return dara.Validate(s)
}
