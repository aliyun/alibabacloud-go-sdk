// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCustomAgentShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallbackConfigShrink(v string) *ModifyCustomAgentShrinkRequest
	GetCallbackConfigShrink() *string
	SetCustomAgentId(v string) *ModifyCustomAgentShrinkRequest
	GetCustomAgentId() *string
	SetDMSUnit(v string) *ModifyCustomAgentShrinkRequest
	GetDMSUnit() *string
	SetDataJson(v string) *ModifyCustomAgentShrinkRequest
	GetDataJson() *string
	SetDescription(v string) *ModifyCustomAgentShrinkRequest
	GetDescription() *string
	SetExecutionConfigShrink(v string) *ModifyCustomAgentShrinkRequest
	GetExecutionConfigShrink() *string
	SetInstruction(v string) *ModifyCustomAgentShrinkRequest
	GetInstruction() *string
	SetKnowledge(v string) *ModifyCustomAgentShrinkRequest
	GetKnowledge() *string
	SetKnowledgeConfigListShrink(v string) *ModifyCustomAgentShrinkRequest
	GetKnowledgeConfigListShrink() *string
	SetKnowledgeSemanticConfigListShrink(v string) *ModifyCustomAgentShrinkRequest
	GetKnowledgeSemanticConfigListShrink() *string
	SetName(v string) *ModifyCustomAgentShrinkRequest
	GetName() *string
	SetOntologyConfigListShrink(v string) *ModifyCustomAgentShrinkRequest
	GetOntologyConfigListShrink() *string
	SetRecommendQuestionListShrink(v string) *ModifyCustomAgentShrinkRequest
	GetRecommendQuestionListShrink() *string
	SetRelatedSessionId(v string) *ModifyCustomAgentShrinkRequest
	GetRelatedSessionId() *string
	SetScheduleTaskConfigShrink(v string) *ModifyCustomAgentShrinkRequest
	GetScheduleTaskConfigShrink() *string
	SetTextReportConfig(v string) *ModifyCustomAgentShrinkRequest
	GetTextReportConfig() *string
	SetUserSpecifiedSkillListShrink(v string) *ModifyCustomAgentShrinkRequest
	GetUserSpecifiedSkillListShrink() *string
	SetWebReportConfig(v string) *ModifyCustomAgentShrinkRequest
	GetWebReportConfig() *string
	SetWebReportTheme(v string) *ModifyCustomAgentShrinkRequest
	GetWebReportTheme() *string
	SetWorkspaceId(v string) *ModifyCustomAgentShrinkRequest
	GetWorkspaceId() *string
}

