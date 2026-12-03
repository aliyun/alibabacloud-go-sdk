// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCallDetailRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListCallDetailRecordsResponseBody
	GetCode() *string
	SetData(v *ListCallDetailRecordsResponseBodyData) *ListCallDetailRecordsResponseBody
	GetData() *ListCallDetailRecordsResponseBodyData
	SetHttpStatusCode(v int32) *ListCallDetailRecordsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListCallDetailRecordsResponseBody
	GetMessage() *string
	SetParams(v []*string) *ListCallDetailRecordsResponseBody
	GetParams() []*string
	SetRequestId(v string) *ListCallDetailRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCallDetailRecordsResponseBody
	GetSuccess() *bool
}

type ListCallDetailRecordsResponseBody struct {
	// The error code. It is used to troubleshoot errors when a call fails. An empty string indicates success.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated call details, including the total number of entries, page number, page size, and call list.
	//
	// example:
	//
	// {"TotalCount":1,"PageNumber":1,"PageSize":10,"List":[{"SessionId":"session-example-001","StartTime":1794823500000,"EndTime":1794823565000,"Caller":"01000000000","Callee":"19900000000","DispositionCode":"Answered","DispositionReason":"Transferred","ReleaseInitiator":"Assistant","TransferType":"Agent","TransferTarget":"agent-example-001","TalkTurns":1,"TalkTime":60000,"Duration":65000,"DraftVersion":false,"AccessChannelType":"TEST","AccessChannelId":"channel-example-001","TaskCompleted":true,"CaseId":"case-example-001","Transcripts":[{"SessionId":"session-example-001","StreamId":"stream-example-user-001","EventTime":1794823509000,"Role":"USER","Utterance":"I would like to learn about the services.","Answer":"","BeginTime":1794823506000,"EndTime":1794823509000,"Interrupted":false},{"SessionId":"session-example-001","StreamId":"stream-example-001","EventTime":1794823515000,"Role":"ASSISTANT","Utterance":"","Answer":"Hello, this is a follow-up call for the sample service.","BeginTime":1794823510000,"EndTime":1794823514000,"Interrupted":false}],"Labels":[{"Name":"Intent","Description":"The customer\"s intention level for the sample service","CandidateValues":["High","Low"],"MatchedValue":"High","System":false,"Collected":true}]}]}
	Data *ListCallDetailRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code. 200 indicates success.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message. It describes the cause of the error when a call fails. An empty string indicates success.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The list of response pass-through parameters. In error scenarios, this list may contain relevant parameter names. In normal success scenarios, this list is an empty array.
	//
	// example:
	//
	// []
	Params []*string `json:"Params,omitempty" xml:"Params,omitempty" type:"Repeated"`
	// The unique ID of the request. It is used to locate and trace the call.
	//
	// example:
	//
	// request-example-001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. Valid values: true: Successful. false: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListCallDetailRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCallDetailRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *ListCallDetailRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListCallDetailRecordsResponseBody) GetData() *ListCallDetailRecordsResponseBodyData {
	return s.Data
}

func (s *ListCallDetailRecordsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListCallDetailRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListCallDetailRecordsResponseBody) GetParams() []*string {
	return s.Params
}

func (s *ListCallDetailRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCallDetailRecordsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCallDetailRecordsResponseBody) SetCode(v string) *ListCallDetailRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *ListCallDetailRecordsResponseBody) SetData(v *ListCallDetailRecordsResponseBodyData) *ListCallDetailRecordsResponseBody {
	s.Data = v
	return s
}

func (s *ListCallDetailRecordsResponseBody) SetHttpStatusCode(v int32) *ListCallDetailRecordsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListCallDetailRecordsResponseBody) SetMessage(v string) *ListCallDetailRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *ListCallDetailRecordsResponseBody) SetParams(v []*string) *ListCallDetailRecordsResponseBody {
	s.Params = v
	return s
}

