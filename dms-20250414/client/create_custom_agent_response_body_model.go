// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateCustomAgentResponseBodyData) *CreateCustomAgentResponseBody
	GetData() *CreateCustomAgentResponseBodyData
	SetErrorCode(v string) *CreateCustomAgentResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *CreateCustomAgentResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *CreateCustomAgentResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateCustomAgentResponseBody
	GetSuccess() *bool
}

type CreateCustomAgentResponseBody struct {
	// The response struct.
	Data *CreateCustomAgentResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// success
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// Specified parameter Tid is not valid.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 67E910F2-4B62-5B0C-ACA3-7547695C****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - True: The request is successful.
	//
	// - False: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateCustomAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBody) GetData() *CreateCustomAgentResponseBodyData {
	return s.Data
}

func (s *CreateCustomAgentResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateCustomAgentResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *CreateCustomAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCustomAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateCustomAgentResponseBody) SetData(v *CreateCustomAgentResponseBodyData) *CreateCustomAgentResponseBody {
	s.Data = v
	return s
}

func (s *CreateCustomAgentResponseBody) SetErrorCode(v string) *CreateCustomAgentResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateCustomAgentResponseBody) SetErrorMessage(v string) *CreateCustomAgentResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *CreateCustomAgentResponseBody) SetRequestId(v string) *CreateCustomAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCustomAgentResponseBody) SetSuccess(v bool) *CreateCustomAgentResponseBody {
	s.Success = &v
	return s
}