type ModifyCustomAgentShrinkRequest struct {
	// The callback feature configuration.
	CallbackConfigShrink *string `json:"CallbackConfig,omitempty" xml:"CallbackConfig,omitempty"`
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
	ExecutionConfigShrink *string `json:"ExecutionConfig,omitempty" xml:"ExecutionConfig,omitempty"`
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
	KnowledgeConfigListShrink *string `json:"KnowledgeConfigList,omitempty" xml:"KnowledgeConfigList,omitempty"`
	// The knowledge semantic configuration list.
	KnowledgeSemanticConfigListShrink *string `json:"KnowledgeSemanticConfigList,omitempty" xml:"KnowledgeSemanticConfigList,omitempty"`
	// The name of the custom agent.
	//
	// example:
	//
	// Agent test name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ontology configuration list.
	OntologyConfigListShrink *string `json:"OntologyConfigList,omitempty" xml:"OntologyConfigList,omitempty"`
	// The list of recommended questions.
	//
	// - You can configure up to 10 recommended questions.
	RecommendQuestionListShrink *string `json:"RecommendQuestionList,omitempty" xml:"RecommendQuestionList,omitempty"`
	// The ID of the referenced historical session.
	//
	// example:
	//
	// ski-sldk8v******3owd
	RelatedSessionId *string `json:"RelatedSessionId,omitempty" xml:"RelatedSessionId,omitempty"`
	// The scheduled task configuration.
	ScheduleTaskConfigShrink *string `json:"ScheduleTaskConfig,omitempty" xml:"ScheduleTaskConfig,omitempty"`
	// The text report format.
	//
	//  - Input limit: up to 10,000 characters.
	//
	// example:
	//
	// The text report requires that all numbers be spelled out as words instead of using Arabic numerals
	TextReportConfig *string `json:"TextReportConfig,omitempty" xml:"TextReportConfig,omitempty"`
	// The list of user-specified skills.
	UserSpecifiedSkillListShrink *string `json:"UserSpecifiedSkillList,omitempty" xml:"UserSpecifiedSkillList,omitempty"`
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

func (s ModifyCustomAgentShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyCustomAgentShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyCustomAgentShrinkRequest) GetCallbackConfigShrink() *string {
	return s.CallbackConfigShrink
}

func (s *ModifyCustomAgentShrinkRequest) GetCustomAgentId() *string {
	return s.CustomAgentId
}

func (s *ModifyCustomAgentShrinkRequest) GetDMSUnit() *string {
	return s.DMSUnit
}

func (s *ModifyCustomAgentShrinkRequest) GetDataJson() *string {
	return s.DataJson
}

func (s *ModifyCustomAgentShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyCustomAgentShrinkRequest) GetExecutionConfigShrink() *string {
	return s.ExecutionConfigShrink
}

func (s *ModifyCustomAgentShrinkRequest) GetInstruction() *string {
	return s.Instruction
}

func (s *ModifyCustomAgentShrinkRequest) GetKnowledge() *string {
	return s.Knowledge
}

func (s *ModifyCustomAgentShrinkRequest) GetKnowledgeConfigListShrink() *string {
	return s.KnowledgeConfigListShrink
}

func (s *ModifyCustomAgentShrinkRequest) GetKnowledgeSemanticConfigListShrink() *string {
	return s.KnowledgeSemanticConfigListShrink
}

func (s *ModifyCustomAgentShrinkRequest) GetName() *string {
	return s.Name
}

func (s *ModifyCustomAgentShrinkRequest) GetOntologyConfigListShrink() *string {
	return s.OntologyConfigListShrink
}

func (s *ModifyCustomAgentShrinkRequest) GetRecommendQuestionListShrink() *string {
	return s.RecommendQuestionListShrink
}

func (s *ModifyCustomAgentShrinkRequest) GetRelatedSessionId() *string {
	return s.RelatedSessionId
}

func (s *ModifyCustomAgentShrinkRequest) GetScheduleTaskConfigShrink() *string {
	return s.ScheduleTaskConfigShrink
}

func (s *ModifyCustomAgentShrinkRequest) GetTextReportConfig() *string {
	return s.TextReportConfig
}

func (s *ModifyCustomAgentShrinkRequest) GetUserSpecifiedSkillListShrink() *string {
	return s.UserSpecifiedSkillListShrink
}

func (s *ModifyCustomAgentShrinkRequest) GetWebReportConfig() *string {
	return s.WebReportConfig
}

func (s *ModifyCustomAgentShrinkRequest) GetWebReportTheme() *string {
	return s.WebReportTheme
}

func (s *ModifyCustomAgentShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ModifyCustomAgentShrinkRequest) SetCallbackConfigShrink(v string) *ModifyCustomAgentShrinkRequest {
	s.CallbackConfigShrink = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetCustomAgentId(v string) *ModifyCustomAgentShrinkRequest {
	s.CustomAgentId = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetDMSUnit(v string) *ModifyCustomAgentShrinkRequest {
	s.DMSUnit = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetDataJson(v string) *ModifyCustomAgentShrinkRequest {
	s.DataJson = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetDescription(v string) *ModifyCustomAgentShrinkRequest {
	s.Description = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetExecutionConfigShrink(v string) *ModifyCustomAgentShrinkRequest {
	s.ExecutionConfigShrink = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetInstruction(v string) *ModifyCustomAgentShrinkRequest {
	s.Instruction = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetKnowledge(v string) *ModifyCustomAgentShrinkRequest {
	s.Knowledge = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetKnowledgeConfigListShrink(v string) *ModifyCustomAgentShrinkRequest {
	s.KnowledgeConfigListShrink = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetKnowledgeSemanticConfigListShrink(v string) *ModifyCustomAgentShrinkRequest {
	s.KnowledgeSemanticConfigListShrink = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetName(v string) *ModifyCustomAgentShrinkRequest {
	s.Name = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetOntologyConfigListShrink(v string) *ModifyCustomAgentShrinkRequest {
	s.OntologyConfigListShrink = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetRecommendQuestionListShrink(v string) *ModifyCustomAgentShrinkRequest {
	s.RecommendQuestionListShrink = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetRelatedSessionId(v string) *ModifyCustomAgentShrinkRequest {
	s.RelatedSessionId = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetScheduleTaskConfigShrink(v string) *ModifyCustomAgentShrinkRequest {
	s.ScheduleTaskConfigShrink = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetTextReportConfig(v string) *ModifyCustomAgentShrinkRequest {
	s.TextReportConfig = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetUserSpecifiedSkillListShrink(v string) *ModifyCustomAgentShrinkRequest {
	s.UserSpecifiedSkillListShrink = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetWebReportConfig(v string) *ModifyCustomAgentShrinkRequest {
	s.WebReportConfig = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetWebReportTheme(v string) *ModifyCustomAgentShrinkRequest {
	s.WebReportTheme = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) SetWorkspaceId(v string) *ModifyCustomAgentShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ModifyCustomAgentShrinkRequest) Validate() error {
	return dara.Validate(s)
}
