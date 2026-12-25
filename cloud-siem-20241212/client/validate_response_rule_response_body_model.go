// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidateResponseRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ValidateResponseRuleResponseBodyData) *ValidateResponseRuleResponseBody
	GetData() *ValidateResponseRuleResponseBodyData
	SetRequestId(v string) *ValidateResponseRuleResponseBody
	GetRequestId() *string
}

type ValidateResponseRuleResponseBody struct {
	// The simulation statistics and individual results.
	Data *ValidateResponseRuleResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ValidateResponseRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ValidateResponseRuleResponseBody) GoString() string {
	return s.String()
}

func (s *ValidateResponseRuleResponseBody) GetData() *ValidateResponseRuleResponseBodyData {
	return s.Data
}

func (s *ValidateResponseRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ValidateResponseRuleResponseBody) SetData(v *ValidateResponseRuleResponseBodyData) *ValidateResponseRuleResponseBody {
	s.Data = v
	return s
}

func (s *ValidateResponseRuleResponseBody) SetRequestId(v string) *ValidateResponseRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *ValidateResponseRuleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ValidateResponseRuleResponseBodyData struct {
	// The hash of the rule configuration before temporary adjustments. This parameter can be empty when you simulate a new rule.
	//
	// example:
	//
	// 67cccd8f5393d70e534061284e053768da9fd87b8d4cd8797a518695e449096f
	BaseContentHash *string `json:"BaseContentHash,omitempty" xml:"BaseContentHash,omitempty"`
	// The time when the source snapshot is read. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1767225600000
	CapturedAt *int64 `json:"CapturedAt,omitempty" xml:"CapturedAt,omitempty"`
	// The hash of the rule configuration used in this simulation.
	//
	// example:
	//
	// 79d1105872aee994c65b5a14498ce0d3888f8d5bd038ceac253788aa7413ec65
	ContentHash *string `json:"ContentHash,omitempty" xml:"ContentHash,omitempty"`
	// The simulation coverage.
	//
	// - **COMPLETE_SELECTED_INPUT**: All selected inputs are covered.
	//
	// - **PARTIAL**: Only some inputs are covered.
	//
	// example:
	//
	// COMPLETE_SELECTED_INPUT
	Coverage *string `json:"Coverage,omitempty" xml:"Coverage,omitempty"`
	// The simulation engine. backend indicates the server-side rule engine.
	//
	// example:
	//
	// backend
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// Specifies whether any samples are excluded from the simulation due to quantity limits.
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// false
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// The sample field parsing mode.
	//
	// - **PRESERVE_EXPLICIT_KEYS**: Retains the original field names.
	//
	// - **LEGACY_JSONPATH**: Parses fields by using JSONPath.
	//
	// example:
	//
	// PRESERVE_EXPLICIT_KEYS
	InputNormalizationMode *string `json:"InputNormalizationMode,omitempty" xml:"InputNormalizationMode,omitempty"`
	// The result type. The value is fixed as SIMULATION, which indicates simulation.
	//
	// example:
	//
	// SIMULATION
	Kind *string `json:"Kind,omitempty" xml:"Kind,omitempty"`
	// The number of matched samples.
	//
	// example:
	//
	// 1
	MatchedCount *int64 `json:"MatchedCount,omitempty" xml:"MatchedCount,omitempty"`
	// The number of unmatched samples.
	//
	// example:
	//
	// 1
	NotMatchedCount *int64 `json:"NotMatchedCount,omitempty" xml:"NotMatchedCount,omitempty"`
	// The individual simulation results. An UNKNOWN record is also returned for sources without available samples.
	Results []*ValidateResponseRuleResponseBodyDataResults `json:"Results,omitempty" xml:"Results,omitempty" type:"Repeated"`
	// The ID of the saved rule. This parameter can be empty when you simulate a new rule.
	//
	// example:
	//
	// 100001
	RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The number of samples involved in the simulation.
	//
	// example:
	//
	// 2
	SampleCount *int64 `json:"SampleCount,omitempty" xml:"SampleCount,omitempty"`
	// The list of normalized samples. This parameter is returned only when ReturnSamples is set to true.
	Samples []interface{} `json:"Samples,omitempty" xml:"Samples,omitempty" type:"Repeated"`
	// The sample source.
	//
	// - **CALLER_NORMALIZED_INPUT**: Normalized samples passed by the caller.
	//
	// - **CURRENT_STORED_SNAPSHOT**: Current snapshot read by source ID.
	//
	// example:
	//
	// CALLER_NORMALIZED_INPUT
	SourceState *string `json:"SourceState,omitempty" xml:"SourceState,omitempty"`
	// The list of results for retrieving samples by source ID.
	Sources []*ValidateResponseRuleResponseBodyDataSources `json:"Sources,omitempty" xml:"Sources,omitempty" type:"Repeated"`
	// The number of results that cannot be determined, including sources that failed to provide samples.
	//
	// example:
	//
	// 0
	UnknownCount *int64 `json:"UnknownCount,omitempty" xml:"UnknownCount,omitempty"`
}

