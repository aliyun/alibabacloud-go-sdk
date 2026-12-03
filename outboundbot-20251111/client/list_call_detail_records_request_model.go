// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCallDetailRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessChannelId(v string) *ListCallDetailRecordsRequest
	GetAccessChannelId() *string
	SetAccessChannelType(v string) *ListCallDetailRecordsRequest
	GetAccessChannelType() *string
	SetCallee(v string) *ListCallDetailRecordsRequest
	GetCallee() *string
	SetCaller(v string) *ListCallDetailRecordsRequest
	GetCaller() *string
	SetCaseId(v string) *ListCallDetailRecordsRequest
	GetCaseId() *string
	SetDispositionCodes(v []*string) *ListCallDetailRecordsRequest
	GetDispositionCodes() []*string
	SetDispositionReasons(v []*string) *ListCallDetailRecordsRequest
	GetDispositionReasons() []*string
	SetDraftVersion(v bool) *ListCallDetailRecordsRequest
	GetDraftVersion() *bool
	SetEndTime(v int64) *ListCallDetailRecordsRequest
	GetEndTime() *int64
	SetIncludeTranscripts(v bool) *ListCallDetailRecordsRequest
	GetIncludeTranscripts() *bool
	SetInstanceId(v string) *ListCallDetailRecordsRequest
	GetInstanceId() *string
	SetLabelSearch(v map[string]*string) *ListCallDetailRecordsRequest
	GetLabelSearch() map[string]*string
	SetMaxTalkTurns(v int64) *ListCallDetailRecordsRequest
	GetMaxTalkTurns() *int64
	SetMinTalkTurns(v int64) *ListCallDetailRecordsRequest
	GetMinTalkTurns() *int64
	SetPageNumber(v int32) *ListCallDetailRecordsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListCallDetailRecordsRequest
	GetPageSize() *int32
	SetProductCode(v string) *ListCallDetailRecordsRequest
	GetProductCode() *string
	SetScriptId(v string) *ListCallDetailRecordsRequest
	GetScriptId() *string
	SetSessionIds(v []*string) *ListCallDetailRecordsRequest
	GetSessionIds() []*string
	SetStartTime(v int64) *ListCallDetailRecordsRequest
	GetStartTime() *int64
	SetTaskCompleted(v bool) *ListCallDetailRecordsRequest
	GetTaskCompleted() *bool
}

