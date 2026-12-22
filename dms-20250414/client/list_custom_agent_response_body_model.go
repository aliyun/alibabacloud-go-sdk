// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListCustomAgentResponseBodyData) *ListCustomAgentResponseBody
	GetData() *ListCustomAgentResponseBodyData
	SetErrorCode(v string) *ListCustomAgentResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListCustomAgentResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *ListCustomAgentResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCustomAgentResponseBody
	GetSuccess() *bool
}

type ListCustomAgentResponseBody struct {
	// The returned data.
	Data *ListCustomAgentResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// Indicates whether the request was successful. Valid values:
	//
	// - **true**: The request was successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListCustomAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBody) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBody) GetData() *ListCustomAgentResponseBodyData {
	return s.Data
}

func (s *ListCustomAgentResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListCustomAgentResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListCustomAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCustomAgentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCustomAgentResponseBody) SetData(v *ListCustomAgentResponseBodyData) *ListCustomAgentResponseBody {
	s.Data = v
	return s
}

func (s *ListCustomAgentResponseBody) SetErrorCode(v string) *ListCustomAgentResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListCustomAgentResponseBody) SetErrorMessage(v string) *ListCustomAgentResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListCustomAgentResponseBody) SetRequestId(v string) *ListCustomAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCustomAgentResponseBody) SetSuccess(v bool) *ListCustomAgentResponseBody {
	s.Success = &v
	return s
}

func (s *ListCustomAgentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCustomAgentResponseBodyData struct {
	// The list of data content.
	Content []*ListCustomAgentResponseBodyDataContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 5
	TotalElements *int64 `json:"TotalElements,omitempty" xml:"TotalElements,omitempty"`
	// The total number of pages.
	//
	// example:
	//
	// 1
	TotalPages *int64 `json:"TotalPages,omitempty" xml:"TotalPages,omitempty"`
}

func (s ListCustomAgentResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBodyData) GetContent() []*ListCustomAgentResponseBodyDataContent {
	return s.Content
}

func (s *ListCustomAgentResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListCustomAgentResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListCustomAgentResponseBodyData) GetTotalElements() *int64 {
	return s.TotalElements
}

func (s *ListCustomAgentResponseBodyData) GetTotalPages() *int64 {
	return s.TotalPages
}

func (s *ListCustomAgentResponseBodyData) SetContent(v []*ListCustomAgentResponseBodyDataContent) *ListCustomAgentResponseBodyData {
	s.Content = v
	return s
}

func (s *ListCustomAgentResponseBodyData) SetPageNumber(v int64) *ListCustomAgentResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListCustomAgentResponseBodyData) SetPageSize(v int64) *ListCustomAgentResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListCustomAgentResponseBodyData) SetTotalElements(v int64) *ListCustomAgentResponseBodyData {
	s.TotalElements = &v
	return s
}

func (s *ListCustomAgentResponseBodyData) SetTotalPages(v int64) *ListCustomAgentResponseBodyData {
	s.TotalPages = &v
	return s
}