func (s *ListCallDetailRecordsResponseBody) SetRequestId(v string) *ListCallDetailRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCallDetailRecordsResponseBody) SetSuccess(v bool) *ListCallDetailRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *ListCallDetailRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCallDetailRecordsResponseBodyData struct {
	// The list of call details on the current page.
	//
	// example:
	//
	// [{"SessionId":"session-example-001","StartTime":1794823500000,"EndTime":1794823565000,"Caller":"01000000000","Callee":"19900000000","DispositionCode":"Answered","DispositionReason":"Transferred","ReleaseInitiator":"Assistant","TransferType":"Agent","TransferTarget":"agent-example-001","TalkTurns":1,"TalkTime":60000,"Duration":65000,"DraftVersion":false,"AccessChannelType":"TEST","AccessChannelId":"channel-example-001","TaskCompleted":true,"CaseId":"case-example-001","Transcripts":[{"SessionId":"session-example-001","StreamId":"stream-example-user-001","EventTime":1794823509000,"Role":"USER","Utterance":"I would like to learn about the services.","Answer":"","BeginTime":1794823506000,"EndTime":1794823509000,"Interrupted":false},{"SessionId":"session-example-001","StreamId":"stream-example-001","EventTime":1794823515000,"Role":"ASSISTANT","Utterance":"","Answer":"Hello, this is a follow-up call for the sample service.","BeginTime":1794823510000,"EndTime":1794823514000,"Interrupted":false}],"Labels":[{"Name":"Intent","Description":"The customer\"s intention level for the sample service","CandidateValues":["High","Low"],"MatchedValue":"High","System":false,"Collected":true}]}]
	List []*ListCallDetailRecordsResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// The current page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of records returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of records that meet the query conditions.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCallDetailRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCallDetailRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCallDetailRecordsResponseBodyData) GetList() []*ListCallDetailRecordsResponseBodyDataList {
	return s.List
}

func (s *ListCallDetailRecordsResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCallDetailRecordsResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCallDetailRecordsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCallDetailRecordsResponseBodyData) SetList(v []*ListCallDetailRecordsResponseBodyDataList) *ListCallDetailRecordsResponseBodyData {
	s.List = v
	return s
}

