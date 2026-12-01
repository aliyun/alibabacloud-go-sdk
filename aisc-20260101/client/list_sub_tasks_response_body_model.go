// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSubTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListSubTasksResponseBodyData) *ListSubTasksResponseBody
	GetData() []*ListSubTasksResponseBodyData
	SetPageInfo(v *ListSubTasksResponseBodyPageInfo) *ListSubTasksResponseBody
	GetPageInfo() *ListSubTasksResponseBodyPageInfo
	SetRequestId(v string) *ListSubTasksResponseBody
	GetRequestId() *string
}

type ListSubTasksResponseBody struct {
	// The list of task results.
	Data []*ListSubTasksResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The pagination information.
	PageInfo *ListSubTasksResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 9FDE3D6F-26BD-5937-B0E5-8F47962B****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListSubTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBody) GetData() []*ListSubTasksResponseBodyData {
	return s.Data
}

func (s *ListSubTasksResponseBody) GetPageInfo() *ListSubTasksResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListSubTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSubTasksResponseBody) SetData(v []*ListSubTasksResponseBodyData) *ListSubTasksResponseBody {
	s.Data = v
	return s
}

func (s *ListSubTasksResponseBody) SetPageInfo(v *ListSubTasksResponseBodyPageInfo) *ListSubTasksResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListSubTasksResponseBody) SetRequestId(v string) *ListSubTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSubTasksResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSubTasksResponseBodyData struct {
	// The display name of the agent. It is parsed from the application information based on the subtask target. This field is empty if the application record is missing.
	//
	// example:
	//
	// agent-01
	AgentName *string `json:"AgentName,omitempty" xml:"AgentName,omitempty"`
	// The hash value of the uploaded file.
	//
	// example:
	//
	// 03d1f08455e965cac0351eaa59256fd9
	FileHash *string `json:"FileHash,omitempty" xml:"FileHash,omitempty"`
	// The timestamp in milliseconds when the subtask finishes. This field is empty if the subtask has not finished.
	//
	// example:
	//
	// 1764036120000
	GmtTaskFinished *int64 `json:"GmtTaskFinished,omitempty" xml:"GmtTaskFinished,omitempty"`
	// The timestamp in milliseconds when the subtask starts. This field is empty if the subtask has not started.
	//
	// example:
	//
	// 1764036000000
	GmtTaskStart *int64 `json:"GmtTaskStart,omitempty" xml:"GmtTaskStart,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 4190063324899520
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The detection target.
	//
	// example:
	//
	// c7acb2f1264e4467887ef8f4c36c44ca1
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The task result message.
	TaskResultMessage *ListSubTasksResponseBodyDataTaskResultMessage `json:"TaskResultMessage,omitempty" xml:"TaskResultMessage,omitempty" type:"Struct"`
	// The task status.
	//
	// example:
	//
	// success
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
}

func (s ListSubTasksResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyData) GetAgentName() *string {
	return s.AgentName
}

func (s *ListSubTasksResponseBodyData) GetFileHash() *string {
	return s.FileHash
}

func (s *ListSubTasksResponseBodyData) GetGmtTaskFinished() *int64 {
	return s.GmtTaskFinished
}

func (s *ListSubTasksResponseBodyData) GetGmtTaskStart() *int64 {
	return s.GmtTaskStart
}

func (s *ListSubTasksResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *ListSubTasksResponseBodyData) GetTarget() *string {
	return s.Target
}

func (s *ListSubTasksResponseBodyData) GetTaskResultMessage() *ListSubTasksResponseBodyDataTaskResultMessage {
	return s.TaskResultMessage
}

func (s *ListSubTasksResponseBodyData) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *ListSubTasksResponseBodyData) SetAgentName(v string) *ListSubTasksResponseBodyData {
	s.AgentName = &v
	return s
}

func (s *ListSubTasksResponseBodyData) SetFileHash(v string) *ListSubTasksResponseBodyData {
	s.FileHash = &v
	return s
}

func (s *ListSubTasksResponseBodyData) SetGmtTaskFinished(v int64) *ListSubTasksResponseBodyData {
	s.GmtTaskFinished = &v
	return s
}

func (s *ListSubTasksResponseBodyData) SetGmtTaskStart(v int64) *ListSubTasksResponseBodyData {
	s.GmtTaskStart = &v
	return s
}

func (s *ListSubTasksResponseBodyData) SetId(v int64) *ListSubTasksResponseBodyData {
	s.Id = &v
	return s
}

func (s *ListSubTasksResponseBodyData) SetTarget(v string) *ListSubTasksResponseBodyData {
	s.Target = &v
	return s
}

func (s *ListSubTasksResponseBodyData) SetTaskResultMessage(v *ListSubTasksResponseBodyDataTaskResultMessage) *ListSubTasksResponseBodyData {
	s.TaskResultMessage = v
	return s
}

func (s *ListSubTasksResponseBodyData) SetTaskStatus(v string) *ListSubTasksResponseBodyData {
	s.TaskStatus = &v
	return s
}

func (s *ListSubTasksResponseBodyData) Validate() error {
	if s.TaskResultMessage != nil {
		if err := s.TaskResultMessage.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessage struct {
	// The check result of the full check task, which provides the status and description for each check item.
	FullCheckResult *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult `json:"FullCheckResult,omitempty" xml:"FullCheckResult,omitempty" type:"Struct"`
	// The Skill check task result.
	SkillCheckResult *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult `json:"SkillCheckResult,omitempty" xml:"SkillCheckResult,omitempty" type:"Struct"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessage) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessage) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessage) GetFullCheckResult() *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult {
	return s.FullCheckResult
}

