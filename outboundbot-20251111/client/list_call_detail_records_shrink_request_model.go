// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCallDetailRecordsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessChannelId(v string) *ListCallDetailRecordsShrinkRequest
	GetAccessChannelId() *string
	SetAccessChannelType(v string) *ListCallDetailRecordsShrinkRequest
	GetAccessChannelType() *string
	SetCallee(v string) *ListCallDetailRecordsShrinkRequest
	GetCallee() *string
	SetCaller(v string) *ListCallDetailRecordsShrinkRequest
	GetCaller() *string
	SetCaseId(v string) *ListCallDetailRecordsShrinkRequest
	GetCaseId() *string
	SetDispositionCodesShrink(v string) *ListCallDetailRecordsShrinkRequest
	GetDispositionCodesShrink() *string
	SetDispositionReasonsShrink(v string) *ListCallDetailRecordsShrinkRequest
	GetDispositionReasonsShrink() *string
	SetDraftVersion(v bool) *ListCallDetailRecordsShrinkRequest
	GetDraftVersion() *bool
	SetEndTime(v int64) *ListCallDetailRecordsShrinkRequest
	GetEndTime() *int64
	SetIncludeTranscripts(v bool) *ListCallDetailRecordsShrinkRequest
	GetIncludeTranscripts() *bool
	SetInstanceId(v string) *ListCallDetailRecordsShrinkRequest
	GetInstanceId() *string
	SetLabelSearchShrink(v string) *ListCallDetailRecordsShrinkRequest
	GetLabelSearchShrink() *string
	SetMaxTalkTurns(v int64) *ListCallDetailRecordsShrinkRequest
	GetMaxTalkTurns() *int64
	SetMinTalkTurns(v int64) *ListCallDetailRecordsShrinkRequest
	GetMinTalkTurns() *int64
	SetPageNumber(v int32) *ListCallDetailRecordsShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListCallDetailRecordsShrinkRequest
	GetPageSize() *int32
	SetProductCode(v string) *ListCallDetailRecordsShrinkRequest
	GetProductCode() *string
	SetScriptId(v string) *ListCallDetailRecordsShrinkRequest
	GetScriptId() *string
	SetSessionIdsShrink(v string) *ListCallDetailRecordsShrinkRequest
	GetSessionIdsShrink() *string
	SetStartTime(v int64) *ListCallDetailRecordsShrinkRequest
	GetStartTime() *int64
	SetTaskCompleted(v bool) *ListCallDetailRecordsShrinkRequest
	GetTaskCompleted() *bool
}