func (s *ListCustomAgentResponseBodyData) Validate() error {
	if s.Content != nil {
		for _, item := range s.Content {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCustomAgentResponseBodyDataContent struct {
	// The custom agent type.
	//
	// - Default: System built-in custom agent.
	//
	// - Common: Regular custom agent.
	//
	// example:
	//
	// Common
	AgentType *string `json:"AgentType,omitempty" xml:"AgentType,omitempty"`
	// The Alibaba Cloud primary account ID.
	//
	// example:
	//
	// 16738266********
	AliyunParentId *string `json:"AliyunParentId,omitempty" xml:"AliyunParentId,omitempty"`
	// The Alibaba Cloud account ID.
	//
	// example:
	//
	// 20372822********
	AliyunUid *string `json:"AliyunUid,omitempty" xml:"AliyunUid,omitempty"`
	// The callback configuration.
	CallbackConfig *ListCustomAgentResponseBodyDataContentCallbackConfig `json:"CallbackConfig,omitempty" xml:"CallbackConfig,omitempty" type:"Struct"`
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
	//     "Database" : "test******.xlsx",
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
	// Indicates whether this is the default agent to display.
	//
	// example:
	//
	// 1
	DefaultAgent *int32 `json:"DefaultAgent,omitempty" xml:"DefaultAgent,omitempty"`
	// The description of the custom agent.
	//
	// example:
	//
	// Agent description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The current DMS unit.
	//
	// example:
	//
	// cn-hangzhou
	DmsUnit *string `json:"DmsUnit,omitempty" xml:"DmsUnit,omitempty"`
	// The execution configuration.
	ExecutionConfig *ListCustomAgentResponseBodyDataContentExecutionConfig `json:"ExecutionConfig,omitempty" xml:"ExecutionConfig,omitempty" type:"Struct"`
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
	// 1. Monitor core metrics (GMV, order volume, UV, and conversion rate) by day, week, and month, and analyze trends and year-over-year/month-over-month fluctuations;
	//
	// 2. Break down the data by new vs. existing customers, channel, and region to identify growth drivers and weak spots;
	//
	// 3. Conduct funnel analysis on user behavior paths (view → add to cart → checkout) to locate drop-off points;
	Instruction *string `json:"Instruction,omitempty" xml:"Instruction,omitempty"`
	// Indicates whether a scheduled task is configured.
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
	// 1. GMV (gross merchandise volume) is the sum of order amounts, including both paid and unpaid successful orders;
	//
	// 2. Order volume is the number of valid orders placed per day;
	//
	// 3. UV (unique visitors) is the number of deduplicated users who visit the website or app;
	//
	// 4. Conversion rate = number of paid orders / UV, which reflects traffic conversion efficiency;
	Knowledge *string `json:"Knowledge,omitempty" xml:"Knowledge,omitempty"`
	// The external knowledge bases.
	KnowledgeConfigList []*ListCustomAgentResponseBodyDataContentKnowledgeConfigList `json:"KnowledgeConfigList,omitempty" xml:"KnowledgeConfigList,omitempty" type:"Repeated"`
	// The knowledge semantic configuration list.
	KnowledgeSemanticConfigList []*ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList `json:"KnowledgeSemanticConfigList,omitempty" xml:"KnowledgeSemanticConfigList,omitempty" type:"Repeated"`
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
	OntologyConfigList []*ListCustomAgentResponseBodyDataContentOntologyConfigList `json:"OntologyConfigList,omitempty" xml:"OntologyConfigList,omitempty" type:"Repeated"`
	// The list of recommended questions.
	//
	// - Up to 10 recommended questions can be configured.
	RecommendQuestionList []*string `json:"RecommendQuestionList,omitempty" xml:"RecommendQuestionList,omitempty" type:"Repeated"`
	// The region.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The referenced historical session ID.
	//
	// example:
	//
	// 99crainsjnve******vynid
	RelatedSessionId *string `json:"RelatedSessionId,omitempty" xml:"RelatedSessionId,omitempty"`
	// The release time.
	//
	// example:
	//
	// 2025-12-11T14:04:32.000+00:00
	ReleaseTime *string `json:"ReleaseTime,omitempty" xml:"ReleaseTime,omitempty"`
	// The scheduled task configuration.
	ScheduleTaskConfig *ListCustomAgentResponseBodyDataContentScheduleTaskConfig `json:"ScheduleTaskConfig,omitempty" xml:"ScheduleTaskConfig,omitempty" type:"Struct"`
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
	// In the text report, do not use Arabic numerals for any numbers; convert all of them to Chinese numerals
	TextReportConfig *string `json:"TextReportConfig,omitempty" xml:"TextReportConfig,omitempty"`
	// The list of user-specified skills.
	UserSpecifiedSkillList []*string `json:"UserSpecifiedSkillList,omitempty" xml:"UserSpecifiedSkillList,omitempty" type:"Repeated"`
	// The web report format.
	//
	// example:
	//
	// In the web report, do not use Arabic numerals for any numbers; convert all of them to Chinese numerals
	WebReportConfig *string `json:"WebReportConfig,omitempty" xml:"WebReportConfig,omitempty"`
	// The web report theme.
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
	// 56kv1pvl9uvt9**********bb
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListCustomAgentResponseBodyDataContent) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBodyDataContent) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBodyDataContent) GetAgentType() *string {
	return s.AgentType
}

func (s *ListCustomAgentResponseBodyDataContent) GetAliyunParentId() *string {
	return s.AliyunParentId
}

func (s *ListCustomAgentResponseBodyDataContent) GetAliyunUid() *string {
	return s.AliyunUid
}

func (s *ListCustomAgentResponseBodyDataContent) GetCallbackConfig() *ListCustomAgentResponseBodyDataContentCallbackConfig {
	return s.CallbackConfig
}

func (s *ListCustomAgentResponseBodyDataContent) GetCreatorUserName() *string {
	return s.CreatorUserName
}

func (s *ListCustomAgentResponseBodyDataContent) GetCustomAgentId() *string {
	return s.CustomAgentId
}

func (s *ListCustomAgentResponseBodyDataContent) GetDMSUnit() *string {
	return s.DMSUnit
}

func (s *ListCustomAgentResponseBodyDataContent) GetDataJson() *string {
	return s.DataJson
}

func (s *ListCustomAgentResponseBodyDataContent) GetDefaultAgent() *int32 {
	return s.DefaultAgent
}

func (s *ListCustomAgentResponseBodyDataContent) GetDescription() *string {
	return s.Description
}

func (s *ListCustomAgentResponseBodyDataContent) GetDmsUnit() *string {
	return s.DmsUnit
}

func (s *ListCustomAgentResponseBodyDataContent) GetExecutionConfig() *ListCustomAgentResponseBodyDataContentExecutionConfig {
	return s.ExecutionConfig
}

func (s *ListCustomAgentResponseBodyDataContent) GetGmtCreated() *string {
	return s.GmtCreated
}

func (s *ListCustomAgentResponseBodyDataContent) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListCustomAgentResponseBodyDataContent) GetInstruction() *string {
	return s.Instruction
}