type ListCallDetailRecordsRequest struct {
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
	DispositionCodes []*string `json:"DispositionCodes,omitempty" xml:"DispositionCodes,omitempty" type:"Repeated"`
	// The list of disposition reasons for filtering. The value is a JSON string array. Valid values for Answered: Normal, SilenceTimeout, TurnsLimitExceeded, Exception, and Transferred. Valid values for Unanswered: Busy, NotExist, PowerOff, OutOfService, NotConnected, NoAnswer, Restricted, and NoRecognized. Valid values for Forbidden: IVR and IVA.
	//
	// example:
	//
	// ["Transferred"]
	DispositionReasons []*string `json:"DispositionReasons,omitempty" xml:"DispositionReasons,omitempty" type:"Repeated"`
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
	LabelSearch map[string]*string `json:"LabelSearch,omitempty" xml:"LabelSearch,omitempty"`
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
	SessionIds []*string `json:"SessionIds,omitempty" xml:"SessionIds,omitempty" type:"Repeated"`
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

func (s ListCallDetailRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCallDetailRecordsRequest) GoString() string {
	return s.String()
}

func (s *ListCallDetailRecordsRequest) GetAccessChannelId() *string {
	return s.AccessChannelId
}

func (s *ListCallDetailRecordsRequest) GetAccessChannelType() *string {
	return s.AccessChannelType
}

func (s *ListCallDetailRecordsRequest) GetCallee() *string {
	return s.Callee
}

func (s *ListCallDetailRecordsRequest) GetCaller() *string {
	return s.Caller
}

func (s *ListCallDetailRecordsRequest) GetCaseId() *string {
	return s.CaseId
}

func (s *ListCallDetailRecordsRequest) GetDispositionCodes() []*string {
	return s.DispositionCodes
}

func (s *ListCallDetailRecordsRequest) GetDispositionReasons() []*string {
	return s.DispositionReasons
}

func (s *ListCallDetailRecordsRequest) GetDraftVersion() *bool {
	return s.DraftVersion
}

func (s *ListCallDetailRecordsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListCallDetailRecordsRequest) GetIncludeTranscripts() *bool {
	return s.IncludeTranscripts
}

func (s *ListCallDetailRecordsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListCallDetailRecordsRequest) GetLabelSearch() map[string]*string {
	return s.LabelSearch
}

func (s *ListCallDetailRecordsRequest) GetMaxTalkTurns() *int64 {
	return s.MaxTalkTurns
}

func (s *ListCallDetailRecordsRequest) GetMinTalkTurns() *int64 {
	return s.MinTalkTurns
}

func (s *ListCallDetailRecordsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCallDetailRecordsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCallDetailRecordsRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListCallDetailRecordsRequest) GetScriptId() *string {
	return s.ScriptId
}

func (s *ListCallDetailRecordsRequest) GetSessionIds() []*string {
	return s.SessionIds
}

func (s *ListCallDetailRecordsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListCallDetailRecordsRequest) GetTaskCompleted() *bool {
	return s.TaskCompleted
}

func (s *ListCallDetailRecordsRequest) SetAccessChannelId(v string) *ListCallDetailRecordsRequest {
	s.AccessChannelId = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetAccessChannelType(v string) *ListCallDetailRecordsRequest {
	s.AccessChannelType = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetCallee(v string) *ListCallDetailRecordsRequest {
	s.Callee = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetCaller(v string) *ListCallDetailRecordsRequest {
	s.Caller = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetCaseId(v string) *ListCallDetailRecordsRequest {
	s.CaseId = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetDispositionCodes(v []*string) *ListCallDetailRecordsRequest {
	s.DispositionCodes = v
	return s
}

func (s *ListCallDetailRecordsRequest) SetDispositionReasons(v []*string) *ListCallDetailRecordsRequest {
	s.DispositionReasons = v
	return s
}

func (s *ListCallDetailRecordsRequest) SetDraftVersion(v bool) *ListCallDetailRecordsRequest {
	s.DraftVersion = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetEndTime(v int64) *ListCallDetailRecordsRequest {
	s.EndTime = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetIncludeTranscripts(v bool) *ListCallDetailRecordsRequest {
	s.IncludeTranscripts = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetInstanceId(v string) *ListCallDetailRecordsRequest {
	s.InstanceId = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetLabelSearch(v map[string]*string) *ListCallDetailRecordsRequest {
	s.LabelSearch = v
	return s
}

func (s *ListCallDetailRecordsRequest) SetMaxTalkTurns(v int64) *ListCallDetailRecordsRequest {
	s.MaxTalkTurns = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetMinTalkTurns(v int64) *ListCallDetailRecordsRequest {
	s.MinTalkTurns = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetPageNumber(v int32) *ListCallDetailRecordsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetPageSize(v int32) *ListCallDetailRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetProductCode(v string) *ListCallDetailRecordsRequest {
	s.ProductCode = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetScriptId(v string) *ListCallDetailRecordsRequest {
	s.ScriptId = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetSessionIds(v []*string) *ListCallDetailRecordsRequest {
	s.SessionIds = v
	return s
}

func (s *ListCallDetailRecordsRequest) SetStartTime(v int64) *ListCallDetailRecordsRequest {
	s.StartTime = &v
	return s
}

func (s *ListCallDetailRecordsRequest) SetTaskCompleted(v bool) *ListCallDetailRecordsRequest {
	s.TaskCompleted = &v
	return s
}

func (s *ListCallDetailRecordsRequest) Validate() error {
	return dara.Validate(s)
}
