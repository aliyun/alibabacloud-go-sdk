// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAiCallDetailPageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryAiCallDetailPageResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryAiCallDetailPageResponseBody
	GetCode() *string
	SetData(v *QueryAiCallDetailPageResponseBodyData) *QueryAiCallDetailPageResponseBody
	GetData() *QueryAiCallDetailPageResponseBodyData
	SetMessage(v string) *QueryAiCallDetailPageResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryAiCallDetailPageResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryAiCallDetailPageResponseBody
	GetSuccess() *bool
}

type QueryAiCallDetailPageResponseBody struct {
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
	Data *QueryAiCallDetailPageResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The status code description.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A57441B2-8EB6-5B93-9F37-0A51B8E2C9F5
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API call is successful. Valid values:
	//
	// - **true**: Successful.
	//
	// - **false**: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryAiCallDetailPageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryAiCallDetailPageResponseBody) GoString() string {
	return s.String()
}

func (s *QueryAiCallDetailPageResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryAiCallDetailPageResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryAiCallDetailPageResponseBody) GetData() *QueryAiCallDetailPageResponseBodyData {
	return s.Data
}

func (s *QueryAiCallDetailPageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryAiCallDetailPageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryAiCallDetailPageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryAiCallDetailPageResponseBody) SetAccessDeniedDetail(v string) *QueryAiCallDetailPageResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBody) SetCode(v string) *QueryAiCallDetailPageResponseBody {
	s.Code = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBody) SetData(v *QueryAiCallDetailPageResponseBodyData) *QueryAiCallDetailPageResponseBody {
	s.Data = v
	return s
}