func (s *ListCustomAgentResponseBodyDataContent) GetIsScheduleTask() *bool {
	return s.IsScheduleTask
}

func (s *ListCustomAgentResponseBodyDataContent) GetKnowledge() *string {
	return s.Knowledge
}

func (s *ListCustomAgentResponseBodyDataContent) GetKnowledgeConfigList() []*ListCustomAgentResponseBodyDataContentKnowledgeConfigList {
	return s.KnowledgeConfigList
}

func (s *ListCustomAgentResponseBodyDataContent) GetKnowledgeSemanticConfigList() []*ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList {
	return s.KnowledgeSemanticConfigList
}

func (s *ListCustomAgentResponseBodyDataContent) GetModifier() *string {
	return s.Modifier
}

func (s *ListCustomAgentResponseBodyDataContent) GetModifierUserName() *string {
	return s.ModifierUserName
}

func (s *ListCustomAgentResponseBodyDataContent) GetName() *string {
	return s.Name
}

func (s *ListCustomAgentResponseBodyDataContent) GetNextRuntime() *int64 {
	return s.NextRuntime
}

func (s *ListCustomAgentResponseBodyDataContent) GetOfflineTime() *string {
	return s.OfflineTime
}

func (s *ListCustomAgentResponseBodyDataContent) GetOntologyConfigList() []*ListCustomAgentResponseBodyDataContentOntologyConfigList {
	return s.OntologyConfigList
}

