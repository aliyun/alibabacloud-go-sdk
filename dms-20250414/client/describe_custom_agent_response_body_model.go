// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeCustomAgentResponseBodyData) *DescribeCustomAgentResponseBody
	GetData() *DescribeCustomAgentResponseBodyData
	SetErrorCode(v string) *DescribeCustomAgentResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *DescribeCustomAgentResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *DescribeCustomAgentResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeCustomAgentResponseBody
	GetSuccess() *bool
}

type DescribeCustomAgentResponseBody struct {
	// The response struct.
	Data *DescribeCustomAgentResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeCustomAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomAgentResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCustomAgentResponseBody) GetData() *DescribeCustomAgentResponseBodyData {
	return s.Data
}

func (s *DescribeCustomAgentResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeCustomAgentResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DescribeCustomAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCustomAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeCustomAgentResponseBody) SetData(v *DescribeCustomAgentResponseBodyData) *DescribeCustomAgentResponseBody {
	s.Data = v
	return s
}

func (s *DescribeCustomAgentResponseBody) SetErrorCode(v string) *DescribeCustomAgentResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DescribeCustomAgentResponseBody) SetErrorMessage(v string) *DescribeCustomAgentResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DescribeCustomAgentResponseBody) SetRequestId(v string) *DescribeCustomAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCustomAgentResponseBody) SetSuccess(v bool) *DescribeCustomAgentResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeCustomAgentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeCustomAgentResponseBodyData struct {
	// The type of the custom agent. Valid values:
	//
	// - Default: system-built-in custom agent
	//
	// - Common: regular custom agent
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
	// The callback feature configuration item.
	CallbackConfig *DescribeCustomAgentResponseBodyDataCallbackConfig `json:"CallbackConfig,omitempty" xml:"CallbackConfig,omitempty" type:"Struct"`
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
	//     "Database" : "test-table******.xlsx",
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
	// Specifies whether the agent is displayed by default.
	//
	// example:
	//
	// 1
	DefaultAgent *int32 `json:"DefaultAgent,omitempty" xml:"DefaultAgent,omitempty"`
	// The description of the custom agent.
	//
	// example:
	//
	// Description for the test agent
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The current DMS unit.
	//
	// example:
	//
	// cn-hangzhou
	DmsUnit *string `json:"DmsUnit,omitempty" xml:"DmsUnit,omitempty"`
	// The execution configuration.
	ExecutionConfig *DescribeCustomAgentResponseBodyDataExecutionConfig `json:"ExecutionConfig,omitempty" xml:"ExecutionConfig,omitempty" type:"Struct"`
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
	// Analytical framework:
	//
	// Monitor core metrics (GMV, order volume, UV, and conversion rate) on a daily, weekly, and monthly basis to analyze trends and identify year-over-year and month-over-month fluctuations.
	//
	// Segment by new vs. returning customers, channels, and regions to identify growth drivers and areas of weakness.
	//
	// Conduct funnel analysis based on user behavior paths (browse → add to cart → purchase) to pinpoint stages where user drop-off occurs.
	Instruction *string `json:"Instruction,omitempty" xml:"Instruction,omitempty"`
	// Specifies whether a scheduled task is configured.
	//
	// example:
	//
	// true
	IsScheduleTask *bool `json:"IsScheduleTask,omitempty" xml:"IsScheduleTask,omitempty"`
	// The knowledge.
	//
	// example:
	//
	// Core metric definitions:
	//
	// GMV (Gross Merchandise Volume) refers to the total sum of order amounts, including both paid and unpaid orders.
	//
	// Order volume refers to the number of valid orders placed per day.
	//
	// UV (Unique Visitors) refers to the deduplicated number of users who visit the website or app.
	//
	// Conversion rate = paid orders / UV, reflecting the efficiency of traffic conversion.
	Knowledge *string `json:"Knowledge,omitempty" xml:"Knowledge,omitempty"`
	// The external knowledge bases.
	KnowledgeConfigList []*DescribeCustomAgentResponseBodyDataKnowledgeConfigList `json:"KnowledgeConfigList,omitempty" xml:"KnowledgeConfigList,omitempty" type:"Repeated"`
	// The knowledge semantic configuration list.
	KnowledgeSemanticConfigList []*DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList `json:"KnowledgeSemanticConfigList,omitempty" xml:"KnowledgeSemanticConfigList,omitempty" type:"Repeated"`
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
	// Test agent name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The next run time of the scheduled task.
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
	OntologyConfigList []*DescribeCustomAgentResponseBodyDataOntologyConfigList `json:"OntologyConfigList,omitempty" xml:"OntologyConfigList,omitempty" type:"Repeated"`
	// The list of recommended questions. You can configure up to 10 recommended questions.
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
	// 5xyz...
	RelatedSessionId *string `json:"RelatedSessionId,omitempty" xml:"RelatedSessionId,omitempty"`
	// The release time.
	//
	// example:
	//
	// 2025-12-11T14:04:32.000+00:00
	ReleaseTime *string `json:"ReleaseTime,omitempty" xml:"ReleaseTime,omitempty"`
	// The scheduled task configuration.
	ScheduleTaskConfig *DescribeCustomAgentResponseBodyDataScheduleTaskConfig `json:"ScheduleTaskConfig,omitempty" xml:"ScheduleTaskConfig,omitempty" type:"Struct"`
	// The status of the custom agent.
	//
	// example:
	//
	// RELEASED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The text report format.
	//
	// example:
	//
	// The text report requires that all numbers be written in Chinese numerals rather than Arabic numerals.
	TextReportConfig *string `json:"TextReportConfig,omitempty" xml:"TextReportConfig,omitempty"`
	// The list of user-specified skills.
	UserSpecifiedSkillList []*string `json:"UserSpecifiedSkillList,omitempty" xml:"UserSpecifiedSkillList,omitempty" type:"Repeated"`
	// The web report format.
	//
	// example:
	//
	// The web report requires that all numbers be written in Chinese numerals rather than Arabic numerals.
	WebReportConfig *string `json:"WebReportConfig,omitempty" xml:"WebReportConfig,omitempty"`
	// The web report theme. Valid values:
	//
	// - default: default
	//
	// - journal: journal
	//
	// - legacy: classic
	//
	// - neobrutalism: stylized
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

func (s DescribeCustomAgentResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomAgentResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeCustomAgentResponseBodyData) GetAgentType() *string {
	return s.AgentType
}

func (s *DescribeCustomAgentResponseBodyData) GetAliyunParentUid() *string {
	return s.AliyunParentUid
}

func (s *DescribeCustomAgentResponseBodyData) GetAliyunUid() *string {
	return s.AliyunUid
}

func (s *DescribeCustomAgentResponseBodyData) GetCallbackConfig() *DescribeCustomAgentResponseBodyDataCallbackConfig {
	return s.CallbackConfig
}

func (s *DescribeCustomAgentResponseBodyData) GetCreatorUserName() *string {
	return s.CreatorUserName
}

func (s *DescribeCustomAgentResponseBodyData) GetCustomAgentId() *string {
	return s.CustomAgentId
}

func (s *DescribeCustomAgentResponseBodyData) GetDMSUnit() *string {
	return s.DMSUnit
}

func (s *DescribeCustomAgentResponseBodyData) GetDataJson() *string {
	return s.DataJson
}

func (s *DescribeCustomAgentResponseBodyData) GetDefaultAgent() *int32 {
	return s.DefaultAgent
}

func (s *DescribeCustomAgentResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *DescribeCustomAgentResponseBodyData) GetDmsUnit() *string {
	return s.DmsUnit
}

func (s *DescribeCustomAgentResponseBodyData) GetExecutionConfig() *DescribeCustomAgentResponseBodyDataExecutionConfig {
	return s.ExecutionConfig
}

func (s *DescribeCustomAgentResponseBodyData) GetGmtCreated() *string {
	return s.GmtCreated
}

func (s *DescribeCustomAgentResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *DescribeCustomAgentResponseBodyData) GetInstruction() *string {
	return s.Instruction
}

func (s *DescribeCustomAgentResponseBodyData) GetIsScheduleTask() *bool {
	return s.IsScheduleTask
}

func (s *DescribeCustomAgentResponseBodyData) GetKnowledge() *string {
	return s.Knowledge
}

func (s *DescribeCustomAgentResponseBodyData) GetKnowledgeConfigList() []*DescribeCustomAgentResponseBodyDataKnowledgeConfigList {
	return s.KnowledgeConfigList
}

func (s *DescribeCustomAgentResponseBodyData) GetKnowledgeSemanticConfigList() []*DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	return s.KnowledgeSemanticConfigList
}

