// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListResponseRuleExecutionLogsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListResponseRuleExecutionLogsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListResponseRuleExecutionLogsResponseBody
	GetNextToken() *string
	SetPageNumber(v int32) *ListResponseRuleExecutionLogsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListResponseRuleExecutionLogsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListResponseRuleExecutionLogsResponseBody
	GetRequestId() *string
	SetResponseRuleExecutionLogs(v []*ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) *ListResponseRuleExecutionLogsResponseBody
	GetResponseRuleExecutionLogs() []*ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs
	SetSummary(v *ListResponseRuleExecutionLogsResponseBodySummary) *ListResponseRuleExecutionLogsResponseBody
	GetSummary() *ListResponseRuleExecutionLogsResponseBodySummary
	SetTotalCount(v int64) *ListResponseRuleExecutionLogsResponseBody
	GetTotalCount() *int64
}

type ListResponseRuleExecutionLogsResponseBody struct {
	// A compatibility field. The number of entries per page is subject to PageSize.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// A compatibility field. Use PageNumber to turn pages.
	//
	// example:
	//
	// AAAAAUqc****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The current page number, starting from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000002
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The execution logs on the current page.
	ResponseRuleExecutionLogs []*ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs `json:"ResponseRuleExecutionLogs,omitempty" xml:"ResponseRuleExecutionLogs,omitempty" type:"Repeated"`
	// The statistics of all entries that meet the query conditions, including all pages.
	Summary *ListResponseRuleExecutionLogsResponseBodySummary `json:"Summary,omitempty" xml:"Summary,omitempty" type:"Struct"`
	// The total number of entries that meet the query conditions.
	//
	// example:
	//
	// 5
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListResponseRuleExecutionLogsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListResponseRuleExecutionLogsResponseBody) GoString() string {
	return s.String()
}

func (s *ListResponseRuleExecutionLogsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListResponseRuleExecutionLogsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListResponseRuleExecutionLogsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListResponseRuleExecutionLogsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListResponseRuleExecutionLogsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListResponseRuleExecutionLogsResponseBody) GetResponseRuleExecutionLogs() []*ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	return s.ResponseRuleExecutionLogs
}

func (s *ListResponseRuleExecutionLogsResponseBody) GetSummary() *ListResponseRuleExecutionLogsResponseBodySummary {
	return s.Summary
}

func (s *ListResponseRuleExecutionLogsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListResponseRuleExecutionLogsResponseBody) SetMaxResults(v int32) *ListResponseRuleExecutionLogsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBody) SetNextToken(v string) *ListResponseRuleExecutionLogsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBody) SetPageNumber(v int32) *ListResponseRuleExecutionLogsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBody) SetPageSize(v int32) *ListResponseRuleExecutionLogsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBody) SetRequestId(v string) *ListResponseRuleExecutionLogsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBody) SetResponseRuleExecutionLogs(v []*ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) *ListResponseRuleExecutionLogsResponseBody {
	s.ResponseRuleExecutionLogs = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBody) SetSummary(v *ListResponseRuleExecutionLogsResponseBodySummary) *ListResponseRuleExecutionLogsResponseBody {
	s.Summary = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBody) SetTotalCount(v int64) *ListResponseRuleExecutionLogsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBody) Validate() error {
	if s.ResponseRuleExecutionLogs != nil {
		for _, item := range s.ResponseRuleExecutionLogs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Summary != nil {
		if err := s.Summary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs struct {
	// The completeness of condition details. Valid values:
	//
	// - **COMPLETE**: Complete.
	//
	// - **PARTIAL**: Only some conditions are recorded.
	//
	// - **UNAVAILABLE**: No details are available.
	//
	// example:
	//
	// COMPLETE
	ConditionCoverage *string `json:"ConditionCoverage,omitempty" xml:"ConditionCoverage,omitempty"`
	// The evaluation results of each condition.
	ConditionResults []*ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults `json:"ConditionResults,omitempty" xml:"ConditionResults,omitempty" type:"Repeated"`
	// The time when the log was generated. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1767311940000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The unique identifier of a single evaluation.
	//
	// example:
	//
	// 8b706bde-f9fb-4cf0-b4af-a1eb2c980ac7
	EvaluationId *string `json:"EvaluationId,omitempty" xml:"EvaluationId,omitempty"`
	// The execution mode during evaluation. Valid values:
	//
	// - **EXECUTE**: Formal execution.
	//
	// - **WATCH**: Records only the evaluation results without executing actions.
	//
	// example:
	//
	// EXECUTE
	ExecutionMode *string `json:"ExecutionMode,omitempty" xml:"ExecutionMode,omitempty"`
	// The summary of action configurations planned to be executed when matched. A maximum of 10 items are included. This list is empty when not matched.
	IntendedActionDetails []interface{} `json:"IntendedActionDetails,omitempty" xml:"IntendedActionDetails,omitempty" type:"Repeated"`
	// The list of action types planned to be executed when matched. This list is empty when not matched.
	IntendedActions []*string `json:"IntendedActions,omitempty" xml:"IntendedActions,omitempty" type:"Repeated"`
	// The match result. Valid values:
	//
	// - **MATCHED**: Matched.
	//
	// - **NOT_MATCHED**: Not matched.
	//
	// - **UNKNOWN**: Unknown.
	//
	// - **ERROR**: Evaluation error.
	//
	// example:
	//
	// NOT_MATCHED
	MatchResult *string `json:"MatchResult,omitempty" xml:"MatchResult,omitempty"`
	// The evaluation reason code. Valid values:
	//
	// - **CONDITION_TRUE**: The condition is met.
	//
	// - **CONDITION_FALSE**: The condition is not met.
	//
	// - **DEDUP_SUPPRESSED**: Blocked due to deduplication and counted as not matched.
	//
	// - **EVALUATION_FAILED**: The evaluation failed.
	//
	// - **MISSING_TRIGGER_CONTEXT**: The trigger context is missing.
	//
	// - **UNKNOWN**: The reason is unknown.
	//
	// example:
	//
	// CONDITION_FALSE
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// The ID of the automatic response rule.
	//
	// example:
	//
	// 100001
	ResponseRuleId *int64 `json:"ResponseRuleId,omitempty" xml:"ResponseRuleId,omitempty"`
	// The alert ID or event ID.
	//
	// example:
	//
	// siem_0123456789abcdef0123456789abcdef
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The trigger type. Valid values:
	//
	// - **alert**: An alert occurred.
	//
	// - **event**: An event occurred.
	//
	// - **event_update**: An event was updated.
	//
	// example:
	//
	// alert
	TriggerType *string `json:"TriggerType,omitempty" xml:"TriggerType,omitempty"`
}

func (s ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) String() string {
	return dara.Prettify(s)
}

func (s ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GoString() string {
	return s.String()
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetConditionCoverage() *string {
	return s.ConditionCoverage
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetConditionResults() []*ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	return s.ConditionResults
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetEvaluationId() *string {
	return s.EvaluationId
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetIntendedActionDetails() []interface{} {
	return s.IntendedActionDetails
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetIntendedActions() []*string {
	return s.IntendedActions
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetMatchResult() *string {
	return s.MatchResult
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetResponseRuleId() *int64 {
	return s.ResponseRuleId
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetSourceId() *string {
	return s.SourceId
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) GetTriggerType() *string {
	return s.TriggerType
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetConditionCoverage(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.ConditionCoverage = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetConditionResults(v []*ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.ConditionResults = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetCreateTime(v int64) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.CreateTime = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetEvaluationId(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.EvaluationId = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetExecutionMode(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.ExecutionMode = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetIntendedActionDetails(v []interface{}) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.IntendedActionDetails = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetIntendedActions(v []*string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.IntendedActions = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetMatchResult(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.MatchResult = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetReasonCode(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.ReasonCode = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetResponseRuleId(v int64) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.ResponseRuleId = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetSourceId(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.SourceId = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) SetTriggerType(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs {
	s.TriggerType = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogs) Validate() error {
	if s.ConditionResults != nil {
		for _, item := range s.ConditionResults {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults struct {
	// The actual value recorded during evaluation. For the value stage, see ValueStage.
	//
	// example:
	//
	// other
	Actual interface{} `json:"Actual,omitempty" xml:"Actual,omitempty"`
	// The expected value set by the rule.
	//
	// example:
	//
	// malware
	Expected interface{} `json:"Expected,omitempty" xml:"Expected,omitempty"`
	// The index of the input record, starting from 0.
	//
	// example:
	//
	// 0
	InputIndex *int32 `json:"InputIndex,omitempty" xml:"InputIndex,omitempty"`
	// The ID of the condition item.
	//
	// example:
	//
	// 1
	ItemId *int32 `json:"ItemId,omitempty" xml:"ItemId,omitempty"`
	// The name of the field referenced by the condition.
	//
	// example:
	//
	// alert_type
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The comparison operator. "equals" indicates equality.
	//
	// example:
	//
	// equals
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// Specifies whether the condition details are desensitized. Valid values:
	//
	// - **true**: Sensitive content is masked.
	//
	// - **false**: Sensitive content is not masked.
	//
	// example:
	//
	// false
	Redacted *bool `json:"Redacted,omitempty" xml:"Redacted,omitempty"`
	// The condition evaluation result. Valid values:
	//
	// - **TRUE**: The condition is met.
	//
	// - **FALSE**: The condition is not met.
	//
	// - **NOT_EVALUATED**: Not evaluated.
	//
	// - **UNKNOWN**: Unknown.
	//
	// - **ERROR**: Evaluation error.
	//
	// example:
	//
	// FALSE
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// Specifies whether the condition details are truncated. Valid values:
	//
	// - **true**: Truncated.
	//
	// - **false**: Not truncated.
	//
	// example:
	//
	// false
	Truncated *bool `json:"Truncated,omitempty" xml:"Truncated,omitempty"`
	// The value stage. Valid values:
	//
	// - **NORMALIZED_INPUT**: The normalized input value.
	//
	// - **ENGINE_OPERAND**: The actual value compared by the engine.
	//
	// - **NOT_EVALUATED**: The condition was not evaluated.
	//
	// example:
	//
	// ENGINE_OPERAND
	ValueStage *string `json:"ValueStage,omitempty" xml:"ValueStage,omitempty"`
}

func (s ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) String() string {
	return dara.Prettify(s)
}

func (s ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GoString() string {
	return s.String()
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetActual() interface{} {
	return s.Actual
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetExpected() interface{} {
	return s.Expected
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetInputIndex() *int32 {
	return s.InputIndex
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetItemId() *int32 {
	return s.ItemId
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetKey() *string {
	return s.Key
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetOperator() *string {
	return s.Operator
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetRedacted() *bool {
	return s.Redacted
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetResult() *string {
	return s.Result
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetTruncated() *bool {
	return s.Truncated
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) GetValueStage() *string {
	return s.ValueStage
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetActual(v interface{}) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.Actual = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetExpected(v interface{}) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.Expected = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetInputIndex(v int32) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.InputIndex = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetItemId(v int32) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.ItemId = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetKey(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.Key = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetOperator(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.Operator = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetRedacted(v bool) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.Redacted = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetResult(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.Result = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetTruncated(v bool) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.Truncated = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) SetValueStage(v string) *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults {
	s.ValueStage = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodyResponseRuleExecutionLogsConditionResults) Validate() error {
	return dara.Validate(s)
}

type ListResponseRuleExecutionLogsResponseBodySummary struct {
	// The number of evaluations in the formal execution mode, including mismatched records.
	//
	// example:
	//
	// 5
	ExecuteCount *int64 `json:"ExecuteCount,omitempty" xml:"ExecuteCount,omitempty"`
	// The number of matches.
	//
	// example:
	//
	// 0
	Matched *int64 `json:"Matched,omitempty" xml:"Matched,omitempty"`
	// The number of mismatches, excluding records with evaluation errors or unknown results.
	//
	// example:
	//
	// 5
	NotMatched *int64 `json:"NotMatched,omitempty" xml:"NotMatched,omitempty"`
	// The total number of evaluations.
	//
	// example:
	//
	// 5
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
	// The number of evaluations in the monitor pattern.
	//
	// example:
	//
	// 0
	WatchCount *int64 `json:"WatchCount,omitempty" xml:"WatchCount,omitempty"`
}

func (s ListResponseRuleExecutionLogsResponseBodySummary) String() string {
	return dara.Prettify(s)
}

func (s ListResponseRuleExecutionLogsResponseBodySummary) GoString() string {
	return s.String()
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) GetExecuteCount() *int64 {
	return s.ExecuteCount
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) GetMatched() *int64 {
	return s.Matched
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) GetNotMatched() *int64 {
	return s.NotMatched
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) GetTotal() *int64 {
	return s.Total
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) GetWatchCount() *int64 {
	return s.WatchCount
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) SetExecuteCount(v int64) *ListResponseRuleExecutionLogsResponseBodySummary {
	s.ExecuteCount = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) SetMatched(v int64) *ListResponseRuleExecutionLogsResponseBodySummary {
	s.Matched = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) SetNotMatched(v int64) *ListResponseRuleExecutionLogsResponseBodySummary {
	s.NotMatched = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) SetTotal(v int64) *ListResponseRuleExecutionLogsResponseBodySummary {
	s.Total = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) SetWatchCount(v int64) *ListResponseRuleExecutionLogsResponseBodySummary {
	s.WatchCount = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponseBodySummary) Validate() error {
	return dara.Validate(s)
}
