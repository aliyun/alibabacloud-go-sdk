// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListResponseRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListResponseRulesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListResponseRulesResponseBody
	GetNextToken() *string
	SetPageNumber(v int32) *ListResponseRulesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListResponseRulesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListResponseRulesResponseBody
	GetRequestId() *string
	SetResponseRules(v []*ListResponseRulesResponseBodyResponseRules) *ListResponseRulesResponseBody
	GetResponseRules() []*ListResponseRulesResponseBodyResponseRules
	SetTotalCount(v int32) *ListResponseRulesResponseBody
	GetTotalCount() *int32
}

type ListResponseRulesResponseBody struct {
	// The maximum number of records returned for the current request.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The position to which the current call has read. An empty value indicates that all data has been read.
	//
	// This parameter is required.
	//
	// example:
	//
	// AAAAASLVeIxed4466E0LVmGkzwS6hJKd9DGVGMDRM6Lu****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number of the current page.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9AAA9ED9-78F4-5021-86DC-D51C7511****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of automatic response rules.
	ResponseRules []*ListResponseRulesResponseBodyResponseRules `json:"ResponseRules,omitempty" xml:"ResponseRules,omitempty" type:"Repeated"`
	// The total number of data records that meet the request conditions. This parameter is optional and is not returned by default.
	//
	// example:
	//
	// 57
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListResponseRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListResponseRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListResponseRulesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListResponseRulesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListResponseRulesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListResponseRulesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListResponseRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListResponseRulesResponseBody) GetResponseRules() []*ListResponseRulesResponseBodyResponseRules {
	return s.ResponseRules
}

func (s *ListResponseRulesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListResponseRulesResponseBody) SetMaxResults(v int32) *ListResponseRulesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListResponseRulesResponseBody) SetNextToken(v string) *ListResponseRulesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListResponseRulesResponseBody) SetPageNumber(v int32) *ListResponseRulesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListResponseRulesResponseBody) SetPageSize(v int32) *ListResponseRulesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListResponseRulesResponseBody) SetRequestId(v string) *ListResponseRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListResponseRulesResponseBody) SetResponseRules(v []*ListResponseRulesResponseBodyResponseRules) *ListResponseRulesResponseBody {
	s.ResponseRules = v
	return s
}