func (s *ListCustomAgentResponseBodyDataContent) GetRecommendQuestionList() []*string {
	return s.RecommendQuestionList
}

func (s *ListCustomAgentResponseBodyDataContent) GetRegion() *string {
	return s.Region
}

func (s *ListCustomAgentResponseBodyDataContent) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *ListCustomAgentResponseBodyDataContent) GetReleaseTime() *string {
	return s.ReleaseTime
}

func (s *ListCustomAgentResponseBodyDataContent) GetScheduleTaskConfig() *ListCustomAgentResponseBodyDataContentScheduleTaskConfig {
	return s.ScheduleTaskConfig
}

func (s *ListCustomAgentResponseBodyDataContent) GetStatus() *string {
	return s.Status
}

func (s *ListCustomAgentResponseBodyDataContent) GetTextReportConfig() *string {
	return s.TextReportConfig
}

func (s *ListCustomAgentResponseBodyDataContent) GetUserSpecifiedSkillList() []*string {
	return s.UserSpecifiedSkillList
}

func (s *ListCustomAgentResponseBodyDataContent) GetWebReportConfig() *string {
	return s.WebReportConfig
}

func (s *ListCustomAgentResponseBodyDataContent) GetWebReportTheme() *string {
	return s.WebReportTheme
}

func (s *ListCustomAgentResponseBodyDataContent) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListCustomAgentResponseBodyDataContent) SetAgentType(v string) *ListCustomAgentResponseBodyDataContent {
	s.AgentType = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetAliyunParentId(v string) *ListCustomAgentResponseBodyDataContent {
	s.AliyunParentId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetAliyunUid(v string) *ListCustomAgentResponseBodyDataContent {
	s.AliyunUid = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetCallbackConfig(v *ListCustomAgentResponseBodyDataContentCallbackConfig) *ListCustomAgentResponseBodyDataContent {
	s.CallbackConfig = v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetCreatorUserName(v string) *ListCustomAgentResponseBodyDataContent {
	s.CreatorUserName = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetCustomAgentId(v string) *ListCustomAgentResponseBodyDataContent {
	s.CustomAgentId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetDMSUnit(v string) *ListCustomAgentResponseBodyDataContent {
	s.DMSUnit = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetDataJson(v string) *ListCustomAgentResponseBodyDataContent {
	s.DataJson = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetDefaultAgent(v int32) *ListCustomAgentResponseBodyDataContent {
	s.DefaultAgent = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetDescription(v string) *ListCustomAgentResponseBodyDataContent {
	s.Description = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetDmsUnit(v string) *ListCustomAgentResponseBodyDataContent {
	s.DmsUnit = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetExecutionConfig(v *ListCustomAgentResponseBodyDataContentExecutionConfig) *ListCustomAgentResponseBodyDataContent {
	s.ExecutionConfig = v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetGmtCreated(v string) *ListCustomAgentResponseBodyDataContent {
	s.GmtCreated = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetGmtModified(v string) *ListCustomAgentResponseBodyDataContent {
	s.GmtModified = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetInstruction(v string) *ListCustomAgentResponseBodyDataContent {
	s.Instruction = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetIsScheduleTask(v bool) *ListCustomAgentResponseBodyDataContent {
	s.IsScheduleTask = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetKnowledge(v string) *ListCustomAgentResponseBodyDataContent {
	s.Knowledge = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetKnowledgeConfigList(v []*ListCustomAgentResponseBodyDataContentKnowledgeConfigList) *ListCustomAgentResponseBodyDataContent {
	s.KnowledgeConfigList = v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetKnowledgeSemanticConfigList(v []*ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) *ListCustomAgentResponseBodyDataContent {
	s.KnowledgeSemanticConfigList = v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetModifier(v string) *ListCustomAgentResponseBodyDataContent {
	s.Modifier = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetModifierUserName(v string) *ListCustomAgentResponseBodyDataContent {
	s.ModifierUserName = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetName(v string) *ListCustomAgentResponseBodyDataContent {
	s.Name = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetNextRuntime(v int64) *ListCustomAgentResponseBodyDataContent {
	s.NextRuntime = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetOfflineTime(v string) *ListCustomAgentResponseBodyDataContent {
	s.OfflineTime = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetOntologyConfigList(v []*ListCustomAgentResponseBodyDataContentOntologyConfigList) *ListCustomAgentResponseBodyDataContent {
	s.OntologyConfigList = v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetRecommendQuestionList(v []*string) *ListCustomAgentResponseBodyDataContent {
	s.RecommendQuestionList = v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetRegion(v string) *ListCustomAgentResponseBodyDataContent {
	s.Region = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetRelatedSessionId(v string) *ListCustomAgentResponseBodyDataContent {
	s.RelatedSessionId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetReleaseTime(v string) *ListCustomAgentResponseBodyDataContent {
	s.ReleaseTime = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetScheduleTaskConfig(v *ListCustomAgentResponseBodyDataContentScheduleTaskConfig) *ListCustomAgentResponseBodyDataContent {
	s.ScheduleTaskConfig = v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetStatus(v string) *ListCustomAgentResponseBodyDataContent {
	s.Status = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetTextReportConfig(v string) *ListCustomAgentResponseBodyDataContent {
	s.TextReportConfig = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetUserSpecifiedSkillList(v []*string) *ListCustomAgentResponseBodyDataContent {
	s.UserSpecifiedSkillList = v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetWebReportConfig(v string) *ListCustomAgentResponseBodyDataContent {
	s.WebReportConfig = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetWebReportTheme(v string) *ListCustomAgentResponseBodyDataContent {
	s.WebReportTheme = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) SetWorkspaceId(v string) *ListCustomAgentResponseBodyDataContent {
	s.WorkspaceId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContent) Validate() error {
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

type ListCustomAgentResponseBodyDataContentCallbackConfig struct {
	// The callback tool invocation parameters.
	//
	// example:
	//
	// {"ID":"test"}
	CallbackArgs *string `json:"CallbackArgs,omitempty" xml:"CallbackArgs,omitempty"`
	// The prompt for generating callback tool invocation parameters.
	//
	// example:
	//
	// send report to 123456@163.com
	CallbackPrompt *string `json:"CallbackPrompt,omitempty" xml:"CallbackPrompt,omitempty"`
	// The callback tool invocation timing.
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

func (s ListCustomAgentResponseBodyDataContentCallbackConfig) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBodyDataContentCallbackConfig) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) GetCallbackArgs() *string {
	return s.CallbackArgs
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) GetCallbackPrompt() *string {
	return s.CallbackPrompt
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) GetCallbackTime() *int32 {
	return s.CallbackTime
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) GetToolId() *string {
	return s.ToolId
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) GetType() *string {
	return s.Type
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) SetCallbackArgs(v string) *ListCustomAgentResponseBodyDataContentCallbackConfig {
	s.CallbackArgs = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) SetCallbackPrompt(v string) *ListCustomAgentResponseBodyDataContentCallbackConfig {
	s.CallbackPrompt = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) SetCallbackTime(v int32) *ListCustomAgentResponseBodyDataContentCallbackConfig {
	s.CallbackTime = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) SetToolId(v string) *ListCustomAgentResponseBodyDataContentCallbackConfig {
	s.ToolId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) SetType(v string) *ListCustomAgentResponseBodyDataContentCallbackConfig {
	s.Type = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentCallbackConfig) Validate() error {
	return dara.Validate(s)
}

type ListCustomAgentResponseBodyDataContentExecutionConfig struct {
	// The tendency of the agent to ask clarifying questions. This parameter takes effect only when **SkipAskHuman=false*	- and **SkipPlan=false**. Valid values: [0, 1].
	//
	// The following are some typical values:
	//
	// - 0.0: Do not ask questions at all. The agent does not ask the user any questions and executes directly after generating the plan without confirmation.
	//
	// - 0.1: Confirm plan only. The agent only asks for confirmation of the generated plan without additional questions about requirements or details.
	//
	// - 0.4: Ask questions when the task is blocked. The agent handles tasks autonomously by default and only asks questions when the task cannot proceed or be completed.
	//
	// - 0.7: Ask questions when key definitions are ambiguous. The agent proactively asks questions when there is critical ambiguity in the goals, scope, business definitions, or acceptance criteria.
	//
	// - 1.0: Full-process alignment. The agent proactively clarifies requirements during planning and execution, and continuously confirms when encountering important ambiguities, assumptions, or alternative approaches.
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
	// Specifies whether to prohibit user inquiries during the process.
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
	// Specifies whether to skip the web report confirmation.
	//
	// example:
	//
	// false
	SkipWebReportConfirm *bool `json:"SkipWebReportConfirm,omitempty" xml:"SkipWebReportConfirm,omitempty"`
}

func (s ListCustomAgentResponseBodyDataContentExecutionConfig) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBodyDataContentExecutionConfig) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) GetClarificationTendency() *float64 {
	return s.ClarificationTendency
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) GetForbiddenAppendDataSource() *bool {
	return s.ForbiddenAppendDataSource
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) GetSkipAskHuman() *bool {
	return s.SkipAskHuman
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) GetSkipPlan() *bool {
	return s.SkipPlan
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) GetSkipSqlConfirm() *bool {
	return s.SkipSqlConfirm
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) GetSkipWebReportConfirm() *bool {
	return s.SkipWebReportConfirm
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) SetClarificationTendency(v float64) *ListCustomAgentResponseBodyDataContentExecutionConfig {
	s.ClarificationTendency = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) SetForbiddenAppendDataSource(v bool) *ListCustomAgentResponseBodyDataContentExecutionConfig {
	s.ForbiddenAppendDataSource = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) SetSkipAskHuman(v bool) *ListCustomAgentResponseBodyDataContentExecutionConfig {
	s.SkipAskHuman = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) SetSkipPlan(v bool) *ListCustomAgentResponseBodyDataContentExecutionConfig {
	s.SkipPlan = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) SetSkipSqlConfirm(v bool) *ListCustomAgentResponseBodyDataContentExecutionConfig {
	s.SkipSqlConfirm = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) SetSkipWebReportConfirm(v bool) *ListCustomAgentResponseBodyDataContentExecutionConfig {
	s.SkipWebReportConfirm = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentExecutionConfig) Validate() error {
	return dara.Validate(s)
}

type ListCustomAgentResponseBodyDataContentKnowledgeConfigList struct {
	// The access type.
	//
	// - mcp: Access via MCP.
	//
	// - dms_kb: Access via DMS knowledge base.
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
	// The MCP server ID.
	//
	// example:
	//
	// nhdpt9adf6ac**********ca
	McpServerId *string `json:"McpServerId,omitempty" xml:"McpServerId,omitempty"`
}

func (s ListCustomAgentResponseBodyDataContentKnowledgeConfigList) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBodyDataContentKnowledgeConfigList) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeConfigList) GetAccessType() *string {
	return s.AccessType
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeConfigList) GetKbUuid() *string {
	return s.KbUuid
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeConfigList) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeConfigList) SetAccessType(v string) *ListCustomAgentResponseBodyDataContentKnowledgeConfigList {
	s.AccessType = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeConfigList) SetKbUuid(v string) *ListCustomAgentResponseBodyDataContentKnowledgeConfigList {
	s.KbUuid = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeConfigList) SetMcpServerId(v string) *ListCustomAgentResponseBodyDataContentKnowledgeConfigList {
	s.McpServerId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeConfigList) Validate() error {
	return dara.Validate(s)
}

type ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList struct {
	// The DMS database ID.
	//
	// example:
	//
	// 69293629
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The DMS instance ID.
	//
	// example:
	//
	// 2979631
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The knowledge UUID.
	//
	// example:
	//
	// 7ca8f50d78234******e87
	KnowledgeUuid *string `json:"KnowledgeUuid,omitempty" xml:"KnowledgeUuid,omitempty"`
	// The knowledge semantic type.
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

func (s ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) GetDbId() *string {
	return s.DbId
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) GetKnowledgeUuid() *string {
	return s.KnowledgeUuid
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) GetType() *string {
	return s.Type
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) SetDbId(v string) *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList {
	s.DbId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) SetInstanceId(v string) *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList {
	s.InstanceId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) SetKnowledgeUuid(v string) *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList {
	s.KnowledgeUuid = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) SetType(v string) *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList {
	s.Type = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentKnowledgeSemanticConfigList) Validate() error {
	return dara.Validate(s)
}

type ListCustomAgentResponseBodyDataContentOntologyConfigList struct {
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

func (s ListCustomAgentResponseBodyDataContentOntologyConfigList) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBodyDataContentOntologyConfigList) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBodyDataContentOntologyConfigList) GetBusinessSpaceId() *string {
	return s.BusinessSpaceId
}

func (s *ListCustomAgentResponseBodyDataContentOntologyConfigList) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *ListCustomAgentResponseBodyDataContentOntologyConfigList) GetKnowledgeSpaceId() *string {
	return s.KnowledgeSpaceId
}

func (s *ListCustomAgentResponseBodyDataContentOntologyConfigList) SetBusinessSpaceId(v string) *ListCustomAgentResponseBodyDataContentOntologyConfigList {
	s.BusinessSpaceId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentOntologyConfigList) SetInstanceUuid(v string) *ListCustomAgentResponseBodyDataContentOntologyConfigList {
	s.InstanceUuid = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentOntologyConfigList) SetKnowledgeSpaceId(v string) *ListCustomAgentResponseBodyDataContentOntologyConfigList {
	s.KnowledgeSpaceId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentOntologyConfigList) Validate() error {
	return dara.Validate(s)
}

type ListCustomAgentResponseBodyDataContentScheduleTaskConfig struct {
	// The cron expression for scheduled execution.
	//
	// example:
	//
	// 0 0 0 ? 	- 1-7
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// The query for the scheduled task.
	//
	// example:
	//
	// Analyze this data and provide a brief report
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The referenced historical session ID.
	//
	// example:
	//
	// 4m24*****mg7j2v
	RelatedSessionId *string `json:"RelatedSessionId,omitempty" xml:"RelatedSessionId,omitempty"`
}

func (s ListCustomAgentResponseBodyDataContentScheduleTaskConfig) String() string {
	return dara.Prettify(s)
}

func (s ListCustomAgentResponseBodyDataContentScheduleTaskConfig) GoString() string {
	return s.String()
}

func (s *ListCustomAgentResponseBodyDataContentScheduleTaskConfig) GetCronExpression() *string {
	return s.CronExpression
}

func (s *ListCustomAgentResponseBodyDataContentScheduleTaskConfig) GetQuery() *string {
	return s.Query
}

func (s *ListCustomAgentResponseBodyDataContentScheduleTaskConfig) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *ListCustomAgentResponseBodyDataContentScheduleTaskConfig) SetCronExpression(v string) *ListCustomAgentResponseBodyDataContentScheduleTaskConfig {
	s.CronExpression = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentScheduleTaskConfig) SetQuery(v string) *ListCustomAgentResponseBodyDataContentScheduleTaskConfig {
	s.Query = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentScheduleTaskConfig) SetRelatedSessionId(v string) *ListCustomAgentResponseBodyDataContentScheduleTaskConfig {
	s.RelatedSessionId = &v
	return s
}

func (s *ListCustomAgentResponseBodyDataContentScheduleTaskConfig) Validate() error {
	return dara.Validate(s)
}