type ListCallDetailRecordsShrinkRequest struct {
	// The access channel ID. This parameter is used to filter call records of the specified channel.
	//
	// example:
	//
	// channel-example-001
	AccessChannelId *string `json:"AccessChannelId,omitempty" xml:"AccessChannelId,omitempty"`
	// The access channel type. This parameter is used to filter call records. Valid values: PSTN, TEST, and TRIAL.
	//
	// example:
	//
	// TEST
	AccessChannelType *string `json:"AccessChannelType,omitempty" xml:"AccessChannelType,omitempty"`
	// The callee number. This parameter is used to filter call records. The sample number is synthetic data.
	//
	// example:
	//
	// 19900000000
	Callee *string `json:"Callee,omitempty" xml:"Callee,omitempty"`
	// The caller number. This parameter is used to filter call records. The sample number is synthetic data.
	//
	// example:
	//
	// 01000000000
	Caller *string `json:"Caller,omitempty" xml:"Caller,omitempty"`
	// The case ID. This parameter is used to filter call records associated with the case.
	//
	// example:
	//
	// case-example-001
	CaseId *string `json:"CaseId,omitempty" xml:"CaseId,omitempty"`
	// The list of disposition codes for filtering. The value is a JSON string array. Valid values: Answered, Unanswered, and Forbidden.
	//
	// example:
	//
	// ["Answered"]
	DispositionCodesShrink *string `json:"DispositionCodes,omitempty" xml:"DispositionCodes,omitempty"`
	// The list of disposition reasons for filtering. The value is a JSON string array. Valid values for Answered: Normal, SilenceTimeout, TurnsLimitExceeded, Exception, and Transferred. Valid values for Unanswered: Busy, NotExist, PowerOff, OutOfService, NotConnected, NoAnswer, Restricted, and NoRecognized. Valid values for Forbidden: IVR and IVA.
	//
	// example:
	//
	// ["Transferred"]
	DispositionReasonsShrink *string `json:"DispositionReasons,omitempty" xml:"DispositionReasons,omitempty"`
	// Specifies whether to filter call records of the draft version. Valid values:
	//
	// - true: Draft version.
	//
	// - false: Non-draft version.
	//
	// example:
	//
	// false
	DraftVersion *bool `json:"DraftVersion,omitempty" xml:"DraftVersion,omitempty"`
	// The end time of the query. The value is a UNIX timestamp in milliseconds. If this parameter is not specified, the default value is the current time.
	//
	// example:
	//
	// 1794826800000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Specifies whether to include dialogue transcripts in the response. Valid values:
	//
	// - true: Include transcripts.
	//
	// - false: Do not include transcripts.
	//
	// Default value: false.
	//
	// example:
	//
	// true
	IncludeTranscripts *bool `json:"IncludeTranscripts,omitempty" xml:"IncludeTranscripts,omitempty"`
	// The outbound robot instance ID. This parameter is used to specify the instance to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// instance-example-001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The label search conditions. The value is a JSON object where the key is the label query field and the value is a string. The key must be 1 to 64 characters in length and can contain only letters, digits, underscores, and Chinese characters. The value can be up to 64 characters in length and cannot be null.
	//
	// example:
	//
	// {"MatchedValue_Intention":"High"}
	LabelSearchShrink *string `json:"LabelSearch,omitempty" xml:"LabelSearch,omitempty"`
	// The maximum number of dialogue turns for filtering.
	//
	// example:
	//
	// 10
	MaxTalkTurns *int64 `json:"MaxTalkTurns,omitempty" xml:"MaxTalkTurns,omitempty"`
	// The minimum number of dialogue turns for filtering.
	//
	// example:
	//
	// 1
	MinTalkTurns *int64 `json:"MinTalkTurns,omitempty" xml:"MinTalkTurns,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The product code. Default value: OUTBOUND_BOT.
	//
	// example:
	//
	// OUTBOUND_BOT
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The script ID. This parameter is used to filter call records that use the script.
	//
	// example:
	//
	// script-example-001
	ScriptId *string `json:"ScriptId,omitempty" xml:"ScriptId,omitempty"`
	// The list of call session IDs. The value is a JSON string array and can contain up to 100 IDs. If this parameter is not empty, the system queries records by session ID, ignores other call filtering conditions, and does not truncate the results based on PageNumber or PageSize.
	//
	// example:
	//
	// ["session-example-001"]
	SessionIdsShrink *string `json:"SessionIds,omitempty" xml:"SessionIds,omitempty"`
	// The start time of the query. The value is a UNIX timestamp in milliseconds. If this parameter is not specified, the default value is 00:00:00 on the day specified by EndTime.
	//
	// example:
	//
	// 1794823200000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The task completion status for filtering. Valid values:
	//
	// - true: Completed.
	//
	// - false: Not completed.
	//
	// example:
	//
	// true
	TaskCompleted *bool `json:"TaskCompleted,omitempty" xml:"TaskCompleted,omitempty"`
}

func (s ListCallDetailRecordsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCallDetailRecordsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListCallDetailRecordsShrinkRequest) GetAccessChannelId() *string {
	return s.AccessChannelId
}

func (s *ListCallDetailRecordsShrinkRequest) GetAccessChannelType() *string {
	return s.AccessChannelType
}

func (s *ListCallDetailRecordsShrinkRequest) GetCallee() *string {
	return s.Callee
}

func (s *ListCallDetailRecordsShrinkRequest) GetCaller() *string {
	return s.Caller
}

func (s *ListCallDetailRecordsShrinkRequest) GetCaseId() *string {
	return s.CaseId
}

func (s *ListCallDetailRecordsShrinkRequest) GetDispositionCodesShrink() *string {
	return s.DispositionCodesShrink
}

func (s *ListCallDetailRecordsShrinkRequest) GetDispositionReasonsShrink() *string {
	return s.DispositionReasonsShrink
}

func (s *ListCallDetailRecordsShrinkRequest) GetDraftVersion() *bool {
	return s.DraftVersion
}

func (s *ListCallDetailRecordsShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListCallDetailRecordsShrinkRequest) GetIncludeTranscripts() *bool {
	return s.IncludeTranscripts
}

func (s *ListCallDetailRecordsShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListCallDetailRecordsShrinkRequest) GetLabelSearchShrink() *string {
	return s.LabelSearchShrink
}

func (s *ListCallDetailRecordsShrinkRequest) GetMaxTalkTurns() *int64 {
	return s.MaxTalkTurns
}

func (s *ListCallDetailRecordsShrinkRequest) GetMinTalkTurns() *int64 {
	return s.MinTalkTurns
}

func (s *ListCallDetailRecordsShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCallDetailRecordsShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCallDetailRecordsShrinkRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListCallDetailRecordsShrinkRequest) GetScriptId() *string {
	return s.ScriptId
}

func (s *ListCallDetailRecordsShrinkRequest) GetSessionIdsShrink() *string {
	return s.SessionIdsShrink
}

func (s *ListCallDetailRecordsShrinkRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListCallDetailRecordsShrinkRequest) GetTaskCompleted() *bool {
	return s.TaskCompleted
}

func (s *ListCallDetailRecordsShrinkRequest) SetAccessChannelId(v string) *ListCallDetailRecordsShrinkRequest {
	s.AccessChannelId = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetAccessChannelType(v string) *ListCallDetailRecordsShrinkRequest {
	s.AccessChannelType = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetCallee(v string) *ListCallDetailRecordsShrinkRequest {
	s.Callee = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetCaller(v string) *ListCallDetailRecordsShrinkRequest {
	s.Caller = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetCaseId(v string) *ListCallDetailRecordsShrinkRequest {
	s.CaseId = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetDispositionCodesShrink(v string) *ListCallDetailRecordsShrinkRequest {
	s.DispositionCodesShrink = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetDispositionReasonsShrink(v string) *ListCallDetailRecordsShrinkRequest {
	s.DispositionReasonsShrink = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetDraftVersion(v bool) *ListCallDetailRecordsShrinkRequest {
	s.DraftVersion = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetEndTime(v int64) *ListCallDetailRecordsShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetIncludeTranscripts(v bool) *ListCallDetailRecordsShrinkRequest {
	s.IncludeTranscripts = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetInstanceId(v string) *ListCallDetailRecordsShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetLabelSearchShrink(v string) *ListCallDetailRecordsShrinkRequest {
	s.LabelSearchShrink = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetMaxTalkTurns(v int64) *ListCallDetailRecordsShrinkRequest {
	s.MaxTalkTurns = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetMinTalkTurns(v int64) *ListCallDetailRecordsShrinkRequest {
	s.MinTalkTurns = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetPageNumber(v int32) *ListCallDetailRecordsShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetPageSize(v int32) *ListCallDetailRecordsShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetProductCode(v string) *ListCallDetailRecordsShrinkRequest {
	s.ProductCode = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetScriptId(v string) *ListCallDetailRecordsShrinkRequest {
	s.ScriptId = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetSessionIdsShrink(v string) *ListCallDetailRecordsShrinkRequest {
	s.SessionIdsShrink = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetStartTime(v int64) *ListCallDetailRecordsShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) SetTaskCompleted(v bool) *ListCallDetailRecordsShrinkRequest {
	s.TaskCompleted = &v
	return s
}

func (s *ListCallDetailRecordsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