func (s *ListResponseRulesResponseBody) SetTotalCount(v int32) *ListResponseRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListResponseRulesResponseBody) Validate() error {
	if s.ResponseRules != nil {
		for _, item := range s.ResponseRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListResponseRulesResponseBodyResponseRules struct {
	// The SHA-256 digest of the current version of the response rule, represented as a 64-character hexadecimal string. This value can be used to determine whether the rule configuration or status has changed.
	//
	// example:
	//
	// f47ac10b58cc4372a5670e02b2c3d479d953f519dda84eddb5724607520171a3
	ContentHash *string `json:"ContentHash,omitempty" xml:"ContentHash,omitempty"`
	// The creation time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1769843323000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The configuration of the action executed by the automated response rule. For changeOwner, the owner is the numeric user ID of the RAM user. For addEventTag and deleteEventTag, the eventTag is a JSON array string.
	//
	// example:
	//
	// [{"actionType":"doPlaybook","playbookName":"block waf IP","playbookUuid":"system_aliyun_waf_whole_process_book","disposeParam":{"period":"7d"}}]
	ResponseActionConfig *string `json:"ResponseActionConfig,omitempty" xml:"ResponseActionConfig,omitempty"`
	// The action type of the automated response rule. Valid values:
	//
	// - doPlaybook: Executes a playbook.
	//
	// - changeEventStatus: Updates the event status.
	//
	// - changeThreatLevel: Updates the threat level of the event.
	//
	// - addEventTag: Adds an event tag.
	//
	// - deleteEventTag: Deletes an event tag.
	//
	// - alertWhitelist: Adds an alert to the whitelist.
	//
	// - changeOwner: Changes the event owner.
	//
	// example:
	//
	// doPlaybook
	ResponseActionType *string `json:"ResponseActionType,omitempty" xml:"ResponseActionType,omitempty"`
	// The trigger condition configuration of the rule.
	//
	// example:
	//
	// [{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"}}]
	ResponseExecutionCondition *string `json:"ResponseExecutionCondition,omitempty" xml:"ResponseExecutionCondition,omitempty"`
	// The execution mode of the response rule. EXECUTE indicates formal execution, and configured actions are executed when a match occurs. WATCH indicates observation only, where match results are recorded but no actions are executed. Legacy rules without a configured execution mode return EXECUTE.
	//
	// example:
	//
	// WATCH
	ResponseExecutionMode *string `json:"ResponseExecutionMode,omitempty" xml:"ResponseExecutionMode,omitempty"`
	// The ID of the automatic response rule.
	//
	// example:
	//
	// 403235
	ResponseRuleId *string `json:"ResponseRuleId,omitempty" xml:"ResponseRuleId,omitempty"`
	// The name of the automatic response rule.
	//
	// example:
	//
	// Send Notification When Generating Urgent Incident
	ResponseRuleName *string `json:"ResponseRuleName,omitempty" xml:"ResponseRuleName,omitempty"`
	// The execution priority of the automatic response rule.
	//
	// example:
	//
	// 1
	ResponseRulePriority *int32 `json:"ResponseRulePriority,omitempty" xml:"ResponseRulePriority,omitempty"`
	// The remarks of the response rule.
	//
	// example:
	//
	// Send a notification when Security Center detects high-risk or critical malicious process (cloud antivirus) alerts. Only notify, do not take action
	ResponseRuleRemark *string `json:"ResponseRuleRemark,omitempty" xml:"ResponseRuleRemark,omitempty"`
	// The status of the automatic response rule. Valid values:
	//
	// - 0: Disabled.
	//
	// - 100: Enabled.
	//
	// example:
	//
	// 0
	ResponseRuleStatus *int32 `json:"ResponseRuleStatus,omitempty" xml:"ResponseRuleStatus,omitempty"`
	// The type of the response rule. Valid values:
	//
	// - preset: Preset.
	//
	// - custom: Custom.
	//
	// example:
	//
	// custom
	ResponseRuleType *string `json:"ResponseRuleType,omitempty" xml:"ResponseRuleType,omitempty"`
	// The trigger type of the automatic response rule. Valid values:
	//
	// - event: Event occurrence.
	//
	// - event_update: Event update.
	//
	// - alert: Alert occurrence.
	//
	// example:
	//
	// event
	ResponseTriggerType *string `json:"ResponseTriggerType,omitempty" xml:"ResponseTriggerType,omitempty"`
	// The update time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1769843323000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s ListResponseRulesResponseBodyResponseRules) String() string {
	return dara.Prettify(s)
}

func (s ListResponseRulesResponseBodyResponseRules) GoString() string {
	return s.String()
}

func (s *ListResponseRulesResponseBodyResponseRules) GetContentHash() *string {
	return s.ContentHash
}

func (s *ListResponseRulesResponseBodyResponseRules) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseActionConfig() *string {
	return s.ResponseActionConfig
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseActionType() *string {
	return s.ResponseActionType
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseExecutionCondition() *string {
	return s.ResponseExecutionCondition
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseExecutionMode() *string {
	return s.ResponseExecutionMode
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseRuleId() *string {
	return s.ResponseRuleId
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseRuleName() *string {
	return s.ResponseRuleName
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseRulePriority() *int32 {
	return s.ResponseRulePriority
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseRuleRemark() *string {
	return s.ResponseRuleRemark
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseRuleStatus() *int32 {
	return s.ResponseRuleStatus
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseRuleType() *string {
	return s.ResponseRuleType
}

func (s *ListResponseRulesResponseBodyResponseRules) GetResponseTriggerType() *string {
	return s.ResponseTriggerType
}

func (s *ListResponseRulesResponseBodyResponseRules) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *ListResponseRulesResponseBodyResponseRules) SetContentHash(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ContentHash = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetCreateTime(v int64) *ListResponseRulesResponseBodyResponseRules {
	s.CreateTime = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseActionConfig(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseActionConfig = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseActionType(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseActionType = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseExecutionCondition(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseExecutionCondition = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseExecutionMode(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseExecutionMode = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseRuleId(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseRuleId = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseRuleName(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseRuleName = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseRulePriority(v int32) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseRulePriority = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseRuleRemark(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseRuleRemark = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseRuleStatus(v int32) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseRuleStatus = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseRuleType(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseRuleType = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetResponseTriggerType(v string) *ListResponseRulesResponseBodyResponseRules {
	s.ResponseTriggerType = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) SetUpdateTime(v int64) *ListResponseRulesResponseBodyResponseRules {
	s.UpdateTime = &v
	return s
}

func (s *ListResponseRulesResponseBodyResponseRules) Validate() error {
	return dara.Validate(s)
}