func (s ValidateResponseRuleResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ValidateResponseRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *ValidateResponseRuleResponseBodyData) GetBaseContentHash() *string {
	return s.BaseContentHash
}

func (s *ValidateResponseRuleResponseBodyData) GetCapturedAt() *int64 {
	return s.CapturedAt
}

func (s *ValidateResponseRuleResponseBodyData) GetContentHash() *string {
	return s.ContentHash
}

func (s *ValidateResponseRuleResponseBodyData) GetCoverage() *string {
	return s.Coverage
}

func (s *ValidateResponseRuleResponseBodyData) GetEngine() *string {
	return s.Engine
}

func (s *ValidateResponseRuleResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ValidateResponseRuleResponseBodyData) GetInputNormalizationMode() *string {
	return s.InputNormalizationMode
}

func (s *ValidateResponseRuleResponseBodyData) GetKind() *string {
	return s.Kind
}

func (s *ValidateResponseRuleResponseBodyData) GetMatchedCount() *int64 {
	return s.MatchedCount
}

func (s *ValidateResponseRuleResponseBodyData) GetNotMatchedCount() *int64 {
	return s.NotMatchedCount
}

func (s *ValidateResponseRuleResponseBodyData) GetResults() []*ValidateResponseRuleResponseBodyDataResults {
	return s.Results
}

func (s *ValidateResponseRuleResponseBodyData) GetRuleId() *string {
	return s.RuleId
}

func (s *ValidateResponseRuleResponseBodyData) GetSampleCount() *int64 {
	return s.SampleCount
}

func (s *ValidateResponseRuleResponseBodyData) GetSamples() []interface{} {
	return s.Samples
}

func (s *ValidateResponseRuleResponseBodyData) GetSourceState() *string {
	return s.SourceState
}

func (s *ValidateResponseRuleResponseBodyData) GetSources() []*ValidateResponseRuleResponseBodyDataSources {
	return s.Sources
}

func (s *ValidateResponseRuleResponseBodyData) GetUnknownCount() *int64 {
	return s.UnknownCount
}