func (s *QueryAiCallDetailPageResponseBody) SetMessage(v string) *QueryAiCallDetailPageResponseBody {
	s.Message = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBody) SetRequestId(v string) *QueryAiCallDetailPageResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBody) SetSuccess(v bool) *QueryAiCallDetailPageResponseBody {
	s.Success = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryAiCallDetailPageResponseBodyData struct {
	// The list of task detail data.
	List []*QueryAiCallDetailPageResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 60
	PageNo *int64 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 5
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 2
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s QueryAiCallDetailPageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryAiCallDetailPageResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryAiCallDetailPageResponseBodyData) GetList() []*QueryAiCallDetailPageResponseBodyDataList {
	return s.List
}

func (s *QueryAiCallDetailPageResponseBodyData) GetPageNo() *int64 {
	return s.PageNo
}

func (s *QueryAiCallDetailPageResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *QueryAiCallDetailPageResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *QueryAiCallDetailPageResponseBodyData) SetList(v []*QueryAiCallDetailPageResponseBodyDataList) *QueryAiCallDetailPageResponseBodyData {
	s.List = v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyData) SetPageNo(v int64) *QueryAiCallDetailPageResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyData) SetPageSize(v int64) *QueryAiCallDetailPageResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyData) SetTotal(v int64) *QueryAiCallDetailPageResponseBodyData {
	s.Total = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyData) Validate() error {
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

type QueryAiCallDetailPageResponseBodyDataList struct {
	// The batch ID.
	//
	// example:
	//
	// 1183**************
	BatchId *string `json:"BatchId,omitempty" xml:"BatchId,omitempty"`
	// The branch ID.
	//
	// example:
	//
	// 49
	BranchId *int64 `json:"BranchId,omitempty" xml:"BranchId,omitempty"`
	// The branch name.
	//
	// example:
	//
	// Default branch
	BranchName *string `json:"BranchName,omitempty" xml:"BranchName,omitempty"`
	// The version ID.
	//
	// example:
	//
	// 9
	BranchVersionId *int64 `json:"BranchVersionId,omitempty" xml:"BranchVersionId,omitempty"`
	// The expiration time of the outbound call detail. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1785412820000
	CallExpireTime *int64 `json:"CallExpireTime,omitempty" xml:"CallExpireTime,omitempty"`
	// The call ID.
	//
	// example:
	//
	// 123*****456^123*****456
	CallId *string `json:"CallId,omitempty" xml:"CallId,omitempty"`
	// The call result.
	//
	// example:
	//
	// Answered
	CallResult *string `json:"CallResult,omitempty" xml:"CallResult,omitempty"`
	// The called number.
	//
	// example:
	//
	// 0537101****
	CalledNumber *string `json:"CalledNumber,omitempty" xml:"CalledNumber,omitempty"`
	// The call time. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1748948749000
	CallingTime *int64 `json:"CallingTime,omitempty" xml:"CallingTime,omitempty"`
	// The call duration. Unit: seconds.
	//
	// example:
	//
	// 100
	ConversationDuration *int64 `json:"ConversationDuration,omitempty" xml:"ConversationDuration,omitempty"`
	// The chat record information. The structure is a JSON array, and the chat records are sorted in chronological order. Details are as follows:
	//
	// ```json
	//
	// [
	//
	//     {
	//
	//         "content":"Chat content",
	//
	//         "role":"Role",// Valid values: user (user), assistant (bot)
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
	//     {
	//
	//         "content": "Hello 111, age 222, male. I am the official consultant for *	- Automobile. We have launched a new model called **; *	- is now on the market, starting at *	- 10,000 CNY, and 	- units were sold in *	- minutes. Would you like to learn more about it?",
	//
	//         "role": "assistant"
	//
	//     },
	//
	//     {
	//
	//         "content": "<Customer interrupts> Hey, who are you?",
	//
	//         "role": "user"
	//
	//     },
	//
	//     {
	//
	//         "content": "<Customer interrupts> Say that again.",
	//
	//         "role": "user"
	//
	//     },
	//
	//     {
	//
	//         "content": "Hey, I didn\"t catch that.",
	//
	//         "role": "user"
	//
	//     },
	//
	//     {
	//
	//         "content": "What are you saying?",
	//
	//         "role": "user"
	//
	//     },
	//
	//     {
	//
	//         "content": "Hello,",
	//
	//         "role": "assistant"
	//
	//     },
	//
	//     {
	//
	//         "content": "I am the sales service consultant at *	- Automobile headquarters.",
	//
	//         "role": "assistant"
	//
	//     },
	//
	//     {
	//
	//         "content": "We recently launched a new car, **. Would you like to know if you are interested in this model?",
	//
	//         "role": "assistant"
	//
	//     },
	//
	//     {
	//
	//         "content": "<Customer interrupts> Hey, then who am I?",
	//
	//         "role": "user"
	//
	//     },
	//
	//     {
	//
	//         "content": "What are you talking about?",
	//
	//         "role": "user"
	//
	//     },
	//
	//     {
	//
	//         "content": "Sorry to bother you, Mr. 111.",
	//
	//         "role": "assistant"
	//
	//     },
	//
	//     {
	//
	//         "content": "Have a nice day! Goodbye!",
	//
	//         "role": "assistant"
	//
	//     }
	//
	// ]
	ConversationRecord *string `json:"ConversationRecord,omitempty" xml:"ConversationRecord,omitempty"`
	// The number of conversation turns.
	//
	// example:
	//
	// 10
	ConversationTurnCount *int64 `json:"ConversationTurnCount,omitempty" xml:"ConversationTurnCount,omitempty"`
	// The task detail ID.
	//
	// example:
	//
	// 9662*************
	DetailId *string `json:"DetailId,omitempty" xml:"DetailId,omitempty"`
	// The encryption method. Valid values:
	//
	// - 0: No encryption.
	//
	// - 1: MD5.
	//
	// - 2: SHA256.
	//
	// - 3: SM3.
	//
	// example:
	//
	// 1
	EncryptionType *int64 `json:"EncryptionType,omitempty" xml:"EncryptionType,omitempty"`
	// The experiment group name.
	//
	// example:
	//
	// Control group
	ExperimentGroupName *string `json:"ExperimentGroupName,omitempty" xml:"ExperimentGroupName,omitempty"`
	// The experiment name.
	//
	// example:
	//
	// AB test 1
	ExperimentName *string `json:"ExperimentName,omitempty" xml:"ExperimentName,omitempty"`
	// The reason for the call failure. This field is returned only when the call fails.
	//
	// example:
	//
	// Account suspended
	FailedReason *string `json:"FailedReason,omitempty" xml:"FailedReason,omitempty"`
	// The import time. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1748948749000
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
	// The business transaction ID reserved for external input. You can use a unique ID for business association.
	//
	// example:
	//
	// outId
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The download path of the recording file. This field is returned only after the recording file is generated.
	//
	// example:
	//
	// https://*******
	RecordingFilePath *string `json:"RecordingFilePath,omitempty" xml:"RecordingFilePath,omitempty"`
	// The task detail status. Valid values:
	//
	// - 0: Initialized.
	//
	// - 1: Waiting for call.
	//
	// - 2: Waiting for retry.
	//
	// - 3: Calling.
	//
	// - 4: Call ended.
	//
	// - 5: Call failed.
	//
	// Only 4 and 5 are final states.
	//
	// example:
	//
	// 4
	Status *int64 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 1187**************
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The version name.
	//
	// example:
	//
	// Default version
	VersionName *string `json:"VersionName,omitempty" xml:"VersionName,omitempty"`
	// The version number.
	//
	// example:
	//
	// 1
	VersionNo *int64 `json:"VersionNo,omitempty" xml:"VersionNo,omitempty"`
}

func (s QueryAiCallDetailPageResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s QueryAiCallDetailPageResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetBatchId() *string {
	return s.BatchId
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetBranchId() *int64 {
	return s.BranchId
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetBranchName() *string {
	return s.BranchName
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetBranchVersionId() *int64 {
	return s.BranchVersionId
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetCallExpireTime() *int64 {
	return s.CallExpireTime
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetCallId() *string {
	return s.CallId
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetCallResult() *string {
	return s.CallResult
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetCalledNumber() *string {
	return s.CalledNumber
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetCallingTime() *int64 {
	return s.CallingTime
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetConversationDuration() *int64 {
	return s.ConversationDuration
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetConversationRecord() *string {
	return s.ConversationRecord
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetConversationTurnCount() *int64 {
	return s.ConversationTurnCount
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetDetailId() *string {
	return s.DetailId
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetEncryptionType() *int64 {
	return s.EncryptionType
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetExperimentGroupName() *string {
	return s.ExperimentGroupName
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetExperimentName() *string {
	return s.ExperimentName
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetFailedReason() *string {
	return s.FailedReason
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetImportedTime() *int64 {
	return s.ImportedTime
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetMajorIntent() *string {
	return s.MajorIntent
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetOptions() *string {
	return s.Options
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetOutId() *string {
	return s.OutId
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetRecordingFilePath() *string {
	return s.RecordingFilePath
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetStatus() *int64 {
	return s.Status
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetTaskId() *string {
	return s.TaskId
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetVersionName() *string {
	return s.VersionName
}

func (s *QueryAiCallDetailPageResponseBodyDataList) GetVersionNo() *int64 {
	return s.VersionNo
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetBatchId(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.BatchId = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetBranchId(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.BranchId = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetBranchName(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.BranchName = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetBranchVersionId(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.BranchVersionId = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetCallExpireTime(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.CallExpireTime = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetCallId(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.CallId = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetCallResult(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.CallResult = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetCalledNumber(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.CalledNumber = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetCallingTime(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.CallingTime = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetConversationDuration(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.ConversationDuration = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetConversationRecord(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.ConversationRecord = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetConversationTurnCount(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.ConversationTurnCount = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetDetailId(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.DetailId = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetEncryptionType(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.EncryptionType = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetExperimentGroupName(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.ExperimentGroupName = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetExperimentName(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.ExperimentName = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetFailedReason(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.FailedReason = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetImportedTime(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.ImportedTime = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetMajorIntent(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.MajorIntent = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetOptions(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.Options = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetOutId(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.OutId = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetRecordingFilePath(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.RecordingFilePath = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetStatus(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.Status = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetTaskId(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.TaskId = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetVersionName(v string) *QueryAiCallDetailPageResponseBodyDataList {
	s.VersionName = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) SetVersionNo(v int64) *QueryAiCallDetailPageResponseBodyDataList {
	s.VersionNo = &v
	return s
}

func (s *QueryAiCallDetailPageResponseBodyDataList) Validate() error {
	return dara.Validate(s)
}