func (s *CreateCustomAgentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCustomAgentResponseBodyData struct {
	// The type of the custom agent. Valid values:
	//
	// - Default: The system-built-in custom agent.
	//
	// - Common: The common custom agent.
	//
	// example:
	//
	// Common
	AgentType *string `json:"AgentType,omitempty" xml:"AgentType,omitempty"`
	// The ID of the primary Alibaba Cloud account.
	//
	// example:
	//
	// 16738266********
	AliyunParentUid *string `json:"AliyunParentUid,omitempty" xml:"AliyunParentUid,omitempty"`
	// The Alibaba Cloud account ID.
	//
	// example:
	//
	// 20372822********
	AliyunUid *string `json:"AliyunUid,omitempty" xml:"AliyunUid,omitempty"`
	// The callback feature configuration items.
	CallbackConfig *CreateCustomAgentResponseBodyDataCallbackConfig `json:"CallbackConfig,omitempty" xml:"CallbackConfig,omitempty" type:"Struct"`
	// The name of the creator.
	//
	// example:
	//
	// HaoY*****
	CreatorUserName *string `json:"CreatorUserName,omitempty" xml:"CreatorUserName,omitempty"`
	// The ID of the custom agent.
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
	// The specified data scope in JSON string format.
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
	// The current DMS unit.
	//
	// example:
	//
	// cn-hangzhou
	DmsUnit *string `json:"DmsUnit,omitempty" xml:"DmsUnit,omitempty"`
	// The execution configuration.
	ExecutionConfig *CreateCustomAgentResponseBodyDataExecutionConfig `json:"ExecutionConfig,omitempty" xml:"ExecutionConfig,omitempty" type:"Struct"`
	// The creation time.
	//
	// example:
	//
	// 2025-12-11T14:04:32.000+00:00
	GmtCreated *string `json:"GmtCreated,omitempty" xml:"GmtCreated,omitempty"`
	// The modification time.
	//
	// example:
	//
	// 2025-12-11T14:04:32.000+00:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The instruction.
	//
	// example:
	//
	// Analysis framework:
	//
	// 1. Monitor core metrics (GMV, order volume, UV, and conversion rate) on a daily, weekly, and monthly basis, and analyze trend changes and year-over-year or month-over-month fluctuations.
	//
	// 2. Segment data by new and existing customers, channels, and regions to identify growth drivers and weaknesses.
	//
	// 3. Conduct funnel analysis based on the user behavior path (browse -> add to cart -> pay) to locate churn points
	Instruction *string `json:"Instruction,omitempty" xml:"Instruction,omitempty"`
	// Specifies whether a scheduled task is configured.
	//
	// example:
	//
	// false
	IsScheduleTask *bool `json:"IsScheduleTask,omitempty" xml:"IsScheduleTask,omitempty"`
	// The knowledge.
	//
	// example:
	//
	// Core metric definitions:
	//
	// 1. GMV (Gross Merchandise Volume) refers to the total order amount, including both paid and unpaid orders.
	//
	// 2. Order volume refers to the number of valid orders placed per day.
	//
	// 3. UV (Unique Visitors) refers to the number of deduplicated users who visit the website or app.
	//
	// 4. Conversion rate = Number of paid orders / UV, which reflects the traffic conversion efficiency
	Knowledge *string `json:"Knowledge,omitempty" xml:"Knowledge,omitempty"`
	// The external knowledge bases.
	KnowledgeConfigList []*CreateCustomAgentResponseBodyDataKnowledgeConfigList `json:"KnowledgeConfigList,omitempty" xml:"KnowledgeConfigList,omitempty" type:"Repeated"`
	// The knowledge semantic configuration list.
	KnowledgeSemanticConfigList []*CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList `json:"KnowledgeSemanticConfigList,omitempty" xml:"KnowledgeSemanticConfigList,omitempty" type:"Repeated"`
	// The modifier.
	//
	// example:
	//
	// 20372822********
	Modifier *string `json:"Modifier,omitempty" xml:"Modifier,omitempty"`
	// The name of the modifier.
	//
	// example:
	//
	// HaoY*****
	ModifierUserName *string `json:"ModifierUserName,omitempty" xml:"ModifierUserName,omitempty"`
	// The name of the custom agent.
	//
	// example:
	//
	// Agent test name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The next run time of the scheduled task.
	//
	// - Timestamp format.
	//
	// example:
	//
	// 1767715200
	NextRuntime *int64 `json:"NextRuntime,omitempty" xml:"NextRuntime,omitempty"`
	// The offline time.
	//
	// example:
	//
	// 2025-12-11T14:04:32.000+00:00
	OfflineTime *string `json:"OfflineTime,omitempty" xml:"OfflineTime,omitempty"`
	// The ontology configuration list.
	OntologyConfigList []*CreateCustomAgentResponseBodyDataOntologyConfigList `json:"OntologyConfigList,omitempty" xml:"OntologyConfigList,omitempty" type:"Repeated"`
	// The list of recommended questions.
	//
	// - You can configure a maximum of 10 recommended questions.
	RecommendQuestionList []*string `json:"RecommendQuestionList,omitempty" xml:"RecommendQuestionList,omitempty" type:"Repeated"`
	// The region.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The ID of the referenced historical session.
	//
	// example:
	//
	// 99crainsjnv*******vynid
	RelatedSessionId *string `json:"RelatedSessionId,omitempty" xml:"RelatedSessionId,omitempty"`
	// The release time.
	//
	// example:
	//
	// 2025-12-11T14:04:32.000+00:00
	ReleaseTime *string `json:"ReleaseTime,omitempty" xml:"ReleaseTime,omitempty"`
	// The scheduled task configuration.
	ScheduleTaskConfig *CreateCustomAgentResponseBodyDataScheduleTaskConfig `json:"ScheduleTaskConfig,omitempty" xml:"ScheduleTaskConfig,omitempty" type:"Struct"`
	// The status of the custom agent.
	//
	// example:
	//
	// NEW
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The text report format.
	//
	// example:
	//
	// The text report requires that all numbers be written in Chinese characters instead of Arabic numerals
	TextReportConfig *string `json:"TextReportConfig,omitempty" xml:"TextReportConfig,omitempty"`
	// The list of user-specified skills.
	UserSpecifiedSkillList []*string `json:"UserSpecifiedSkillList,omitempty" xml:"UserSpecifiedSkillList,omitempty" type:"Repeated"`
	// The web report format.
	//
	// example:
	//
	// The web report requires that all numbers be written in Chinese characters instead of Arabic numerals
	WebReportConfig *string `json:"WebReportConfig,omitempty" xml:"WebReportConfig,omitempty"`
	// The web report theme. Valid values:
	//
	// - default: Default.
	//
	// - journal: Journal.
	//
	// - legacy: Legacy.
	//
	// - neobrutalism: Neobrutalism.
	//
	// - infographic: Infographic.
	//
	// example:
	//
	// default
	WebReportTheme *string `json:"WebReportTheme,omitempty" xml:"WebReportTheme,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 20923*****7291
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CreateCustomAgentResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyData) GetAgentType() *string {
	return s.AgentType
}

func (s *CreateCustomAgentResponseBodyData) GetAliyunParentUid() *string {
	return s.AliyunParentUid
}

func (s *CreateCustomAgentResponseBodyData) GetAliyunUid() *string {
	return s.AliyunUid
}

func (s *CreateCustomAgentResponseBodyData) GetCallbackConfig() *CreateCustomAgentResponseBodyDataCallbackConfig {
	return s.CallbackConfig
}

func (s *CreateCustomAgentResponseBodyData) GetCreatorUserName() *string {
	return s.CreatorUserName
}

func (s *CreateCustomAgentResponseBodyData) GetCustomAgentId() *string {
	return s.CustomAgentId
}

func (s *CreateCustomAgentResponseBodyData) GetDMSUnit() *string {
	return s.DMSUnit
}

func (s *CreateCustomAgentResponseBodyData) GetDataJson() *string {
	return s.DataJson
}

func (s *CreateCustomAgentResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *CreateCustomAgentResponseBodyData) GetDmsUnit() *string {
	return s.DmsUnit
}

func (s *CreateCustomAgentResponseBodyData) GetExecutionConfig() *CreateCustomAgentResponseBodyDataExecutionConfig {
	return s.ExecutionConfig
}

func (s *CreateCustomAgentResponseBodyData) GetGmtCreated() *string {
	return s.GmtCreated
}

func (s *CreateCustomAgentResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *CreateCustomAgentResponseBodyData) GetInstruction() *string {
	return s.Instruction
}

func (s *CreateCustomAgentResponseBodyData) GetIsScheduleTask() *bool {
	return s.IsScheduleTask
}

func (s *CreateCustomAgentResponseBodyData) GetKnowledge() *string {
	return s.Knowledge
}

func (s *CreateCustomAgentResponseBodyData) GetKnowledgeConfigList() []*CreateCustomAgentResponseBodyDataKnowledgeConfigList {
	return s.KnowledgeConfigList
}

func (s *CreateCustomAgentResponseBodyData) GetKnowledgeSemanticConfigList() []*CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	return s.KnowledgeSemanticConfigList
}

func (s *CreateCustomAgentResponseBodyData) GetModifier() *string {
	return s.Modifier
}

func (s *CreateCustomAgentResponseBodyData) GetModifierUserName() *string {
	return s.ModifierUserName
}

func (s *CreateCustomAgentResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CreateCustomAgentResponseBodyData) GetNextRuntime() *int64 {
	return s.NextRuntime
}

func (s *CreateCustomAgentResponseBodyData) GetOfflineTime() *string {
	return s.OfflineTime
}

func (s *CreateCustomAgentResponseBodyData) GetOntologyConfigList() []*CreateCustomAgentResponseBodyDataOntologyConfigList {
	return s.OntologyConfigList
}

func (s *CreateCustomAgentResponseBodyData) GetRecommendQuestionList() []*string {
	return s.RecommendQuestionList
}

func (s *CreateCustomAgentResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *CreateCustomAgentResponseBodyData) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *CreateCustomAgentResponseBodyData) GetReleaseTime() *string {
	return s.ReleaseTime
}

func (s *CreateCustomAgentResponseBodyData) GetScheduleTaskConfig() *CreateCustomAgentResponseBodyDataScheduleTaskConfig {
	return s.ScheduleTaskConfig
}

func (s *CreateCustomAgentResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CreateCustomAgentResponseBodyData) GetTextReportConfig() *string {
	return s.TextReportConfig
}

func (s *CreateCustomAgentResponseBodyData) GetUserSpecifiedSkillList() []*string {
	return s.UserSpecifiedSkillList
}

func (s *CreateCustomAgentResponseBodyData) GetWebReportConfig() *string {
	return s.WebReportConfig
}

func (s *CreateCustomAgentResponseBodyData) GetWebReportTheme() *string {
	return s.WebReportTheme
}

func (s *CreateCustomAgentResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateCustomAgentResponseBodyData) SetAgentType(v string) *CreateCustomAgentResponseBodyData {
	s.AgentType = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetAliyunParentUid(v string) *CreateCustomAgentResponseBodyData {
	s.AliyunParentUid = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetAliyunUid(v string) *CreateCustomAgentResponseBodyData {
	s.AliyunUid = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetCallbackConfig(v *CreateCustomAgentResponseBodyDataCallbackConfig) *CreateCustomAgentResponseBodyData {
	s.CallbackConfig = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetCreatorUserName(v string) *CreateCustomAgentResponseBodyData {
	s.CreatorUserName = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetCustomAgentId(v string) *CreateCustomAgentResponseBodyData {
	s.CustomAgentId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetDMSUnit(v string) *CreateCustomAgentResponseBodyData {
	s.DMSUnit = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetDataJson(v string) *CreateCustomAgentResponseBodyData {
	s.DataJson = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetDescription(v string) *CreateCustomAgentResponseBodyData {
	s.Description = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetDmsUnit(v string) *CreateCustomAgentResponseBodyData {
	s.DmsUnit = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetExecutionConfig(v *CreateCustomAgentResponseBodyDataExecutionConfig) *CreateCustomAgentResponseBodyData {
	s.ExecutionConfig = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetGmtCreated(v string) *CreateCustomAgentResponseBodyData {
	s.GmtCreated = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetGmtModified(v string) *CreateCustomAgentResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetInstruction(v string) *CreateCustomAgentResponseBodyData {
	s.Instruction = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetIsScheduleTask(v bool) *CreateCustomAgentResponseBodyData {
	s.IsScheduleTask = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetKnowledge(v string) *CreateCustomAgentResponseBodyData {
	s.Knowledge = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetKnowledgeConfigList(v []*CreateCustomAgentResponseBodyDataKnowledgeConfigList) *CreateCustomAgentResponseBodyData {
	s.KnowledgeConfigList = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetKnowledgeSemanticConfigList(v []*CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) *CreateCustomAgentResponseBodyData {
	s.KnowledgeSemanticConfigList = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetModifier(v string) *CreateCustomAgentResponseBodyData {
	s.Modifier = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetModifierUserName(v string) *CreateCustomAgentResponseBodyData {
	s.ModifierUserName = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetName(v string) *CreateCustomAgentResponseBodyData {
	s.Name = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetNextRuntime(v int64) *CreateCustomAgentResponseBodyData {
	s.NextRuntime = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetOfflineTime(v string) *CreateCustomAgentResponseBodyData {
	s.OfflineTime = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetOntologyConfigList(v []*CreateCustomAgentResponseBodyDataOntologyConfigList) *CreateCustomAgentResponseBodyData {
	s.OntologyConfigList = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetRecommendQuestionList(v []*string) *CreateCustomAgentResponseBodyData {
	s.RecommendQuestionList = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetRegion(v string) *CreateCustomAgentResponseBodyData {
	s.Region = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetRelatedSessionId(v string) *CreateCustomAgentResponseBodyData {
	s.RelatedSessionId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetReleaseTime(v string) *CreateCustomAgentResponseBodyData {
	s.ReleaseTime = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetScheduleTaskConfig(v *CreateCustomAgentResponseBodyDataScheduleTaskConfig) *CreateCustomAgentResponseBodyData {
	s.ScheduleTaskConfig = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetStatus(v string) *CreateCustomAgentResponseBodyData {
	s.Status = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetTextReportConfig(v string) *CreateCustomAgentResponseBodyData {
	s.TextReportConfig = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetUserSpecifiedSkillList(v []*string) *CreateCustomAgentResponseBodyData {
	s.UserSpecifiedSkillList = v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetWebReportConfig(v string) *CreateCustomAgentResponseBodyData {
	s.WebReportConfig = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetWebReportTheme(v string) *CreateCustomAgentResponseBodyData {
	s.WebReportTheme = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) SetWorkspaceId(v string) *CreateCustomAgentResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyData) Validate() error {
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

type CreateCustomAgentResponseBodyDataCallbackConfig struct {
	// The parameters to invoke the callback tool via tool calling.
	//
	// example:
	//
	// {"ID":"test"}
	CallbackArgs *string `json:"CallbackArgs,omitempty" xml:"CallbackArgs,omitempty"`
	// The prompt used to generate parameters to invoke the callback tool via tool calling.
	//
	// example:
	//
	// send web report to 123456@163.com
	CallbackPrompt *string `json:"CallbackPrompt,omitempty" xml:"CallbackPrompt,omitempty"`
	// The timing to invoke the callback tool via tool calling.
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

func (s CreateCustomAgentResponseBodyDataCallbackConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataCallbackConfig) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) GetCallbackArgs() *string {
	return s.CallbackArgs
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) GetCallbackPrompt() *string {
	return s.CallbackPrompt
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) GetCallbackTime() *int32 {
	return s.CallbackTime
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) GetToolId() *string {
	return s.ToolId
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) SetCallbackArgs(v string) *CreateCustomAgentResponseBodyDataCallbackConfig {
	s.CallbackArgs = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) SetCallbackPrompt(v string) *CreateCustomAgentResponseBodyDataCallbackConfig {
	s.CallbackPrompt = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) SetCallbackTime(v int32) *CreateCustomAgentResponseBodyDataCallbackConfig {
	s.CallbackTime = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) SetToolId(v string) *CreateCustomAgentResponseBodyDataCallbackConfig {
	s.ToolId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) SetType(v string) *CreateCustomAgentResponseBodyDataCallbackConfig {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataCallbackConfig) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataExecutionConfig struct {
	// The tendency of the agent to ask follow-up questions to clarify requirements. **This parameter takes effect only when SkipAskHuman is set to false and SkipPlan is set to false.*	- Valid values: [0, 1].
	//
	// The following are descriptions of some tendency values:
	//
	// - 0.0: Do not ask questions at all. The agent does not ask the user any questions, skips confirmation after generating the plan, and executes it directly.
	//
	// - 0.1: Confirm the plan only. The agent confirms the generated plan only once and does not ask additional questions about requirements or details.
	//
	// - 0.4: Ask questions when the task is blocked. The agent handles the task autonomously by default and asks questions only when the task cannot proceed or be completed.
	//
	// - 0.7: Ask questions when key criteria are uncertain. The agent proactively asks questions when there are critical ambiguities in the objectives, scope, business criteria, or acceptance criteria.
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
	// Specifies whether to prohibit user inquiries during the process.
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
	// Specifies whether to skip the web report drawing confirmation.
	//
	// example:
	//
	// true
	SkipWebReportConfirm *bool `json:"SkipWebReportConfirm,omitempty" xml:"SkipWebReportConfirm,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataExecutionConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataExecutionConfig) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) GetClarificationTendency() *float64 {
	return s.ClarificationTendency
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) GetForbiddenAppendDataSource() *bool {
	return s.ForbiddenAppendDataSource
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) GetSkipAskHuman() *bool {
	return s.SkipAskHuman
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) GetSkipPlan() *bool {
	return s.SkipPlan
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) GetSkipSqlConfirm() *bool {
	return s.SkipSqlConfirm
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) GetSkipWebReportConfirm() *bool {
	return s.SkipWebReportConfirm
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) SetClarificationTendency(v float64) *CreateCustomAgentResponseBodyDataExecutionConfig {
	s.ClarificationTendency = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) SetForbiddenAppendDataSource(v bool) *CreateCustomAgentResponseBodyDataExecutionConfig {
	s.ForbiddenAppendDataSource = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) SetSkipAskHuman(v bool) *CreateCustomAgentResponseBodyDataExecutionConfig {
	s.SkipAskHuman = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) SetSkipPlan(v bool) *CreateCustomAgentResponseBodyDataExecutionConfig {
	s.SkipPlan = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) SetSkipSqlConfirm(v bool) *CreateCustomAgentResponseBodyDataExecutionConfig {
	s.SkipSqlConfirm = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) SetSkipWebReportConfirm(v bool) *CreateCustomAgentResponseBodyDataExecutionConfig {
	s.SkipWebReportConfirm = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataExecutionConfig) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataKnowledgeConfigList struct {
	// The access type. Valid values:
	//
	// - mcp: MCP access.
	//
	// - dms_kb: DMS knowledge base access.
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

func (s CreateCustomAgentResponseBodyDataKnowledgeConfigList) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataKnowledgeConfigList) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeConfigList) GetAccessType() *string {
	return s.AccessType
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeConfigList) GetKbUuid() *string {
	return s.KbUuid
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeConfigList) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeConfigList) SetAccessType(v string) *CreateCustomAgentResponseBodyDataKnowledgeConfigList {
	s.AccessType = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeConfigList) SetKbUuid(v string) *CreateCustomAgentResponseBodyDataKnowledgeConfigList {
	s.KbUuid = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeConfigList) SetMcpServerId(v string) *CreateCustomAgentResponseBodyDataKnowledgeConfigList {
	s.McpServerId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeConfigList) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList struct {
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
	// 2943299
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The knowledge UUID.
	//
	// example:
	//
	// 7ca8f50d782*******02e87
	KnowledgeUuid *string `json:"KnowledgeUuid,omitempty" xml:"KnowledgeUuid,omitempty"`
	// The knowledge semantic type. Valid values:
	//
	// - sql_template: SQL template.
	//
	// - ossie_model: Ossie semantic view.
	//
	// example:
	//
	// sql_template
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GetDbId() *string {
	return s.DbId
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GetKnowledgeUuid() *string {
	return s.KnowledgeUuid
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GetType() *string {
	return s.Type
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) SetDbId(v string) *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	s.DbId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) SetInstanceId(v string) *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	s.InstanceId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) SetKnowledgeUuid(v string) *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	s.KnowledgeUuid = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) SetType(v string) *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	s.Type = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataKnowledgeSemanticConfigList) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataOntologyConfigList struct {
	// The ontology business space ID.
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

func (s CreateCustomAgentResponseBodyDataOntologyConfigList) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataOntologyConfigList) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataOntologyConfigList) GetBusinessSpaceId() *string {
	return s.BusinessSpaceId
}