func (s *DescribeCustomAgentResponseBodyData) GetModifier() *string {
	return s.Modifier
}

func (s *DescribeCustomAgentResponseBodyData) GetModifierUserName() *string {
	return s.ModifierUserName
}

func (s *DescribeCustomAgentResponseBodyData) GetName() *string {
	return s.Name
}

func (s *DescribeCustomAgentResponseBodyData) GetNextRuntime() *int64 {
	return s.NextRuntime
}

func (s *DescribeCustomAgentResponseBodyData) GetOfflineTime() *string {
	return s.OfflineTime
}

func (s *DescribeCustomAgentResponseBodyData) GetOntologyConfigList() []*DescribeCustomAgentResponseBodyDataOntologyConfigList {
	return s.OntologyConfigList
}

func (s *DescribeCustomAgentResponseBodyData) GetRecommendQuestionList() []*string {
	return s.RecommendQuestionList
}

func (s *DescribeCustomAgentResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *DescribeCustomAgentResponseBodyData) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *DescribeCustomAgentResponseBodyData) GetReleaseTime() *string {
	return s.ReleaseTime
}

func (s *DescribeCustomAgentResponseBodyData) GetScheduleTaskConfig() *DescribeCustomAgentResponseBodyDataScheduleTaskConfig {
	return s.ScheduleTaskConfig
}