func (s *ListSubTasksResponseBodyDataTaskResultMessage) GetSkillCheckResult() *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult {
	return s.SkillCheckResult
}

func (s *ListSubTasksResponseBodyDataTaskResultMessage) SetFullCheckResult(v *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) *ListSubTasksResponseBodyDataTaskResultMessage {
	s.FullCheckResult = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessage) SetSkillCheckResult(v *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) *ListSubTasksResponseBodyDataTaskResultMessage {
	s.SkillCheckResult = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessage) Validate() error {
	if s.FullCheckResult != nil {
		if err := s.FullCheckResult.Validate(); err != nil {
			return err
		}
	}
	if s.SkillCheckResult != nil {
		if err := s.SkillCheckResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult struct {
	// The result of the asset scanning check item.
	AssetScan *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan `json:"AssetScan,omitempty" xml:"AssetScan,omitempty" type:"Struct"`
	// The result of the health check item.
	HealthCheck *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck `json:"HealthCheck,omitempty" xml:"HealthCheck,omitempty" type:"Struct"`
	// The result of the MCP detection check item. If the detector is not integrated, the result defaults to success.
	McpCheck *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck `json:"McpCheck,omitempty" xml:"McpCheck,omitempty" type:"Struct"`
	// The result of the memory check item. If the detector is not connected, the result defaults to success.
	MemoryCheck *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck `json:"MemoryCheck,omitempty" xml:"MemoryCheck,omitempty" type:"Struct"`
	// The result of the session check item. If the detector is not connected, the result defaults to success.
	SessionCheck *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck `json:"SessionCheck,omitempty" xml:"SessionCheck,omitempty" type:"Struct"`
	// The result of the Skill file check item.
	SkillCheck *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck `json:"SkillCheck,omitempty" xml:"SkillCheck,omitempty" type:"Struct"`
	// The result of the vulnerability scanning check item.
	VulScan *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan `json:"VulScan,omitempty" xml:"VulScan,omitempty" type:"Struct"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) GetAssetScan() *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan {
	return s.AssetScan
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) GetHealthCheck() *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck {
	return s.HealthCheck
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) GetMcpCheck() *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck {
	return s.McpCheck
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) GetMemoryCheck() *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck {
	return s.MemoryCheck
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) GetSessionCheck() *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck {
	return s.SessionCheck
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) GetSkillCheck() *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck {
	return s.SkillCheck
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) GetVulScan() *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan {
	return s.VulScan
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) SetAssetScan(v *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult {
	s.AssetScan = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) SetHealthCheck(v *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult {
	s.HealthCheck = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) SetMcpCheck(v *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult {
	s.McpCheck = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) SetMemoryCheck(v *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult {
	s.MemoryCheck = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) SetSessionCheck(v *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult {
	s.SessionCheck = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) SetSkillCheck(v *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult {
	s.SkillCheck = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) SetVulScan(v *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult {
	s.VulScan = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResult) Validate() error {
	if s.AssetScan != nil {
		if err := s.AssetScan.Validate(); err != nil {
			return err
		}
	}
	if s.HealthCheck != nil {
		if err := s.HealthCheck.Validate(); err != nil {
			return err
		}
	}
	if s.McpCheck != nil {
		if err := s.McpCheck.Validate(); err != nil {
			return err
		}
	}
	if s.MemoryCheck != nil {
		if err := s.MemoryCheck.Validate(); err != nil {
			return err
		}
	}
	if s.SessionCheck != nil {
		if err := s.SessionCheck.Validate(); err != nil {
			return err
		}
	}
	if s.SkillCheck != nil {
		if err := s.SkillCheck.Validate(); err != nil {
			return err
		}
	}
	if s.VulScan != nil {
		if err := s.VulScan.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan struct {
	// The result description of the check item, such as the cause of failure, the cause of skipping, or the delivered policy ID.
	//
	// example:
	//
	// dispatched
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The progress percentage of the check item. Valid values: 0 to 100. This field is not used in the current version.
	//
	// example:
	//
	// 100
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The status of the check item. Valid values: init, running, success, failed, timeout, and skipped.
	//
	// example:
	//
	// success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The policy ID corresponding to the check item. This field is used only by the health check item.
	//
	// example:
	//
	// 1001
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) GetMessage() *string {
	return s.Message
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) GetPercent() *int32 {
	return s.Percent
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) GetStatus() *string {
	return s.Status
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) SetMessage(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan {
	s.Message = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) SetPercent(v int32) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan {
	s.Percent = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) SetStatus(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan {
	s.Status = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) SetStrategyId(v int64) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan {
	s.StrategyId = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultAssetScan) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck struct {
	// The result description of the check item, such as the cause of failure, the cause of skipping, or the delivered policy ID.
	//
	// example:
	//
	// strategyId=1001
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The progress percentage of the check item. Valid values: 0 to 100. This field is not used in the current version.
	//
	// example:
	//
	// 100
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The status of the check item. Valid values: init, running, success, failed, timeout, and skipped.
	//
	// example:
	//
	// success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The policy ID corresponding to the check item. This field is used only by the health check item.
	//
	// example:
	//
	// 1001
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) GetMessage() *string {
	return s.Message
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) GetPercent() *int32 {
	return s.Percent
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) GetStatus() *string {
	return s.Status
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) SetMessage(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck {
	s.Message = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) SetPercent(v int32) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck {
	s.Percent = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) SetStatus(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck {
	s.Status = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) SetStrategyId(v int64) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck {
	s.StrategyId = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultHealthCheck) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck struct {
	// The result description of the check item, such as the cause of failure, the cause of skipping, or the delivered policy ID.
	//
	// example:
	//
	// mcp check task created, detector not implemented yet
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The progress percentage of the check item. Valid values: 0 to 100. This field is not used in the current version.
	//
	// example:
	//
	// 100
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The status of the check item. Valid values: init, running, success, failed, timeout, and skipped.
	//
	// example:
	//
	// success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The policy ID corresponding to the check item. This field is used only by the health check item.
	//
	// example:
	//
	// 1001
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) GetMessage() *string {
	return s.Message
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) GetPercent() *int32 {
	return s.Percent
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) GetStatus() *string {
	return s.Status
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) SetMessage(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck {
	s.Message = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) SetPercent(v int32) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck {
	s.Percent = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) SetStatus(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck {
	s.Status = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) SetStrategyId(v int64) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck {
	s.StrategyId = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMcpCheck) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck struct {
	// The result description of the check item, such as the cause of failure, the cause of skipping, or the delivered policy ID.
	//
	// example:
	//
	// memory check task created, detector not implemented yet
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The progress percentage of the check item. Valid values: 0 to 100. This field is not used in the current version.
	//
	// example:
	//
	// 100
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The status of the check item. Valid values: init, running, success, failed, timeout, and skipped.
	//
	// example:
	//
	// success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The policy ID corresponding to the check item. This field is used only by the health check item.
	//
	// example:
	//
	// 1001
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) GetMessage() *string {
	return s.Message
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) GetPercent() *int32 {
	return s.Percent
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) GetStatus() *string {
	return s.Status
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) SetMessage(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck {
	s.Message = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) SetPercent(v int32) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck {
	s.Percent = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) SetStatus(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck {
	s.Status = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) SetStrategyId(v int64) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck {
	s.StrategyId = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultMemoryCheck) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck struct {
	// The result description of the check item, such as the cause of failure, the cause of skipping, or the delivered policy ID.
	//
	// example:
	//
	// session check task created, detector not implemented yet
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The progress percentage of the check item. Valid values: 0 to 100. This field is not used in the current version.
	//
	// example:
	//
	// 100
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The status of the check item. Valid values: init, running, success, failed, timeout, and skipped.
	//
	// example:
	//
	// success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The policy ID corresponding to the check item. This field is used only by the health check item.
	//
	// example:
	//
	// 1001
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) GetMessage() *string {
	return s.Message
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) GetPercent() *int32 {
	return s.Percent
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) GetStatus() *string {
	return s.Status
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) SetMessage(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck {
	s.Message = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) SetPercent(v int32) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck {
	s.Percent = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) SetStatus(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck {
	s.Status = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) SetStrategyId(v int64) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck {
	s.StrategyId = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSessionCheck) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck struct {
	// The result description of the check item, such as the cause of failure, the cause of skipping, or the delivered policy ID.
	//
	// example:
	//
	// dispatched
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The progress percentage of the check item. Valid values: 0 to 100. This field is not used in the current version.
	//
	// example:
	//
	// 100
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The status of the check item. Valid values: init, running, success, failed, timeout, and skipped.
	//
	// example:
	//
	// success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The policy ID corresponding to the check item. This field is used only by the health check item.
	//
	// example:
	//
	// 1001
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) GetMessage() *string {
	return s.Message
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) GetPercent() *int32 {
	return s.Percent
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) GetStatus() *string {
	return s.Status
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) SetMessage(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck {
	s.Message = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) SetPercent(v int32) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck {
	s.Percent = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) SetStatus(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck {
	s.Status = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) SetStrategyId(v int64) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck {
	s.StrategyId = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultSkillCheck) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan struct {
	// The result description of the check item, such as the cause of failure, the cause of skipping, or the delivered policy ID.
	//
	// example:
	//
	// submitted
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The progress percentage of the check item. Valid values: 0 to 100. This field is not used in the current version.
	//
	// example:
	//
	// 100
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The status of the check item. Valid values: init, running, success, failed, timeout, and skipped.
	//
	// example:
	//
	// success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The policy ID corresponding to the check item. This field is used only by the health check item.
	//
	// example:
	//
	// 1001
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) GetMessage() *string {
	return s.Message
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) GetPercent() *int32 {
	return s.Percent
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) GetStatus() *string {
	return s.Status
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) SetMessage(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan {
	s.Message = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) SetPercent(v int32) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan {
	s.Percent = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) SetStatus(v string) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan {
	s.Status = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) SetStrategyId(v int64) *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan {
	s.StrategyId = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageFullCheckResultVulScan) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult struct {
	// The temporary download URL for the English report of the Skill package.
	//
	// example:
	//
	// https://skill-****
	EnReportUrl *string `json:"EnReportUrl,omitempty" xml:"EnReportUrl,omitempty"`
	// The English risk name of the Skill package.
	//
	// example:
	//
	// Medium-Risk Skill
	EnRiskName *string `json:"EnRiskName,omitempty" xml:"EnRiskName,omitempty"`
	// The file check risk information.
	RiskInfo []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo `json:"RiskInfo,omitempty" xml:"RiskInfo,omitempty" type:"Repeated"`
	// The check score of the Skill package.
	//
	// example:
	//
	// 95
	Score *int32 `json:"Score,omitempty" xml:"Score,omitempty"`
	// The temporary download URL for the Chinese report of the Skill package.
	//
	// example:
	//
	// https://skill-****
	ZhReportUrl *string `json:"ZhReportUrl,omitempty" xml:"ZhReportUrl,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) GetEnReportUrl() *string {
	return s.EnReportUrl
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) GetEnRiskName() *string {
	return s.EnRiskName
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) GetRiskInfo() []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo {
	return s.RiskInfo
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) GetScore() *int32 {
	return s.Score
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) GetZhReportUrl() *string {
	return s.ZhReportUrl
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) SetEnReportUrl(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult {
	s.EnReportUrl = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) SetEnRiskName(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult {
	s.EnRiskName = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) SetRiskInfo(v []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult {
	s.RiskInfo = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) SetScore(v int32) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult {
	s.Score = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) SetZhReportUrl(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult {
	s.ZhReportUrl = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResult) Validate() error {
	if s.RiskInfo != nil {
		for _, item := range s.RiskInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo struct {
	// The list of file check risks.
	Ext *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt `json:"Ext,omitempty" xml:"Ext,omitempty" type:"Struct"`
	// The file path.
	//
	// example:
	//
	// /home/97e55e6af371836f/
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The result type of the check. Valid values:
	//
	// - **0**: No risk.
	//
	// - **1**: Risk detected.
	//
	// example:
	//
	// 1
	ResultType *string `json:"ResultType,omitempty" xml:"ResultType,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) GetExt() *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt {
	return s.Ext
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) GetPath() *string {
	return s.Path
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) GetResultType() *string {
	return s.ResultType
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) SetExt(v *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo {
	s.Ext = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) SetPath(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo {
	s.Path = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) SetResultType(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo {
	s.ResultType = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfo) Validate() error {
	if s.Ext != nil {
		if err := s.Ext.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt struct {
	// The configuration check risk.
	Config *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig `json:"Config,omitempty" xml:"Config,omitempty" type:"Struct"`
	// The security guardrail detection risk.
	Guardrail *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail `json:"Guardrail,omitempty" xml:"Guardrail,omitempty" type:"Struct"`
	// The sensitive information risk.
	Sensitive *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive `json:"Sensitive,omitempty" xml:"Sensitive,omitempty" type:"Struct"`
	// The virus detection risk.
	Virus []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus `json:"Virus,omitempty" xml:"Virus,omitempty" type:"Repeated"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) GetConfig() *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig {
	return s.Config
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) GetGuardrail() *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail {
	return s.Guardrail
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) GetSensitive() *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive {
	return s.Sensitive
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) GetVirus() []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus {
	return s.Virus
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) SetConfig(v *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt {
	s.Config = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) SetGuardrail(v *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt {
	s.Guardrail = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) SetSensitive(v *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt {
	s.Sensitive = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) SetVirus(v []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt {
	s.Virus = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExt) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	if s.Guardrail != nil {
		if err := s.Guardrail.Validate(); err != nil {
			return err
		}
	}
	if s.Sensitive != nil {
		if err := s.Sensitive.Validate(); err != nil {
			return err
		}
	}
	if s.Virus != nil {
		for _, item := range s.Virus {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig struct {
	// The list of risk details.
	Detail []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail `json:"Detail,omitempty" xml:"Detail,omitempty" type:"Repeated"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig) GetDetail() []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail {
	return s.Detail
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig) SetDetail(v []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig {
	s.Detail = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfig) Validate() error {
	if s.Detail != nil {
		for _, item := range s.Detail {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail struct {
	// The matched content.
	//
	// example:
	//
	// allowed-tools: Bash(agent-browser:*)
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The description.
	//
	// example:
	//
	// The skill configuration allows Bash execution via agent-browser:	- pattern without requiring user confirmation. This enables potentially dangerous command execution through the browser automation CLI.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the check item.
	//
	// example:
	//
	// Dangerous Tools Without Confirmation
	ItemName *string `json:"ItemName,omitempty" xml:"ItemName,omitempty"`
	// The line number of the matched content.
	//
	// example:
	//
	// 2555
	Line *string `json:"Line,omitempty" xml:"Line,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) GetContent() *string {
	return s.Content
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) GetDescription() *string {
	return s.Description
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) GetItemName() *string {
	return s.ItemName
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) GetLine() *string {
	return s.Line
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) SetContent(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail {
	s.Content = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) SetDescription(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail {
	s.Description = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) SetItemName(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail {
	s.ItemName = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) SetLine(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail {
	s.Line = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtConfigDetail) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail struct {
	// The list of risk details.
	Detail []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail `json:"Detail,omitempty" xml:"Detail,omitempty" type:"Repeated"`
	// The handling suggestion.
	//
	// example:
	//
	// block
	Suggestion *string `json:"Suggestion,omitempty" xml:"Suggestion,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail) GetDetail() []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail {
	return s.Detail
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail) GetSuggestion() *string {
	return s.Suggestion
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail) SetDetail(v []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail {
	s.Detail = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail) SetSuggestion(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail {
	s.Suggestion = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrail) Validate() error {
	if s.Detail != nil {
		for _, item := range s.Detail {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail struct {
	// The risk level. Valid values:
	//
	// - **high**: High risk.
	//
	// - **medium**: Medium risk.
	//
	// - **low**: Low risk.
	//
	// - **none**: No risk.
	//
	// example:
	//
	// high
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The list of result details.
	Result []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Repeated"`
	// The handling suggestion.
	//
	// example:
	//
	// block
	Suggestion *string `json:"Suggestion,omitempty" xml:"Suggestion,omitempty"`
	// The risk type.
	//
	// example:
	//
	// promptAttack
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) GetLevel() *string {
	return s.Level
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) GetResult() []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult {
	return s.Result
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) GetSuggestion() *string {
	return s.Suggestion
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) GetType() *string {
	return s.Type
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) SetLevel(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail {
	s.Level = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) SetResult(v []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail {
	s.Result = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) SetSuggestion(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail {
	s.Suggestion = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) SetType(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail {
	s.Type = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetail) Validate() error {
	if s.Result != nil {
		for _, item := range s.Result {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult struct {
	// The confidence level. Valid values: 0 to 100.
	//
	// example:
	//
	// 25
	Confidence *float32 `json:"Confidence,omitempty" xml:"Confidence,omitempty"`
	// The result description.
	//
	// example:
	//
	// Suspicious attacks.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The label information.
	//
	// example:
	//
	// attack
	Label *string `json:"Label,omitempty" xml:"Label,omitempty"`
	// The risk level. Valid values:
	//
	// - **high**: High risk.
	//
	// - **medium**: Medium risk.
	//
	// - **low**: Low risk.
	//
	// - **none**: No risk.
	//
	// example:
	//
	// high
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) GetConfidence() *float32 {
	return s.Confidence
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) GetDescription() *string {
	return s.Description
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) GetLabel() *string {
	return s.Label
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) GetLevel() *string {
	return s.Level
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) SetConfidence(v float32) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult {
	s.Confidence = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) SetDescription(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult {
	s.Description = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) SetLabel(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult {
	s.Label = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) SetLevel(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult {
	s.Level = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtGuardrailDetailResult) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive struct {
	// The list of risk details.
	Detail []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail `json:"Detail,omitempty" xml:"Detail,omitempty" type:"Repeated"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive) GetDetail() []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail {
	return s.Detail
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive) SetDetail(v []*ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive {
	s.Detail = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitive) Validate() error {
	if s.Detail != nil {
		for _, item := range s.Detail {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail struct {
	// The description.
	//
	// example:
	//
	// aliyun_ak_24
	Desc *string `json:"Desc,omitempty" xml:"Desc,omitempty"`
	// The list of sensitive information.
	Result []*string `json:"Result,omitempty" xml:"Result,omitempty" type:"Repeated"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail) GetDesc() *string {
	return s.Desc
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail) GetResult() []*string {
	return s.Result
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail) SetDesc(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail {
	s.Desc = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail) SetResult(v []*string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail {
	s.Result = v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtSensitiveDetail) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus struct {
	// The extended information field, which is a reserved parameter.
	//
	// example:
	//
	// {}
	Ext *string `json:"Ext,omitempty" xml:"Ext,omitempty"`
	// The risk score. The maximum score is 100.
	//
	// example:
	//
	// 100
	Score *int32 `json:"Score,omitempty" xml:"Score,omitempty"`
	// The virus type.
	//
	// example:
	//
	// Backdoor
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) GetExt() *string {
	return s.Ext
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) GetScore() *int32 {
	return s.Score
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) GetType() *string {
	return s.Type
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) SetExt(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus {
	s.Ext = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) SetScore(v int32) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus {
	s.Score = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) SetType(v string) *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus {
	s.Type = &v
	return s
}

func (s *ListSubTasksResponseBodyDataTaskResultMessageSkillCheckResultRiskInfoExtVirus) Validate() error {
	return dara.Validate(s)
}

type ListSubTasksResponseBodyPageInfo struct {
	// The number of entries displayed on the current page.
	//
	// example:
	//
	// 1
	Count *string `json:"Count,omitempty" xml:"Count,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The page size.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of records in the query result.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListSubTasksResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListSubTasksResponseBodyPageInfo) GetCount() *string {
	return s.Count
}

func (s *ListSubTasksResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListSubTasksResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSubTasksResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListSubTasksResponseBodyPageInfo) SetCount(v string) *ListSubTasksResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListSubTasksResponseBodyPageInfo) SetCurrentPage(v int32) *ListSubTasksResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListSubTasksResponseBodyPageInfo) SetPageSize(v int32) *ListSubTasksResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListSubTasksResponseBodyPageInfo) SetTotalCount(v int32) *ListSubTasksResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListSubTasksResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