func (s *CreateCustomAgentResponseBodyDataOntologyConfigList) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *CreateCustomAgentResponseBodyDataOntologyConfigList) GetKnowledgeSpaceId() *string {
	return s.KnowledgeSpaceId
}

func (s *CreateCustomAgentResponseBodyDataOntologyConfigList) SetBusinessSpaceId(v string) *CreateCustomAgentResponseBodyDataOntologyConfigList {
	s.BusinessSpaceId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataOntologyConfigList) SetInstanceUuid(v string) *CreateCustomAgentResponseBodyDataOntologyConfigList {
	s.InstanceUuid = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataOntologyConfigList) SetKnowledgeSpaceId(v string) *CreateCustomAgentResponseBodyDataOntologyConfigList {
	s.KnowledgeSpaceId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataOntologyConfigList) Validate() error {
	return dara.Validate(s)
}

type CreateCustomAgentResponseBodyDataScheduleTaskConfig struct {
	// The cron expression for time-based scheduling.
	//
	// example:
	//
	// 0 0 0 ? 	- 1-7
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// The question for the scheduled task.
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

func (s CreateCustomAgentResponseBodyDataScheduleTaskConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAgentResponseBodyDataScheduleTaskConfig) GoString() string {
	return s.String()
}

func (s *CreateCustomAgentResponseBodyDataScheduleTaskConfig) GetCronExpression() *string {
	return s.CronExpression
}

func (s *CreateCustomAgentResponseBodyDataScheduleTaskConfig) GetQuery() *string {
	return s.Query
}

func (s *CreateCustomAgentResponseBodyDataScheduleTaskConfig) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *CreateCustomAgentResponseBodyDataScheduleTaskConfig) SetCronExpression(v string) *CreateCustomAgentResponseBodyDataScheduleTaskConfig {
	s.CronExpression = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataScheduleTaskConfig) SetQuery(v string) *CreateCustomAgentResponseBodyDataScheduleTaskConfig {
	s.Query = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataScheduleTaskConfig) SetRelatedSessionId(v string) *CreateCustomAgentResponseBodyDataScheduleTaskConfig {
	s.RelatedSessionId = &v
	return s
}

func (s *CreateCustomAgentResponseBodyDataScheduleTaskConfig) Validate() error {
	return dara.Validate(s)
}