func (s *DescribeCustomAgentResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *DescribeCustomAgentResponseBodyData) GetTextReportConfig() *string {
	return s.TextReportConfig
}

func (s *DescribeCustomAgentResponseBodyData) GetUserSpecifiedSkillList() []*string {
	return s.UserSpecifiedSkillList
}

func (s *DescribeCustomAgentResponseBodyData) GetWebReportConfig() *string {
	return s.WebReportConfig
}

func (s *DescribeCustomAgentResponseBodyData) GetWebReportTheme() *string {
	return s.WebReportTheme
}

func (s *DescribeCustomAgentResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DescribeCustomAgentResponseBodyData) SetAgentType(v string) *DescribeCustomAgentResponseBodyData {
	s.AgentType = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetAliyunParentUid(v string) *DescribeCustomAgentResponseBodyData {
	s.AliyunParentUid = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetAliyunUid(v string) *DescribeCustomAgentResponseBodyData {
	s.AliyunUid = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetCallbackConfig(v *DescribeCustomAgentResponseBodyDataCallbackConfig) *DescribeCustomAgentResponseBodyData {
	s.CallbackConfig = v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetCreatorUserName(v string) *DescribeCustomAgentResponseBodyData {
	s.CreatorUserName = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetCustomAgentId(v string) *DescribeCustomAgentResponseBodyData {
	s.CustomAgentId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetDMSUnit(v string) *DescribeCustomAgentResponseBodyData {
	s.DMSUnit = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetDataJson(v string) *DescribeCustomAgentResponseBodyData {
	s.DataJson = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetDefaultAgent(v int32) *DescribeCustomAgentResponseBodyData {
	s.DefaultAgent = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetDescription(v string) *DescribeCustomAgentResponseBodyData {
	s.Description = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetDmsUnit(v string) *DescribeCustomAgentResponseBodyData {
	s.DmsUnit = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetExecutionConfig(v *DescribeCustomAgentResponseBodyDataExecutionConfig) *DescribeCustomAgentResponseBodyData {
	s.ExecutionConfig = v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetGmtCreated(v string) *DescribeCustomAgentResponseBodyData {
	s.GmtCreated = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetGmtModified(v string) *DescribeCustomAgentResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetInstruction(v string) *DescribeCustomAgentResponseBodyData {
	s.Instruction = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetIsScheduleTask(v bool) *DescribeCustomAgentResponseBodyData {
	s.IsScheduleTask = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetKnowledge(v string) *DescribeCustomAgentResponseBodyData {
	s.Knowledge = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetKnowledgeConfigList(v []*DescribeCustomAgentResponseBodyDataKnowledgeConfigList) *DescribeCustomAgentResponseBodyData {
	s.KnowledgeConfigList = v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetKnowledgeSemanticConfigList(v []*DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) *DescribeCustomAgentResponseBodyData {
	s.KnowledgeSemanticConfigList = v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetModifier(v string) *DescribeCustomAgentResponseBodyData {
	s.Modifier = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetModifierUserName(v string) *DescribeCustomAgentResponseBodyData {
	s.ModifierUserName = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetName(v string) *DescribeCustomAgentResponseBodyData {
	s.Name = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetNextRuntime(v int64) *DescribeCustomAgentResponseBodyData {
	s.NextRuntime = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetOfflineTime(v string) *DescribeCustomAgentResponseBodyData {
	s.OfflineTime = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetOntologyConfigList(v []*DescribeCustomAgentResponseBodyDataOntologyConfigList) *DescribeCustomAgentResponseBodyData {
	s.OntologyConfigList = v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetRecommendQuestionList(v []*string) *DescribeCustomAgentResponseBodyData {
	s.RecommendQuestionList = v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetRegion(v string) *DescribeCustomAgentResponseBodyData {
	s.Region = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetRelatedSessionId(v string) *DescribeCustomAgentResponseBodyData {
	s.RelatedSessionId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetReleaseTime(v string) *DescribeCustomAgentResponseBodyData {
	s.ReleaseTime = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetScheduleTaskConfig(v *DescribeCustomAgentResponseBodyDataScheduleTaskConfig) *DescribeCustomAgentResponseBodyData {
	s.ScheduleTaskConfig = v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetStatus(v string) *DescribeCustomAgentResponseBodyData {
	s.Status = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetTextReportConfig(v string) *DescribeCustomAgentResponseBodyData {
	s.TextReportConfig = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetUserSpecifiedSkillList(v []*string) *DescribeCustomAgentResponseBodyData {
	s.UserSpecifiedSkillList = v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetWebReportConfig(v string) *DescribeCustomAgentResponseBodyData {
	s.WebReportConfig = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetWebReportTheme(v string) *DescribeCustomAgentResponseBodyData {
	s.WebReportTheme = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) SetWorkspaceId(v string) *DescribeCustomAgentResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyData) Validate() error {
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

type DescribeCustomAgentResponseBodyDataCallbackConfig struct {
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
	// The timing for callback tool calling.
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

func (s DescribeCustomAgentResponseBodyDataCallbackConfig) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomAgentResponseBodyDataCallbackConfig) GoString() string {
	return s.String()
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) GetCallbackArgs() *string {
	return s.CallbackArgs
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) GetCallbackPrompt() *string {
	return s.CallbackPrompt
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) GetCallbackTime() *int32 {
	return s.CallbackTime
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) GetToolId() *string {
	return s.ToolId
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) GetType() *string {
	return s.Type
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) SetCallbackArgs(v string) *DescribeCustomAgentResponseBodyDataCallbackConfig {
	s.CallbackArgs = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) SetCallbackPrompt(v string) *DescribeCustomAgentResponseBodyDataCallbackConfig {
	s.CallbackPrompt = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) SetCallbackTime(v int32) *DescribeCustomAgentResponseBodyDataCallbackConfig {
	s.CallbackTime = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) SetToolId(v string) *DescribeCustomAgentResponseBodyDataCallbackConfig {
	s.ToolId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) SetType(v string) *DescribeCustomAgentResponseBodyDataCallbackConfig {
	s.Type = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataCallbackConfig) Validate() error {
	return dara.Validate(s)
}

type DescribeCustomAgentResponseBodyDataExecutionConfig struct {
	// The tendency of the agent to ask follow-up questions to clarify requirements. **This parameter takes effect only when SkipAskHuman is set to false and SkipPlan is set to false**. Valid values: [0, 1].
	//
	// The following are descriptions of some tendency values:
	//
	// - 0.0: No questions asked. The agent does not ask the user any questions, skips confirmation after generating the plan, and executes it directly.
	//
	// - 0.1: Plan confirmation only. The agent confirms the generated plan only once and does not ask additional questions about requirements or details.
	//
	// - 0.4: Questions asked when the task is blocked. The agent handles the task autonomously by default and asks questions only when the task cannot proceed or be completed.
	//
	// - 0.7: Questions asked when key criteria are uncertain. The agent proactively asks questions when there are critical ambiguities in the goals, scope, business criteria, or acceptance criteria.
	//
	// - 1.0: Full alignment throughout the process. The agent proactively clarifies requirements during planning and execution, and continuously confirms when encountering important ambiguities, assumptions, or solution branches.
	//
	// example:
	//
	// 1.0
	ClarificationTendency *float64 `json:"ClarificationTendency,omitempty" xml:"ClarificationTendency,omitempty"`
	// Specifies whether to prohibit appending data sources during the session.
	//
	// example:
	//
	// true
	ForbiddenAppendDataSource *bool `json:"ForbiddenAppendDataSource,omitempty" xml:"ForbiddenAppendDataSource,omitempty"`
	// Specifies whether to disable user inquiries during the process.
	//
	// example:
	//
	// false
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
	// false
	SkipWebReportConfirm *bool `json:"SkipWebReportConfirm,omitempty" xml:"SkipWebReportConfirm,omitempty"`
}

func (s DescribeCustomAgentResponseBodyDataExecutionConfig) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomAgentResponseBodyDataExecutionConfig) GoString() string {
	return s.String()
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) GetClarificationTendency() *float64 {
	return s.ClarificationTendency
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) GetForbiddenAppendDataSource() *bool {
	return s.ForbiddenAppendDataSource
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) GetSkipAskHuman() *bool {
	return s.SkipAskHuman
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) GetSkipPlan() *bool {
	return s.SkipPlan
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) GetSkipSqlConfirm() *bool {
	return s.SkipSqlConfirm
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) GetSkipWebReportConfirm() *bool {
	return s.SkipWebReportConfirm
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) SetClarificationTendency(v float64) *DescribeCustomAgentResponseBodyDataExecutionConfig {
	s.ClarificationTendency = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) SetForbiddenAppendDataSource(v bool) *DescribeCustomAgentResponseBodyDataExecutionConfig {
	s.ForbiddenAppendDataSource = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) SetSkipAskHuman(v bool) *DescribeCustomAgentResponseBodyDataExecutionConfig {
	s.SkipAskHuman = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) SetSkipPlan(v bool) *DescribeCustomAgentResponseBodyDataExecutionConfig {
	s.SkipPlan = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) SetSkipSqlConfirm(v bool) *DescribeCustomAgentResponseBodyDataExecutionConfig {
	s.SkipSqlConfirm = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) SetSkipWebReportConfirm(v bool) *DescribeCustomAgentResponseBodyDataExecutionConfig {
	s.SkipWebReportConfirm = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataExecutionConfig) Validate() error {
	return dara.Validate(s)
}

type DescribeCustomAgentResponseBodyDataKnowledgeConfigList struct {
	// The access type. Valid values:
	//
	// - mcp: accessed through MCP
	//
	// - dms_kb: accessed through DMS knowledge base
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

func (s DescribeCustomAgentResponseBodyDataKnowledgeConfigList) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomAgentResponseBodyDataKnowledgeConfigList) GoString() string {
	return s.String()
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeConfigList) GetAccessType() *string {
	return s.AccessType
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeConfigList) GetKbUuid() *string {
	return s.KbUuid
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeConfigList) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeConfigList) SetAccessType(v string) *DescribeCustomAgentResponseBodyDataKnowledgeConfigList {
	s.AccessType = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeConfigList) SetKbUuid(v string) *DescribeCustomAgentResponseBodyDataKnowledgeConfigList {
	s.KbUuid = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeConfigList) SetMcpServerId(v string) *DescribeCustomAgentResponseBodyDataKnowledgeConfigList {
	s.McpServerId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeConfigList) Validate() error {
	return dara.Validate(s)
}

type DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList struct {
	// The DMS database ID.
	//
	// example:
	//
	// 71991648
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The DMS instance ID.
	//
	// example:
	//
	// 2190779
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The knowledge UUID.
	//
	// example:
	//
	// 7ca8f50d78234******e87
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

func (s DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GoString() string {
	return s.String()
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GetDbId() *string {
	return s.DbId
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GetKnowledgeUuid() *string {
	return s.KnowledgeUuid
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) GetType() *string {
	return s.Type
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) SetDbId(v string) *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	s.DbId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) SetInstanceId(v string) *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	s.InstanceId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) SetKnowledgeUuid(v string) *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	s.KnowledgeUuid = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) SetType(v string) *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList {
	s.Type = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataKnowledgeSemanticConfigList) Validate() error {
	return dara.Validate(s)
}

type DescribeCustomAgentResponseBodyDataOntologyConfigList struct {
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

func (s DescribeCustomAgentResponseBodyDataOntologyConfigList) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomAgentResponseBodyDataOntologyConfigList) GoString() string {
	return s.String()
}

func (s *DescribeCustomAgentResponseBodyDataOntologyConfigList) GetBusinessSpaceId() *string {
	return s.BusinessSpaceId
}

func (s *DescribeCustomAgentResponseBodyDataOntologyConfigList) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *DescribeCustomAgentResponseBodyDataOntologyConfigList) GetKnowledgeSpaceId() *string {
	return s.KnowledgeSpaceId
}

func (s *DescribeCustomAgentResponseBodyDataOntologyConfigList) SetBusinessSpaceId(v string) *DescribeCustomAgentResponseBodyDataOntologyConfigList {
	s.BusinessSpaceId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataOntologyConfigList) SetInstanceUuid(v string) *DescribeCustomAgentResponseBodyDataOntologyConfigList {
	s.InstanceUuid = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataOntologyConfigList) SetKnowledgeSpaceId(v string) *DescribeCustomAgentResponseBodyDataOntologyConfigList {
	s.KnowledgeSpaceId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataOntologyConfigList) Validate() error {
	return dara.Validate(s)
}

type DescribeCustomAgentResponseBodyDataScheduleTaskConfig struct {
	// The cron expression for time-based scheduling.
	//
	// example:
	//
	// 0 0 0 ? 	- 1-7
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// The query for the scheduled task.
	//
	// example:
	//
	// Analyze the data and provide the report
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The ID of the referenced historical session.
	//
	// example:
	//
	// 4m24*****mg7j2v
	RelatedSessionId *string `json:"RelatedSessionId,omitempty" xml:"RelatedSessionId,omitempty"`
}

func (s DescribeCustomAgentResponseBodyDataScheduleTaskConfig) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomAgentResponseBodyDataScheduleTaskConfig) GoString() string {
	return s.String()
}

func (s *DescribeCustomAgentResponseBodyDataScheduleTaskConfig) GetCronExpression() *string {
	return s.CronExpression
}

func (s *DescribeCustomAgentResponseBodyDataScheduleTaskConfig) GetQuery() *string {
	return s.Query
}

func (s *DescribeCustomAgentResponseBodyDataScheduleTaskConfig) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *DescribeCustomAgentResponseBodyDataScheduleTaskConfig) SetCronExpression(v string) *DescribeCustomAgentResponseBodyDataScheduleTaskConfig {
	s.CronExpression = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataScheduleTaskConfig) SetQuery(v string) *DescribeCustomAgentResponseBodyDataScheduleTaskConfig {
	s.Query = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataScheduleTaskConfig) SetRelatedSessionId(v string) *DescribeCustomAgentResponseBodyDataScheduleTaskConfig {
	s.RelatedSessionId = &v
	return s
}

func (s *DescribeCustomAgentResponseBodyDataScheduleTaskConfig) Validate() error {
	return dara.Validate(s)
}
