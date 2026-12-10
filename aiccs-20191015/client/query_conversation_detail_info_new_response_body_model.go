// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryConversationDetailInfoNewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryConversationDetailInfoNewResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryConversationDetailInfoNewResponseBody
	GetCode() *string
	SetData(v *QueryConversationDetailInfoNewResponseBodyData) *QueryConversationDetailInfoNewResponseBody
	GetData() *QueryConversationDetailInfoNewResponseBodyData
	SetMessage(v string) *QueryConversationDetailInfoNewResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryConversationDetailInfoNewResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryConversationDetailInfoNewResponseBody
	GetSuccess() *bool
}

type QueryConversationDetailInfoNewResponseBody struct {
	// The detailed reasons for access denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The response data.
	Data *QueryConversationDetailInfoNewResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The description of the status code.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// D9CB3933-9FE3-4870-BA8E-2BEE91B69D23
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the operation was called successfully. Valid values:
	//
	// - **true**: success
	//
	// - **false**: failure
	//
	// example:
	//
	// false
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryConversationDetailInfoNewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoNewResponseBody) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoNewResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryConversationDetailInfoNewResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryConversationDetailInfoNewResponseBody) GetData() *QueryConversationDetailInfoNewResponseBodyData {
	return s.Data
}

func (s *QueryConversationDetailInfoNewResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryConversationDetailInfoNewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryConversationDetailInfoNewResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryConversationDetailInfoNewResponseBody) SetAccessDeniedDetail(v string) *QueryConversationDetailInfoNewResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBody) SetCode(v string) *QueryConversationDetailInfoNewResponseBody {
	s.Code = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBody) SetData(v *QueryConversationDetailInfoNewResponseBodyData) *QueryConversationDetailInfoNewResponseBody {
	s.Data = v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBody) SetMessage(v string) *QueryConversationDetailInfoNewResponseBody {
	s.Message = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBody) SetRequestId(v string) *QueryConversationDetailInfoNewResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBody) SetSuccess(v bool) *QueryConversationDetailInfoNewResponseBody {
	s.Success = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryConversationDetailInfoNewResponseBodyData struct {
	// The batch ID.
	//
	// example:
	//
	// 1234******
	BatchId *string `json:"BatchId,omitempty" xml:"BatchId,omitempty"`
	// The branch ID.
	//
	// example:
	//
	// 68
	BranchId *int64 `json:"BranchId,omitempty" xml:"BranchId,omitempty"`
	// The unique ID of the call.
	//
	// example:
	//
	// 123*******^213******
	CallId *string `json:"CallId,omitempty" xml:"CallId,omitempty"`
	// The call result. Valid values:
	//
	// - CALL_FORWARDING: call forwarding
	//
	// - INCOMING_CALL_BARRED: incoming call barred
	//
	// - CALL_REJECTED: call rejected
	//
	// - ANSWERED: answered
	//
	// - USER_BUSY: callee busy
	//
	// - POWERED_OFF: powered off
	//
	// - NO_USER_RESPONSE: out of service area
	//
	// - OPERATOR_BLOCK: blocked by carrier
	//
	// - OTHERS: other statuses
	//
	// - SUSPEND: suspended
	//
	// - CANCEL: canceled by caller
	//
	// - INVALID_NUMBER: invalid number
	//
	// - UNAVAILABLE: temporarily unavailable
	//
	// - NETWORK_BUSY: network busy
	//
	// - NO_ANSWER: no answer
	//
	// example:
	//
	// ANSWERED
	CallResult *string `json:"CallResult,omitempty" xml:"CallResult,omitempty"`
	// The called number.
	//
	// example:
	//
	// 130********
	CalledPhone *string `json:"CalledPhone,omitempty" xml:"CalledPhone,omitempty"`
	// The calling number.
	//
	// example:
	//
	// 0571*******
	CallerPhone *string `json:"CallerPhone,omitempty" xml:"CallerPhone,omitempty"`
	// The chat record information. The structure is a JSON array. The chat records are sorted in chronological order. Details:
	//
	// ```json
	//
	// [
	//
	//     {
	//
	//         "content":"Chat content",
	//
	//         "role":"Role",//Valid values: user (user), assistant (chatbot)
	//
	//     }
	//
	// ]
	//
	// ```
	//
	// example:
	//
	// [
	//
	//   {
	//
	//     "content": "Hello 111, age 222, male. I am the official consultant for *	- Motors. We have launched a new model, **; it is now on the market with a starting price of *	- ten thousand yuan, and 	- units were sold in *	- minutes. Would you like to know more?",
	//
	//     "role": "assistant"
	//
	//   },
	//
	//   {
	//
	//     "content": "<Customer interruption> Hey, who are you?",
	//
	//     "role": "user"
	//
	//   },
	//
	//   {
	//
	//     "content": "<Customer interruption> Say that again.",
	//
	//     "role": "user"
	//
	//   }]
	ConversationRecord *string `json:"ConversationRecord,omitempty" xml:"ConversationRecord,omitempty"`
	// The number of conversation turns.
	//
	// example:
	//
	// 23
	ConversationTurnCount *int64 `json:"ConversationTurnCount,omitempty" xml:"ConversationTurnCount,omitempty"`
	// The task detail ID.
	//
	// example:
	//
	// 1234*******
	DetailId *string `json:"DetailId,omitempty" xml:"DetailId,omitempty"`
	// The call duration. The value is 0 if the call is not connected. Unit: seconds.
	//
	// example:
	//
	// 30
	Duration *int64 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The encryption method. Valid values:
	//
	// - 0: no encryption
	//
	// - 1: MD5
	//
	// - 2: SHA256
	//
	// - 3: SM3
	//
	// example:
	//
	// 28
	EncryptionType *int64 `json:"EncryptionType,omitempty" xml:"EncryptionType,omitempty"`
	// The failure reason.
	//
	// example:
	//
	// Manually canceled
	FailedReason *string `json:"FailedReason,omitempty" xml:"FailedReason,omitempty"`
	// The list of frozen skill snapshots at the start of the call.
	FrozenSkills []*QueryConversationDetailInfoNewResponseBodyDataFrozenSkills `json:"FrozenSkills,omitempty" xml:"FrozenSkills,omitempty" type:"Repeated"`
	// The hang-up direction. Valid values:
	//
	// - **0**: user
	//
	// - **1**: chatbot
	//
	// example:
	//
	// 0
	HangupDirection *string `json:"HangupDirection,omitempty" xml:"HangupDirection,omitempty"`
	// The import time. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 43
	ImportedTime *int64 `json:"ImportedTime,omitempty" xml:"ImportedTime,omitempty"`
	// The primary intent.
	//
	// example:
	//
	// A
	MajorIntent *string `json:"MajorIntent,omitempty" xml:"MajorIntent,omitempty"`
	// The variable information used at runtime. The information is stored in this field as key-value pairs.
	//
	// example:
	//
	// {
	//
	//   "date": "666",
	//
	//   "phoneNumber": "777",
	//
	//   "distance": "555",
	//
	//   "mendian": "444",
	//
	//   "sex": "Male",
	//
	//   "name": "111",
	//
	//   "age": "222"
	//
	// }
	Options *string `json:"Options,omitempty" xml:"Options,omitempty"`
	// The business transaction ID passed from external systems. You can use a unique ID to associate business data.
	//
	// example:
	//
	// 123***
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The output tag information.
	OutputTags []*QueryConversationDetailInfoNewResponseBodyDataOutputTags `json:"OutputTags,omitempty" xml:"OutputTags,omitempty" type:"Repeated"`
	// The time when the call was answered. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 12349732441
	PickUpTime *int64 `json:"PickUpTime,omitempty" xml:"PickUpTime,omitempty"`
	// The download URL of the recording file. This field is returned only after the recording file is generated.
	//
	// example:
	//
	// recording.oss.file
	RecordingFileDownloadUrl *string `json:"RecordingFileDownloadUrl,omitempty" xml:"RecordingFileDownloadUrl,omitempty"`
	// The time when the call ended. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 7
	ReleaseTime *int64 `json:"ReleaseTime,omitempty" xml:"ReleaseTime,omitempty"`
	// The time when the call started. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1286987391
	StartCallTime *int64 `json:"StartCallTime,omitempty" xml:"StartCallTime,omitempty"`
	// The agent status.
	//
	// example:
	//
	// 72
	Status *int64 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The call status code. For more information, see [Call status codes](https://help.aliyun.com/document_detail/112804.html) in Voice Messaging.
	//
	// example:
	//
	// 200005
	StatusCode *string `json:"StatusCode,omitempty" xml:"StatusCode,omitempty"`
	// The call status message returned by the carrier.
	//
	// example:
	//
	// Call ended (two-way call)
	StatusMsg *string `json:"StatusMsg,omitempty" xml:"StatusMsg,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 138************
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The call variable information.
	Variables []*QueryConversationDetailInfoNewResponseBodyDataVariables `json:"Variables,omitempty" xml:"Variables,omitempty" type:"Repeated"`
}

func (s QueryConversationDetailInfoNewResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoNewResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetBatchId() *string {
	return s.BatchId
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetBranchId() *int64 {
	return s.BranchId
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetCallId() *string {
	return s.CallId
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetCallResult() *string {
	return s.CallResult
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetCalledPhone() *string {
	return s.CalledPhone
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetCallerPhone() *string {
	return s.CallerPhone
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetConversationRecord() *string {
	return s.ConversationRecord
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetConversationTurnCount() *int64 {
	return s.ConversationTurnCount
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetDetailId() *string {
	return s.DetailId
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetDuration() *int64 {
	return s.Duration
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetEncryptionType() *int64 {
	return s.EncryptionType
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetFailedReason() *string {
	return s.FailedReason
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetFrozenSkills() []*QueryConversationDetailInfoNewResponseBodyDataFrozenSkills {
	return s.FrozenSkills
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetHangupDirection() *string {
	return s.HangupDirection
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetImportedTime() *int64 {
	return s.ImportedTime
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetMajorIntent() *string {
	return s.MajorIntent
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetOptions() *string {
	return s.Options
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetOutId() *string {
	return s.OutId
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetOutputTags() []*QueryConversationDetailInfoNewResponseBodyDataOutputTags {
	return s.OutputTags
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetPickUpTime() *int64 {
	return s.PickUpTime
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetRecordingFileDownloadUrl() *string {
	return s.RecordingFileDownloadUrl
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetReleaseTime() *int64 {
	return s.ReleaseTime
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetStartCallTime() *int64 {
	return s.StartCallTime
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetStatus() *int64 {
	return s.Status
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetStatusCode() *string {
	return s.StatusCode
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetStatusMsg() *string {
	return s.StatusMsg
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *QueryConversationDetailInfoNewResponseBodyData) GetVariables() []*QueryConversationDetailInfoNewResponseBodyDataVariables {
	return s.Variables
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetBatchId(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.BatchId = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetBranchId(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.BranchId = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetCallId(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.CallId = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetCallResult(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.CallResult = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetCalledPhone(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.CalledPhone = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetCallerPhone(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.CallerPhone = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetConversationRecord(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.ConversationRecord = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetConversationTurnCount(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.ConversationTurnCount = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetDetailId(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.DetailId = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetDuration(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.Duration = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetEncryptionType(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.EncryptionType = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetFailedReason(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.FailedReason = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetFrozenSkills(v []*QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) *QueryConversationDetailInfoNewResponseBodyData {
	s.FrozenSkills = v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetHangupDirection(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.HangupDirection = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetImportedTime(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.ImportedTime = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetMajorIntent(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.MajorIntent = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetOptions(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.Options = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetOutId(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.OutId = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetOutputTags(v []*QueryConversationDetailInfoNewResponseBodyDataOutputTags) *QueryConversationDetailInfoNewResponseBodyData {
	s.OutputTags = v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetPickUpTime(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.PickUpTime = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetRecordingFileDownloadUrl(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.RecordingFileDownloadUrl = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetReleaseTime(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.ReleaseTime = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetStartCallTime(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.StartCallTime = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetStatus(v int64) *QueryConversationDetailInfoNewResponseBodyData {
	s.Status = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetStatusCode(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.StatusCode = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetStatusMsg(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.StatusMsg = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetTaskId(v string) *QueryConversationDetailInfoNewResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) SetVariables(v []*QueryConversationDetailInfoNewResponseBodyDataVariables) *QueryConversationDetailInfoNewResponseBodyData {
	s.Variables = v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyData) Validate() error {
	if s.FrozenSkills != nil {
		for _, item := range s.FrozenSkills {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OutputTags != nil {
		for _, item := range s.OutputTags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Variables != nil {
		for _, item := range s.Variables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryConversationDetailInfoNewResponseBodyDataFrozenSkills struct {
	// The load mode.
	//
	// example:
	//
	// PRELOAD / ON_DEMAND
	LoadMode *string `json:"LoadMode,omitempty" xml:"LoadMode,omitempty"`
	// The skill business ID.
	//
	// example:
	//
	// 111111
	SkillId *string `json:"SkillId,omitempty" xml:"SkillId,omitempty"`
	// The skill name.
	//
	// example:
	//
	// Name
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
	// The frozen skill version.
	//
	// example:
	//
	// V3-Test
	SkillVersion *string `json:"SkillVersion,omitempty" xml:"SkillVersion,omitempty"`
	// The version policy.
	//
	// example:
	//
	// PINNED / FOLLOW_CURRENT
	VersionPolicy *string `json:"VersionPolicy,omitempty" xml:"VersionPolicy,omitempty"`
}

func (s QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) GetLoadMode() *string {
	return s.LoadMode
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) GetSkillId() *string {
	return s.SkillId
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) GetSkillName() *string {
	return s.SkillName
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) GetSkillVersion() *string {
	return s.SkillVersion
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) GetVersionPolicy() *string {
	return s.VersionPolicy
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) SetLoadMode(v string) *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills {
	s.LoadMode = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) SetSkillId(v string) *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills {
	s.SkillId = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) SetSkillName(v string) *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills {
	s.SkillName = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) SetSkillVersion(v string) *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills {
	s.SkillVersion = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) SetVersionPolicy(v string) *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills {
	s.VersionPolicy = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataFrozenSkills) Validate() error {
	return dara.Validate(s)
}

type QueryConversationDetailInfoNewResponseBodyDataOutputTags struct {
	// The tag ID.
	//
	// example:
	//
	// 12
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The tag description.
	//
	// example:
	//
	// Evaluate the customer\"s interest in the vehicle model and purchase likelihood
	OutputTagDescription *string `json:"OutputTagDescription,omitempty" xml:"OutputTagDescription,omitempty"`
	// The tag name.
	//
	// example:
	//
	// Customer intent level
	OutputTagName *string `json:"OutputTagName,omitempty" xml:"OutputTagName,omitempty"`
	// The tag value.
	//
	// example:
	//
	// ["High (very positive, high probability of conversion)"]
	OutputTagValue *string `json:"OutputTagValue,omitempty" xml:"OutputTagValue,omitempty"`
}

func (s QueryConversationDetailInfoNewResponseBodyDataOutputTags) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoNewResponseBodyDataOutputTags) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) GetId() *string {
	return s.Id
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) GetOutputTagDescription() *string {
	return s.OutputTagDescription
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) GetOutputTagName() *string {
	return s.OutputTagName
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) GetOutputTagValue() *string {
	return s.OutputTagValue
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) SetId(v string) *QueryConversationDetailInfoNewResponseBodyDataOutputTags {
	s.Id = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) SetOutputTagDescription(v string) *QueryConversationDetailInfoNewResponseBodyDataOutputTags {
	s.OutputTagDescription = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) SetOutputTagName(v string) *QueryConversationDetailInfoNewResponseBodyDataOutputTags {
	s.OutputTagName = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) SetOutputTagValue(v string) *QueryConversationDetailInfoNewResponseBodyDataOutputTags {
	s.OutputTagValue = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataOutputTags) Validate() error {
	return dara.Validate(s)
}

type QueryConversationDetailInfoNewResponseBodyDataVariables struct {
	// The variable ID.
	//
	// example:
	//
	// 123
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The variable key.
	//
	// example:
	//
	// name
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The variable name.
	//
	// example:
	//
	// user name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether the variable is required.
	//
	// example:
	//
	// false
	Required *bool `json:"Required,omitempty" xml:"Required,omitempty"`
	// The source.
	//
	// example:
	//
	// source
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The variable value.
	//
	// example:
	//
	// mike
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s QueryConversationDetailInfoNewResponseBodyDataVariables) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoNewResponseBodyDataVariables) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) GetId() *string {
	return s.Id
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) GetKey() *string {
	return s.Key
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) GetName() *string {
	return s.Name
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) GetRequired() *bool {
	return s.Required
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) GetSource() *string {
	return s.Source
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) GetValue() *string {
	return s.Value
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) SetId(v string) *QueryConversationDetailInfoNewResponseBodyDataVariables {
	s.Id = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) SetKey(v string) *QueryConversationDetailInfoNewResponseBodyDataVariables {
	s.Key = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) SetName(v string) *QueryConversationDetailInfoNewResponseBodyDataVariables {
	s.Name = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) SetRequired(v bool) *QueryConversationDetailInfoNewResponseBodyDataVariables {
	s.Required = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) SetSource(v string) *QueryConversationDetailInfoNewResponseBodyDataVariables {
	s.Source = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) SetValue(v string) *QueryConversationDetailInfoNewResponseBodyDataVariables {
	s.Value = &v
	return s
}

func (s *QueryConversationDetailInfoNewResponseBodyDataVariables) Validate() error {
	return dara.Validate(s)
}