func (s *ListCallDetailRecordsResponseBodyData) SetPageNumber(v int32) *ListCallDetailRecordsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyData) SetPageSize(v int32) *ListCallDetailRecordsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyData) SetTotalCount(v int32) *ListCallDetailRecordsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyData) Validate() error {
	if s.List != nil {
		for _, item := range s.List {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCallDetailRecordsResponseBodyDataList struct {
	// The ID of the access channel used for the call.
	//
	// example:
	//
	// channel-example-001
	AccessChannelId *string `json:"AccessChannelId,omitempty" xml:"AccessChannelId,omitempty"`
	// The access channel type. Valid values: PSTN (public switched telephone network), TEST (test channel), and TRIAL (trial channel).
	//
	// example:
	//
	// TEST
	AccessChannelType *string `json:"AccessChannelType,omitempty" xml:"AccessChannelType,omitempty"`
	// The callee number. The example value is synthetic data.
	//
	// example:
	//
	// 19900000000
	Callee *string `json:"Callee,omitempty" xml:"Callee,omitempty"`
	// The caller number. The example value is synthetic data.
	//
	// example:
	//
	// 01000000000
	Caller *string `json:"Caller,omitempty" xml:"Caller,omitempty"`
	// The ID of the case associated with the call.
	//
	// example:
	//
	// case-example-001
	CaseId *string `json:"CaseId,omitempty" xml:"CaseId,omitempty"`
	// The call disposition code. Valid values: Answered, Unanswered, and Forbidden.
	//
	// example:
	//
	// Answered
	DispositionCode *string `json:"DispositionCode,omitempty" xml:"DispositionCode,omitempty"`
	// The reason for the call disposition, grouped by disposition code. For Answered: Normal (normal end), SilenceTimeout (silence timeout), TurnsLimitExceeded (turn limit exceeded), Exception (exception), and Transferred (transferred). For Unanswered: Busy (busy), NotExist (nonexistent number), PowerOff (powered off), OutOfService (out of service), NotConnected (not connected), NoAnswer (no answer), Restricted (restricted), and NoRecognized (unrecognized). For Forbidden: IVR (IVR interception) and IVA (IVA interception).
	//
	// example:
	//
	// Transferred
	DispositionReason *string `json:"DispositionReason,omitempty" xml:"DispositionReason,omitempty"`
	// Indicates whether the draft version is used. Valid values:
	//
	// - true: The draft version is used.
	//
	// - false: The draft version is not used.
	//
	// example:
	//
	// false
	DraftVersion *bool `json:"DraftVersion,omitempty" xml:"DraftVersion,omitempty"`
	// The total duration of the call, in milliseconds.
	//
	// example:
	//
	// 65000
	Duration *int64 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The end time of the call. It is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1794823565000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The list of labels for the current call, including label definitions and matching results.
	//
	// example:
	//
	// [{"Name":"Intention","Description":"The customer\"s intention level towards the sample service","CandidateValues":["High","Low"],"MatchedValue":"High","System":false,"Collected":true}]
	Labels []*ListCallDetailRecordsResponseBodyDataListLabels `json:"Labels,omitempty" xml:"Labels,omitempty" type:"Repeated"`
	// The party that initiates the hang-up. Valid values: Customer (the customer hangs up) and Assistant (the robot hangs up).
	//
	// example:
	//
	// Assistant
	ReleaseInitiator *string `json:"ReleaseInitiator,omitempty" xml:"ReleaseInitiator,omitempty"`
	// The ID of the call session. It is used to associate the call with its transcript records.
	//
	// example:
	//
	// session-example-001
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// The start time of the call. It is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1794823500000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The system call variables.
	SystemCallVariables *ListCallDetailRecordsResponseBodyDataListSystemCallVariables `json:"SystemCallVariables,omitempty" xml:"SystemCallVariables,omitempty" type:"Struct"`
	// The talk time of the call, in milliseconds.
	//
	// example:
	//
	// 60000
	TalkTime *int64 `json:"TalkTime,omitempty" xml:"TalkTime,omitempty"`
	// The number of dialogue turns in the call.
	//
	// example:
	//
	// 1
	TalkTurns *int64 `json:"TalkTurns,omitempty" xml:"TalkTurns,omitempty"`
	// Indicates whether the task is completed. Valid values:
	//
	// - true: The task is completed.
	//
	// - false: The task is not completed.
	//
	// example:
	//
	// true
	TaskCompleted *bool `json:"TaskCompleted,omitempty" xml:"TaskCompleted,omitempty"`
	// The list of transcript records. This parameter is returned only when IncludeTranscripts is set to true.
	//
	// example:
	//
	// [{"SessionId":"session-example-001","StreamId":"stream-example-user-001","EventTime":1794823509000,"Role":"USER","Utterance":"I would like to learn about the services.","Answer":"","BeginTime":1794823506000,"EndTime":1794823509000,"Interrupted":false},{"SessionId":"session-example-001","StreamId":"stream-example-001","EventTime":1794823515000,"Role":"ASSISTANT","Utterance":"","Answer":"Hello, this is a follow-up call for the sample service.","BeginTime":1794823510000,"EndTime":1794823514000,"Interrupted":false}]
	Transcripts []*ListCallDetailRecordsResponseBodyDataListTranscripts `json:"Transcripts,omitempty" xml:"Transcripts,omitempty" type:"Repeated"`
	// The transfer target. This parameter must be interpreted in combination with TransferType, corresponding to the agent, skill group, external number, or IVR flow.
	//
	// example:
	//
	// agent-example-001
	TransferTarget *string `json:"TransferTarget,omitempty" xml:"TransferTarget,omitempty"`
	// The transfer type. Valid values: Agent (human agent), SkillGroup (skill group), External (external number), and Flow (IVR flow).
	//
	// example:
	//
	// Agent
	TransferType *string `json:"TransferType,omitempty" xml:"TransferType,omitempty"`
}

func (s ListCallDetailRecordsResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s ListCallDetailRecordsResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetAccessChannelId() *string {
	return s.AccessChannelId
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetAccessChannelType() *string {
	return s.AccessChannelType
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetCallee() *string {
	return s.Callee
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetCaller() *string {
	return s.Caller
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetCaseId() *string {
	return s.CaseId
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetDispositionCode() *string {
	return s.DispositionCode
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetDispositionReason() *string {
	return s.DispositionReason
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetDraftVersion() *bool {
	return s.DraftVersion
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetDuration() *int64 {
	return s.Duration
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetLabels() []*ListCallDetailRecordsResponseBodyDataListLabels {
	return s.Labels
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetReleaseInitiator() *string {
	return s.ReleaseInitiator
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetSessionId() *string {
	return s.SessionId
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetSystemCallVariables() *ListCallDetailRecordsResponseBodyDataListSystemCallVariables {
	return s.SystemCallVariables
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetTalkTime() *int64 {
	return s.TalkTime
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetTalkTurns() *int64 {
	return s.TalkTurns
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetTaskCompleted() *bool {
	return s.TaskCompleted
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetTranscripts() []*ListCallDetailRecordsResponseBodyDataListTranscripts {
	return s.Transcripts
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetTransferTarget() *string {
	return s.TransferTarget
}

func (s *ListCallDetailRecordsResponseBodyDataList) GetTransferType() *string {
	return s.TransferType
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetAccessChannelId(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.AccessChannelId = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetAccessChannelType(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.AccessChannelType = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetCallee(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.Callee = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetCaller(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.Caller = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetCaseId(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.CaseId = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetDispositionCode(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.DispositionCode = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetDispositionReason(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.DispositionReason = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetDraftVersion(v bool) *ListCallDetailRecordsResponseBodyDataList {
	s.DraftVersion = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetDuration(v int64) *ListCallDetailRecordsResponseBodyDataList {
	s.Duration = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetEndTime(v int64) *ListCallDetailRecordsResponseBodyDataList {
	s.EndTime = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetLabels(v []*ListCallDetailRecordsResponseBodyDataListLabels) *ListCallDetailRecordsResponseBodyDataList {
	s.Labels = v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetReleaseInitiator(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.ReleaseInitiator = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetSessionId(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.SessionId = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetStartTime(v int64) *ListCallDetailRecordsResponseBodyDataList {
	s.StartTime = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetSystemCallVariables(v *ListCallDetailRecordsResponseBodyDataListSystemCallVariables) *ListCallDetailRecordsResponseBodyDataList {
	s.SystemCallVariables = v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetTalkTime(v int64) *ListCallDetailRecordsResponseBodyDataList {
	s.TalkTime = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetTalkTurns(v int64) *ListCallDetailRecordsResponseBodyDataList {
	s.TalkTurns = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetTaskCompleted(v bool) *ListCallDetailRecordsResponseBodyDataList {
	s.TaskCompleted = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetTranscripts(v []*ListCallDetailRecordsResponseBodyDataListTranscripts) *ListCallDetailRecordsResponseBodyDataList {
	s.Transcripts = v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetTransferTarget(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.TransferTarget = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) SetTransferType(v string) *ListCallDetailRecordsResponseBodyDataList {
	s.TransferType = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataList) Validate() error {
	if s.Labels != nil {
		for _, item := range s.Labels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SystemCallVariables != nil {
		if err := s.SystemCallVariables.Validate(); err != nil {
			return err
		}
	}
	if s.Transcripts != nil {
		for _, item := range s.Transcripts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCallDetailRecordsResponseBodyDataListLabels struct {
	// The set of predefined candidate values for the label.
	//
	// example:
	//
	// ["High","Low"]
	CandidateValues []*string `json:"CandidateValues,omitempty" xml:"CandidateValues,omitempty" type:"Repeated"`
	// Indicates whether the label was collected. Valid values:
	//
	// - true: Collected.
	//
	// - false: Not collected.
	//
	// example:
	//
	// true
	Collected *bool `json:"Collected,omitempty" xml:"Collected,omitempty"`
	// The description of the label, which explains the meaning of the label.
	//
	// example:
	//
	// The customer\"s intention level towards the sample service
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The label value matched in the dialogue.
	//
	// example:
	//
	// High
	MatchedValue *string `json:"MatchedValue,omitempty" xml:"MatchedValue,omitempty"`
	// The name of the label.
	//
	// example:
	//
	// Intention
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Indicates whether the label is a system label. Valid values:
	//
	// - true: System label.
	//
	// - false: Non-system label.
	//
	// example:
	//
	// false
	System *bool `json:"System,omitempty" xml:"System,omitempty"`
}

func (s ListCallDetailRecordsResponseBodyDataListLabels) String() string {
	return dara.Prettify(s)
}

func (s ListCallDetailRecordsResponseBodyDataListLabels) GoString() string {
	return s.String()
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) GetCandidateValues() []*string {
	return s.CandidateValues
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) GetCollected() *bool {
	return s.Collected
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) GetDescription() *string {
	return s.Description
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) GetMatchedValue() *string {
	return s.MatchedValue
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) GetName() *string {
	return s.Name
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) GetSystem() *bool {
	return s.System
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) SetCandidateValues(v []*string) *ListCallDetailRecordsResponseBodyDataListLabels {
	s.CandidateValues = v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) SetCollected(v bool) *ListCallDetailRecordsResponseBodyDataListLabels {
	s.Collected = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) SetDescription(v string) *ListCallDetailRecordsResponseBodyDataListLabels {
	s.Description = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) SetMatchedValue(v string) *ListCallDetailRecordsResponseBodyDataListLabels {
	s.MatchedValue = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) SetName(v string) *ListCallDetailRecordsResponseBodyDataListLabels {
	s.Name = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) SetSystem(v bool) *ListCallDetailRecordsResponseBodyDataListLabels {
	s.System = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListLabels) Validate() error {
	return dara.Validate(s)
}

type ListCallDetailRecordsResponseBodyDataListSystemCallVariables struct {
	// The call type. Valid values:
	//
	// - OUTBOUND: Outbound call.
	//
	// - INBOUND: Inbound call.
	//
	// example:
	//
	// OUTBOUND
	CallType *string `json:"CallType,omitempty" xml:"CallType,omitempty"`
}

func (s ListCallDetailRecordsResponseBodyDataListSystemCallVariables) String() string {
	return dara.Prettify(s)
}

func (s ListCallDetailRecordsResponseBodyDataListSystemCallVariables) GoString() string {
	return s.String()
}

func (s *ListCallDetailRecordsResponseBodyDataListSystemCallVariables) GetCallType() *string {
	return s.CallType
}

func (s *ListCallDetailRecordsResponseBodyDataListSystemCallVariables) SetCallType(v string) *ListCallDetailRecordsResponseBodyDataListSystemCallVariables {
	s.CallType = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListSystemCallVariables) Validate() error {
	return dara.Validate(s)
}

type ListCallDetailRecordsResponseBodyDataListTranscripts struct {
	// The bot response text. This field is valid only when Role is ASSISTANT.
	//
	// example:
	//
	// Hello, this is a follow-up call for the sample service
	Answer *string `json:"Answer,omitempty" xml:"Answer,omitempty"`
	// The start time of the sentence. It is a UNIX timestamp in milliseconds, not a relative offset from the recording. The value may be 0.
	//
	// example:
	//
	// 1794823510000
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The end time of the sentence. It is a UNIX timestamp in milliseconds, not a relative offset from the recording. The value may be 0.
	//
	// example:
	//
	// 1794823514000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The event time of the transcript record. It is a UNIX timestamp in milliseconds. The value may be 0.
	//
	// example:
	//
	// 1794823515000
	EventTime *int64 `json:"EventTime,omitempty" xml:"EventTime,omitempty"`
	// Indicates whether the dialogue was interrupted. Valid values:
	//
	// - true: Interrupted.
	//
	// - false: Not interrupted.
	//
	// example:
	//
	// false
	Interrupted *bool `json:"Interrupted,omitempty" xml:"Interrupted,omitempty"`
	// The dialogue role. Valid values: USER (user) and ASSISTANT (robot).
	//
	// example:
	//
	// ASSISTANT
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// The ID of the call session. It is used to associate the call with its transcript records.
	//
	// example:
	//
	// session-example-001
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// The stream ID of the dialogue turn. It is used to identify the corresponding dialogue text stream.
	//
	// example:
	//
	// stream-example-001
	StreamId *string `json:"StreamId,omitempty" xml:"StreamId,omitempty"`
	// The text spoken by the user. This parameter is valid only when Role is set to USER.
	//
	// example:
	//
	// I want to learn about the services
	Utterance *string `json:"Utterance,omitempty" xml:"Utterance,omitempty"`
}

func (s ListCallDetailRecordsResponseBodyDataListTranscripts) String() string {
	return dara.Prettify(s)
}

func (s ListCallDetailRecordsResponseBodyDataListTranscripts) GoString() string {
	return s.String()
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetAnswer() *string {
	return s.Answer
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetEventTime() *int64 {
	return s.EventTime
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetInterrupted() *bool {
	return s.Interrupted
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetRole() *string {
	return s.Role
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetSessionId() *string {
	return s.SessionId
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetStreamId() *string {
	return s.StreamId
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) GetUtterance() *string {
	return s.Utterance
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetAnswer(v string) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.Answer = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetBeginTime(v int64) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.BeginTime = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetEndTime(v int64) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.EndTime = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetEventTime(v int64) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.EventTime = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetInterrupted(v bool) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.Interrupted = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetRole(v string) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.Role = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetSessionId(v string) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.SessionId = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetStreamId(v string) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.StreamId = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) SetUtterance(v string) *ListCallDetailRecordsResponseBodyDataListTranscripts {
	s.Utterance = &v
	return s
}

func (s *ListCallDetailRecordsResponseBodyDataListTranscripts) Validate() error {
	return dara.Validate(s)
}
