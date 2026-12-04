// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTimeTriggerScalingRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *DescribeTimeTriggerScalingRulesResponseBody
	GetAccessDeniedDetail() *string
	SetData(v []*DescribeTimeTriggerScalingRulesResponseBodyData) *DescribeTimeTriggerScalingRulesResponseBody
	GetData() []*DescribeTimeTriggerScalingRulesResponseBodyData
	SetErrCode(v string) *DescribeTimeTriggerScalingRulesResponseBody
	GetErrCode() *string
	SetErrMessage(v string) *DescribeTimeTriggerScalingRulesResponseBody
	GetErrMessage() *string
	SetHttpStatusCode(v int32) *DescribeTimeTriggerScalingRulesResponseBody
	GetHttpStatusCode() *int32
	SetRequestId(v string) *DescribeTimeTriggerScalingRulesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeTimeTriggerScalingRulesResponseBody
	GetSuccess() *bool
	SetPreviewWindows(v []*DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) *DescribeTimeTriggerScalingRulesResponseBody
	GetPreviewWindows() []*DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows
}

type DescribeTimeTriggerScalingRulesResponseBody struct {
	// The details of the permission check failure.
	//
	// example:
	//
	// {     "PolicyType": "AccountLevelIdentityBasedPolicy",     "AuthPrincipalOwnerId": "xxx",     "EncodedDiagnosticMessage": "xxx",     "AuthPrincipalType": "xxx",     "AuthPrincipalDisplayName": "xxx",     "NoPermissionType": "ImplicitDeny",     "AuthAction": "sr:xxx"   }
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The returned data.
	Data []*DescribeTimeTriggerScalingRulesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The error code.
	//
	// example:
	//
	// InvalidParams
	ErrCode *string `json:"ErrCode,omitempty" xml:"ErrCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// Invalid params: [instance not exists].
	ErrMessage *string `json:"ErrMessage,omitempty" xml:"ErrMessage,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 32A44F0D-BFF6-5664-999A-218BBDE7****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// false
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The list of preview windows returned in chronological order.
	PreviewWindows []*DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows `json:"previewWindows,omitempty" xml:"previewWindows,omitempty" type:"Repeated"`
}

func (s DescribeTimeTriggerScalingRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) GetData() []*DescribeTimeTriggerScalingRulesResponseBodyData {
	return s.Data
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) GetErrCode() *string {
	return s.ErrCode
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) GetErrMessage() *string {
	return s.ErrMessage
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) GetPreviewWindows() []*DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows {
	return s.PreviewWindows
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) SetAccessDeniedDetail(v string) *DescribeTimeTriggerScalingRulesResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) SetData(v []*DescribeTimeTriggerScalingRulesResponseBodyData) *DescribeTimeTriggerScalingRulesResponseBody {
	s.Data = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) SetErrCode(v string) *DescribeTimeTriggerScalingRulesResponseBody {
	s.ErrCode = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) SetErrMessage(v string) *DescribeTimeTriggerScalingRulesResponseBody {
	s.ErrMessage = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) SetHttpStatusCode(v int32) *DescribeTimeTriggerScalingRulesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) SetRequestId(v string) *DescribeTimeTriggerScalingRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) SetSuccess(v bool) *DescribeTimeTriggerScalingRulesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) SetPreviewWindows(v []*DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) *DescribeTimeTriggerScalingRulesResponseBody {
	s.PreviewWindows = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PreviewWindows != nil {
		for _, item := range s.PreviewWindows {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeTimeTriggerScalingRulesResponseBodyData struct {
	// The number of elastic nodes.
	//
	// example:
	//
	// 3
	NodeNumber *string `json:"NodeNumber,omitempty" xml:"NodeNumber,omitempty"`
	// The scale-in rule.
	ScalingInRule *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule `json:"ScalingInRule,omitempty" xml:"ScalingInRule,omitempty" type:"Struct"`
	// The scale-out rule.
	ScalingOutRule *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule `json:"ScalingOutRule,omitempty" xml:"ScalingOutRule,omitempty" type:"Struct"`
	// The ID of the scaling rule.
	//
	// example:
	//
	// r-d1775b776110****
	ScalingRuleId *string `json:"ScalingRuleId,omitempty" xml:"ScalingRuleId,omitempty"`
	// The elastic scaling policy name.
	//
	// example:
	//
	// scale-test1
	ScalingRuleName *string `json:"ScalingRuleName,omitempty" xml:"ScalingRuleName,omitempty"`
	// The current status of the rule. Valid values:
	//
	// - INACTIVE: The rule is not triggered.
	//
	// - ACTIVE: The rule is triggered.
	//
	// - DISABLED: The rule is disabled due to an overdue payment.
	//
	// example:
	//
	// INACTIVE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The end time of the current scale-out window in UTC.
	//
	// example:
	//
	// 2026-12-03T09:10:00Z
	CurrentWindowEnd *string `json:"currentWindowEnd,omitempty" xml:"currentWindowEnd,omitempty"`
	// The start time of the current scale-out window in UTC.
	//
	// example:
	//
	// 2026-12-03T09:00:00Z
	CurrentWindowStart *string `json:"currentWindowStart,omitempty" xml:"currentWindowStart,omitempty"`
	// The end time of the next scale-out window in UTC.
	//
	// example:
	//
	// 2026-12-03T10:10:00Z
	NextWindowEnd *string `json:"nextWindowEnd,omitempty" xml:"nextWindowEnd,omitempty"`
	// The start time of the next scale-out window in UTC.
	//
	// example:
	//
	// 2026-12-03T10:00:00Z
	NextWindowStart *string `json:"nextWindowStart,omitempty" xml:"nextWindowStart,omitempty"`
	// The scheduling configuration of the scheduled rule.
	Schedule *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule `json:"schedule,omitempty" xml:"schedule,omitempty" type:"Struct"`
	// The protocol version of the scheduled scaling rule.
	//
	// example:
	//
	// 4
	SchemaVersion *int32 `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
}

func (s DescribeTimeTriggerScalingRulesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetNodeNumber() *string {
	return s.NodeNumber
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetScalingInRule() *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	return s.ScalingInRule
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetScalingOutRule() *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	return s.ScalingOutRule
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetScalingRuleId() *string {
	return s.ScalingRuleId
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetScalingRuleName() *string {
	return s.ScalingRuleName
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetCurrentWindowEnd() *string {
	return s.CurrentWindowEnd
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetCurrentWindowStart() *string {
	return s.CurrentWindowStart
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetNextWindowEnd() *string {
	return s.NextWindowEnd
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetNextWindowStart() *string {
	return s.NextWindowStart
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetSchedule() *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule {
	return s.Schedule
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) GetSchemaVersion() *int32 {
	return s.SchemaVersion
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetNodeNumber(v string) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.NodeNumber = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetScalingInRule(v *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.ScalingInRule = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetScalingOutRule(v *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.ScalingOutRule = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetScalingRuleId(v string) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.ScalingRuleId = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetScalingRuleName(v string) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.ScalingRuleName = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetStatus(v string) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.Status = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetCurrentWindowEnd(v string) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.CurrentWindowEnd = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetCurrentWindowStart(v string) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.CurrentWindowStart = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetNextWindowEnd(v string) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.NextWindowEnd = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetNextWindowStart(v string) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.NextWindowStart = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetSchedule(v *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.Schedule = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) SetSchemaVersion(v int32) *DescribeTimeTriggerScalingRulesResponseBodyData {
	s.SchemaVersion = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyData) Validate() error {
	if s.ScalingInRule != nil {
		if err := s.ScalingInRule.Validate(); err != nil {
			return err
		}
	}
	if s.ScalingOutRule != nil {
		if err := s.ScalingOutRule.Validate(); err != nil {
			return err
		}
	}
	if s.Schedule != nil {
		if err := s.Schedule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule struct {
	// The day of the execution time.
	//
	// example:
	//
	// 1
	Day *int32 `json:"Day,omitempty" xml:"Day,omitempty"`
	// The hour of the execution time.
	//
	// example:
	//
	// 12
	Hour *int32 `json:"Hour,omitempty" xml:"Hour,omitempty"`
	// The minute of the execution time.
	//
	// example:
	//
	// 24
	Minute *int32 `json:"Minute,omitempty" xml:"Minute,omitempty"`
	// The month of the execution time.
	//
	// example:
	//
	// 3
	Month *int32 `json:"Month,omitempty" xml:"Month,omitempty"`
	// The trigger interval. The semantics vary based on the RecurrenceType:
	//
	// - DAILY: the execution interval in days
	//
	// - WEEKLY: the execution interval in weeks
	//
	// - MONTHLY: the execution interval in months
	//
	// example:
	//
	// 1
	RecurrenceInterval *int32 `json:"RecurrenceInterval,omitempty" xml:"RecurrenceInterval,omitempty"`
	// The trigger method. Valid values:
	//
	// - ONCE: one-time
	//
	// - DAILY: daily
	//
	// - WEEKLY: weekly
	//
	// - MONTHLY: monthly
	//
	// example:
	//
	// ONCE
	RecurrenceType *string `json:"RecurrenceType,omitempty" xml:"RecurrenceType,omitempty"`
	// The trigger values. The semantics vary based on the RecurrenceType:
	//
	// - WEEKLY: the days of the week on which the rule is executed
	//
	// - MONTHLY: the days of the month on which the rule is executed
	RecurrenceValues []*string `json:"RecurrenceValues,omitempty" xml:"RecurrenceValues,omitempty" type:"Repeated"`
	// The second of the execution time.
	//
	// example:
	//
	// 30
	Second *int32 `json:"Second,omitempty" xml:"Second,omitempty"`
	// The year of the execution time.
	//
	// example:
	//
	// 2025
	Year *int32 `json:"Year,omitempty" xml:"Year,omitempty"`
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetDay() *int32 {
	return s.Day
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetHour() *int32 {
	return s.Hour
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetMinute() *int32 {
	return s.Minute
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetMonth() *int32 {
	return s.Month
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetRecurrenceInterval() *int32 {
	return s.RecurrenceInterval
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetRecurrenceType() *string {
	return s.RecurrenceType
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetRecurrenceValues() []*string {
	return s.RecurrenceValues
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetSecond() *int32 {
	return s.Second
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) GetYear() *int32 {
	return s.Year
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetDay(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.Day = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetHour(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.Hour = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetMinute(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.Minute = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetMonth(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.Month = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetRecurrenceInterval(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.RecurrenceInterval = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetRecurrenceType(v string) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.RecurrenceType = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetRecurrenceValues(v []*string) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.RecurrenceValues = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetSecond(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.Second = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) SetYear(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule {
	s.Year = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingInRule) Validate() error {
	return dara.Validate(s)
}

type DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule struct {
	// The day of the execution time.
	//
	// example:
	//
	// 10
	Day *int32 `json:"Day,omitempty" xml:"Day,omitempty"`
	// The hour of the execution time.
	//
	// example:
	//
	// 3
	Hour *int32 `json:"Hour,omitempty" xml:"Hour,omitempty"`
	// The minute of the execution time.
	//
	// example:
	//
	// 30
	Minute *int32 `json:"Minute,omitempty" xml:"Minute,omitempty"`
	// The month of the execution time.
	//
	// example:
	//
	// 12
	Month *int32 `json:"Month,omitempty" xml:"Month,omitempty"`
	// The trigger interval. The semantics vary based on the RecurrenceType:
	//
	// - DAILY: the execution interval in days
	//
	// - WEEKLY: the execution interval in weeks
	//
	// - MONTHLY: the execution interval in months
	//
	// example:
	//
	// 1
	RecurrenceInterval *int32 `json:"RecurrenceInterval,omitempty" xml:"RecurrenceInterval,omitempty"`
	// The trigger method. Valid values:
	//
	// - ONCE: one-time
	//
	// - DAILY: daily
	//
	// - WEEKLY: weekly
	//
	// - MONTHLY: monthly
	//
	// example:
	//
	// ONCE
	RecurrenceType *string `json:"RecurrenceType,omitempty" xml:"RecurrenceType,omitempty"`
	// The trigger values. The semantics vary based on the RecurrenceType:
	//
	// - WEEKLY: the days of the week on which the rule is executed
	//
	// - MONTHLY: the days of the month on which the rule is executed
	RecurrenceValues []*string `json:"RecurrenceValues,omitempty" xml:"RecurrenceValues,omitempty" type:"Repeated"`
	// The second of the execution time.
	//
	// example:
	//
	// 20
	Second *int32 `json:"Second,omitempty" xml:"Second,omitempty"`
	// The year of the execution time.
	//
	// example:
	//
	// 2024
	Year *int32 `json:"Year,omitempty" xml:"Year,omitempty"`
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetDay() *int32 {
	return s.Day
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetHour() *int32 {
	return s.Hour
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetMinute() *int32 {
	return s.Minute
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetMonth() *int32 {
	return s.Month
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetRecurrenceInterval() *int32 {
	return s.RecurrenceInterval
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetRecurrenceType() *string {
	return s.RecurrenceType
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetRecurrenceValues() []*string {
	return s.RecurrenceValues
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetSecond() *int32 {
	return s.Second
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) GetYear() *int32 {
	return s.Year
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetDay(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.Day = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetHour(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.Hour = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetMinute(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.Minute = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetMonth(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.Month = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetRecurrenceInterval(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.RecurrenceInterval = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetRecurrenceType(v string) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.RecurrenceType = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetRecurrenceValues(v []*string) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.RecurrenceValues = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetSecond(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.Second = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) SetYear(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule {
	s.Year = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScalingOutRule) Validate() error {
	return dara.Validate(s)
}

type DescribeTimeTriggerScalingRulesResponseBodyDataSchedule struct {
	// The duration of the scale-out window.
	Duration *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration `json:"duration,omitempty" xml:"duration,omitempty" type:"Struct"`
	// The execution frequency of the scheduled rule.
	//
	// example:
	//
	// ONCE
	Frequency *string `json:"frequency,omitempty" xml:"frequency,omitempty"`
	// The start condition of the schedule.
	Start *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart `json:"start,omitempty" xml:"start,omitempty" type:"Struct"`
	// The IANA time zone used for scheduling.
	//
	// example:
	//
	// Asia/Shanghai
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) GetDuration() *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration {
	return s.Duration
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) GetFrequency() *string {
	return s.Frequency
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) GetStart() *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	return s.Start
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) GetTimeZone() *string {
	return s.TimeZone
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) SetDuration(v *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration) *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule {
	s.Duration = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) SetFrequency(v string) *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule {
	s.Frequency = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) SetStart(v *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule {
	s.Start = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) SetTimeZone(v string) *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule {
	s.TimeZone = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataSchedule) Validate() error {
	if s.Duration != nil {
		if err := s.Duration.Validate(); err != nil {
			return err
		}
	}
	if s.Start != nil {
		if err := s.Start.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration struct {
	// The unit of the duration.
	//
	// example:
	//
	// MINUTE
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
	// The value of the duration.
	//
	// example:
	//
	// 10
	Value *int64 `json:"value,omitempty" xml:"value,omitempty"`
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration) GetUnit() *string {
	return s.Unit
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration) GetValue() *int64 {
	return s.Value
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration) SetUnit(v string) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration {
	s.Unit = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration) SetValue(v int64) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration {
	s.Value = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleDuration) Validate() error {
	return dara.Validate(s)
}

type DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart struct {
	// The local date for one-time execution.
	//
	// example:
	//
	// 2026-12-03
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The day of the month for monthly execution.
	//
	// example:
	//
	// 15
	DayOfMonth *int32 `json:"dayOfMonth,omitempty" xml:"dayOfMonth,omitempty"`
	// The list of days of the month for monthly execution.
	DaysOfMonth []*int32 `json:"daysOfMonth,omitempty" xml:"daysOfMonth,omitempty" type:"Repeated"`
	// The day counted backwards from the end of the month, where 1 indicates the last day.
	//
	// example:
	//
	// 1
	FromMonthEnd *int32 `json:"fromMonthEnd,omitempty" xml:"fromMonthEnd,omitempty"`
	// The list of days counted backwards from the end of the month.
	FromMonthEnds []*int32 `json:"fromMonthEnds,omitempty" xml:"fromMonthEnds,omitempty" type:"Repeated"`
	// The UTC offset corresponding to the local time.
	//
	// example:
	//
	// +08:00
	Offset *string `json:"offset,omitempty" xml:"offset,omitempty"`
	// The local start time in the HH:mm format.
	//
	// example:
	//
	// 17:00
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
	// The day of the week for weekly execution, where 1 indicates Monday.
	//
	// example:
	//
	// 1
	Weekday *int32 `json:"weekday,omitempty" xml:"weekday,omitempty"`
	// The list of days of the week for weekly execution.
	Weekdays []*int32 `json:"weekdays,omitempty" xml:"weekdays,omitempty" type:"Repeated"`
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetDate() *string {
	return s.Date
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetDayOfMonth() *int32 {
	return s.DayOfMonth
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetDaysOfMonth() []*int32 {
	return s.DaysOfMonth
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetFromMonthEnd() *int32 {
	return s.FromMonthEnd
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetFromMonthEnds() []*int32 {
	return s.FromMonthEnds
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetOffset() *string {
	return s.Offset
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetTime() *string {
	return s.Time
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetWeekday() *int32 {
	return s.Weekday
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) GetWeekdays() []*int32 {
	return s.Weekdays
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetDate(v string) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.Date = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetDayOfMonth(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.DayOfMonth = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetDaysOfMonth(v []*int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.DaysOfMonth = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetFromMonthEnd(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.FromMonthEnd = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetFromMonthEnds(v []*int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.FromMonthEnds = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetOffset(v string) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.Offset = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetTime(v string) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.Time = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetWeekday(v int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.Weekday = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) SetWeekdays(v []*int32) *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart {
	s.Weekdays = v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyDataScheduleStart) Validate() error {
	return dara.Validate(s)
}

type DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows struct {
	// The end time of the preview window in UTC.
	//
	// example:
	//
	// 2026-12-03T09:10:00Z
	End *string `json:"end,omitempty" xml:"end,omitempty"`
	// The start time of the preview window in UTC.
	//
	// example:
	//
	// 2026-12-03T09:00:00Z
	Start *string `json:"start,omitempty" xml:"start,omitempty"`
}

func (s DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) GetEnd() *string {
	return s.End
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) GetStart() *string {
	return s.Start
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) SetEnd(v string) *DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows {
	s.End = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) SetStart(v string) *DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows {
	s.Start = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesResponseBodyPreviewWindows) Validate() error {
	return dara.Validate(s)
}