func (s *ValidateResponseRuleResponseBodyData) SetBaseContentHash(v string) *ValidateResponseRuleResponseBodyData {
	s.BaseContentHash = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetCapturedAt(v int64) *ValidateResponseRuleResponseBodyData {
	s.CapturedAt = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetContentHash(v string) *ValidateResponseRuleResponseBodyData {
	s.ContentHash = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetCoverage(v string) *ValidateResponseRuleResponseBodyData {
	s.Coverage = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetEngine(v string) *ValidateResponseRuleResponseBodyData {
	s.Engine = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetHasMore(v bool) *ValidateResponseRuleResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetInputNormalizationMode(v string) *ValidateResponseRuleResponseBodyData {
	s.InputNormalizationMode = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetKind(v string) *ValidateResponseRuleResponseBodyData {
	s.Kind = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetMatchedCount(v int64) *ValidateResponseRuleResponseBodyData {
	s.MatchedCount = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetNotMatchedCount(v int64) *ValidateResponseRuleResponseBodyData {
	s.NotMatchedCount = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetResults(v []*ValidateResponseRuleResponseBodyDataResults) *ValidateResponseRuleResponseBodyData {
	s.Results = v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetRuleId(v string) *ValidateResponseRuleResponseBodyData {
	s.RuleId = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetSampleCount(v int64) *ValidateResponseRuleResponseBodyData {
	s.SampleCount = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetSamples(v []interface{}) *ValidateResponseRuleResponseBodyData {
	s.Samples = v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetSourceState(v string) *ValidateResponseRuleResponseBodyData {
	s.SourceState = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetSources(v []*ValidateResponseRuleResponseBodyDataSources) *ValidateResponseRuleResponseBodyData {
	s.Sources = v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) SetUnknownCount(v int64) *ValidateResponseRuleResponseBodyData {
	s.UnknownCount = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyData) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Sources != nil {
		for _, item := range s.Sources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ValidateResponseRuleResponseBodyDataResults struct {
	// The evaluation results of each condition.
	ConditionResults []*ValidateResponseRuleResponseBodyDataResultsConditionResults `json:"ConditionResults,omitempty" xml:"ConditionResults,omitempty" type:"Repeated"`
	// The evaluation result of the action execution condition.
	//
	// - **DRAFT_NOT_SAVED**: The rule is not saved.
	//
	// - **RULE_DISABLED**: The rule is disabled.
	//
	// - **WATCH_ONLY**: The rule is in the monitor pattern.
	//
	// - **EXECUTION_NOT_VERIFIED**: Matched, but the action execution is not authenticated.
	//
	// - **CONDITION_NOT_MATCHED**: The condition is not matched.
	//
	// - **CONDITION_UNKNOWN**: It cannot be determined whether the condition is met.
	//
	// example:
	//
	// DRAFT_NOT_SAVED
	Eligibility *string `json:"Eligibility,omitempty" xml:"Eligibility,omitempty"`
	// The list of action types configured in the rule. This parameter may also be returned when the rule is not matched.
	IntendedActions []*string `json:"IntendedActions,omitempty" xml:"IntendedActions,omitempty" type:"Repeated"`
	// The reason code for the simulation.
	//
	// - **BACKEND_CONDITION_EVALUATED**: The condition evaluation is completed.
	//
	// - **ACTION_COMPATIBILITY_NOT_EVALUATED**: The action type is missing.
	//
	// - **REGEXP_RUNTIME_NOT_BOUNDED**: The regular expression is not executed during simulation.
	//
	// - **UPDATE_TRIGGER_CONTEXT_UNAVAILABLE**: The event update context is missing.
	//
	// - **MISSING_NORMALIZED_INPUT**: The sample is missing required fields.
	//
	// - **ENGINE_RESULT_UNKNOWN**: The engine cannot determine the result.
	//
	// - **EVALUATION_FAILED**: The evaluation failed.
	//
	// - **SOURCE_UNAVAILABLE**: The source is unavailable.
	//
	// example:
	//
	// BACKEND_CONDITION_EVALUATED
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// The simulation result.
	//
	// - **MATCHED**: Matched.
	//
	// - **NOT_MATCHED**: Not matched.
	//
	// - **UNKNOWN**: Unknown.
	//
	// example:
	//
	// MATCHED
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// The sample index, starting from 0. The value is -1 when the source has no available samples.
	//
	// example:
	//
	// 0
	SampleIndex *int64 `json:"SampleIndex,omitempty" xml:"SampleIndex,omitempty"`
	// The source index in Sources, starting from 0. This parameter is returned only when you simulate by source ID.
	//
	// example:
	//
	// 0
	SourceIndex *int64 `json:"SourceIndex,omitempty" xml:"SourceIndex,omitempty"`
}

func (s ValidateResponseRuleResponseBodyDataResults) String() string {
	return dara.Prettify(s)
}

func (s ValidateResponseRuleResponseBodyDataResults) GoString() string {
	return s.String()
}

func (s *ValidateResponseRuleResponseBodyDataResults) GetConditionResults() []*ValidateResponseRuleResponseBodyDataResultsConditionResults {
	return s.ConditionResults
}

func (s *ValidateResponseRuleResponseBodyDataResults) GetEligibility() *string {
	return s.Eligibility
}

func (s *ValidateResponseRuleResponseBodyDataResults) GetIntendedActions() []*string {
	return s.IntendedActions
}

func (s *ValidateResponseRuleResponseBodyDataResults) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *ValidateResponseRuleResponseBodyDataResults) GetResult() *string {
	return s.Result
}

func (s *ValidateResponseRuleResponseBodyDataResults) GetSampleIndex() *int64 {
	return s.SampleIndex
}

func (s *ValidateResponseRuleResponseBodyDataResults) GetSourceIndex() *int64 {
	return s.SourceIndex
}

func (s *ValidateResponseRuleResponseBodyDataResults) SetConditionResults(v []*ValidateResponseRuleResponseBodyDataResultsConditionResults) *ValidateResponseRuleResponseBodyDataResults {
	s.ConditionResults = v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResults) SetEligibility(v string) *ValidateResponseRuleResponseBodyDataResults {
	s.Eligibility = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResults) SetIntendedActions(v []*string) *ValidateResponseRuleResponseBodyDataResults {
	s.IntendedActions = v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResults) SetReasonCode(v string) *ValidateResponseRuleResponseBodyDataResults {
	s.ReasonCode = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResults) SetResult(v string) *ValidateResponseRuleResponseBodyDataResults {
	s.Result = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResults) SetSampleIndex(v int64) *ValidateResponseRuleResponseBodyDataResults {
	s.SampleIndex = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResults) SetSourceIndex(v int64) *ValidateResponseRuleResponseBodyDataResults {
	s.SourceIndex = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResults) Validate() error {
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

type ValidateResponseRuleResponseBodyDataResultsConditionResults struct {
	// The path of the condition in the expression. The array index starts from 0.
	//
	// example:
	//
	// $.conditions[0]
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The reason code for the condition evaluation.
	//
	// - **BACKEND_CONDITION_EVALUATED**: The evaluation is completed.
	//
	// - **ENGINE_SHORT_CIRCUIT_OR_INPUT_UNAVAILABLE**: Logic short-circuit or input unavailable.
	//
	// - **CONDITION_EVALUATION_UNAVAILABLE**: The condition cannot be evaluated.
	//
	// example:
	//
	// BACKEND_CONDITION_EVALUATED
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// The condition evaluation result.
	//
	// - **TRUE**: The condition is met.
	//
	// - **FALSE**: The condition is not met.
	//
	// - **NOT_EVALUATED**: Not evaluated.
	//
	// - **UNKNOWN**: Unknown.
	//
	// example:
	//
	// TRUE
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
}

func (s ValidateResponseRuleResponseBodyDataResultsConditionResults) String() string {
	return dara.Prettify(s)
}

func (s ValidateResponseRuleResponseBodyDataResultsConditionResults) GoString() string {
	return s.String()
}

func (s *ValidateResponseRuleResponseBodyDataResultsConditionResults) GetPath() *string {
	return s.Path
}

func (s *ValidateResponseRuleResponseBodyDataResultsConditionResults) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *ValidateResponseRuleResponseBodyDataResultsConditionResults) GetResult() *string {
	return s.Result
}

func (s *ValidateResponseRuleResponseBodyDataResultsConditionResults) SetPath(v string) *ValidateResponseRuleResponseBodyDataResultsConditionResults {
	s.Path = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResultsConditionResults) SetReasonCode(v string) *ValidateResponseRuleResponseBodyDataResultsConditionResults {
	s.ReasonCode = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResultsConditionResults) SetResult(v string) *ValidateResponseRuleResponseBodyDataResultsConditionResults {
	s.Result = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataResultsConditionResults) Validate() error {
	return dara.Validate(s)
}

type ValidateResponseRuleResponseBodyDataSources struct {
	// The reason code for sample retrieval.
	//
	// - **PRODUCTION_INPUT_PREPARATION**: Prepares samples in the same way as during rule execution.
	//
	// - **BOUNDED_SAMPLE_LIMIT**: The maximum number of samples is reached.
	//
	// - **SOURCE_UNAVAILABLE**: The source is unavailable.
	//
	// example:
	//
	// PRODUCTION_INPUT_PREPARATION
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// The number of samples provided by the source.
	//
	// example:
	//
	// 1
	RecordCount *int64 `json:"RecordCount,omitempty" xml:"RecordCount,omitempty"`
	// The alert ID or event ID.
	//
	// example:
	//
	// siem_0123456789abcdef0123456789abcdef
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The availability status of the sample.
	//
	// - **AVAILABLE**: Available.
	//
	// - **PARTIAL**: Partially available.
	//
	// - **UNAVAILABLE**: Unavailable.
	//
	// example:
	//
	// AVAILABLE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ValidateResponseRuleResponseBodyDataSources) String() string {
	return dara.Prettify(s)
}

func (s ValidateResponseRuleResponseBodyDataSources) GoString() string {
	return s.String()
}

func (s *ValidateResponseRuleResponseBodyDataSources) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *ValidateResponseRuleResponseBodyDataSources) GetRecordCount() *int64 {
	return s.RecordCount
}

func (s *ValidateResponseRuleResponseBodyDataSources) GetSourceId() *string {
	return s.SourceId
}

func (s *ValidateResponseRuleResponseBodyDataSources) GetStatus() *string {
	return s.Status
}

func (s *ValidateResponseRuleResponseBodyDataSources) SetReasonCode(v string) *ValidateResponseRuleResponseBodyDataSources {
	s.ReasonCode = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataSources) SetRecordCount(v int64) *ValidateResponseRuleResponseBodyDataSources {
	s.RecordCount = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataSources) SetSourceId(v string) *ValidateResponseRuleResponseBodyDataSources {
	s.SourceId = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataSources) SetStatus(v string) *ValidateResponseRuleResponseBodyDataSources {
	s.Status = &v
	return s
}

func (s *ValidateResponseRuleResponseBodyDataSources) Validate() error {
	return dara.Validate(s)
}
