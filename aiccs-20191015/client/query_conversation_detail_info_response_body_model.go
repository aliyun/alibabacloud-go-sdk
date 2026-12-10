// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryConversationDetailInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryConversationDetailInfoResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryConversationDetailInfoResponseBody
	GetCode() *string
	SetData(v *QueryConversationDetailInfoResponseBodyData) *QueryConversationDetailInfoResponseBody
	GetData() *QueryConversationDetailInfoResponseBodyData
	SetMessage(v string) *QueryConversationDetailInfoResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryConversationDetailInfoResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryConversationDetailInfoResponseBody
	GetSuccess() *bool
}

type QueryConversationDetailInfoResponseBody struct {
	// The details of the access denial.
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
	// The returned data.
	Data *QueryConversationDetailInfoResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The description of the status code.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F2051E18-FF3F-5C08-8D24-6F150D2AF757
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation was successful. Valid values:
	//
	// - **true**: yes
	//
	// - **false**: no
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryConversationDetailInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoResponseBody) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryConversationDetailInfoResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryConversationDetailInfoResponseBody) GetData() *QueryConversationDetailInfoResponseBodyData {
	return s.Data
}

func (s *QueryConversationDetailInfoResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryConversationDetailInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryConversationDetailInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryConversationDetailInfoResponseBody) SetAccessDeniedDetail(v string) *QueryConversationDetailInfoResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBody) SetCode(v string) *QueryConversationDetailInfoResponseBody {
	s.Code = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBody) SetData(v *QueryConversationDetailInfoResponseBodyData) *QueryConversationDetailInfoResponseBody {
	s.Data = v
	return s
}

func (s *QueryConversationDetailInfoResponseBody) SetMessage(v string) *QueryConversationDetailInfoResponseBody {
	s.Message = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBody) SetRequestId(v string) *QueryConversationDetailInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBody) SetSuccess(v bool) *QueryConversationDetailInfoResponseBody {
	s.Success = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryConversationDetailInfoResponseBodyData struct {
	// The unique ID of the call.
	//
	// example:
	//
	// 1231231231213^11231231231
	CallId *string `json:"CallId,omitempty" xml:"CallId,omitempty"`
	// The call result. Valid values:
	//
	// - CALL_FORWARDING: call forwarding
	//
	// - INCOMING_CALL_BARRED: incoming calls barred
	//
	// - CALL_REJECTED: call rejected
	//
	// - ANSWERED: answered
	//
	// - USER_BUSY: user busy
	//
	// - POWERED_OFF: powered off
	//
	// - NO_USER_RESPONSE: no user response
	//
	// - OPERATOR_BLOCK: blocked by the carrier
	//
	// - OTHERS: other statuses
	//
	// - SUSPEND: suspended
	//
	// - CANCEL: canceled by the caller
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
	// 186******
	CalledPhone *string `json:"CalledPhone,omitempty" xml:"CalledPhone,omitempty"`
	// The caller number.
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
	//     "content": "111 Hello, age 222, male. I am the official consultant of *	- Automobile. We have launched a new model **; *	- is now on the market, starting at *	- 10,000 yuan, with 	- units sold in *	- minutes. Would you like to learn more?",
	//
	//     "role": "assistant"
	//
	//   },
	//
	//   {
	//
	//     "content": "<Customer interrupts> Hey, who are you?",
	//
	//     "role": "user"
	//
	//   },
	//
	//   {
	//
	//     "content": "<Customer interrupts> Say that again.",
	//
	//     "role": "user"
	//
	//   },
	//
	//   {
	//
	//     "content": "Hey, I didn\"t catch that.",
	//
	//     "role": "user"
	//
	//   },
	//
	//   {
	//
	//     "content": "What are you saying?",
	//
	//     "role": "user"
	//
	//   },
	//
	//   {
	//
	//     "content": "Hello,",
	//
	//     "role": "assistant"
	//
	//   },
	//
	//   {
	//
	//     "content": "I am the sales service consultant at the *	- Automobile headquarters.",
	//
	//     "role": "assistant"
	//
	//   },
	//
	//   {
	//
	//     "content": "We recently launched a new car, **. Would you like to know if you are interested in this model?",
	//
	//     "role": "assistant"
	//
	//   },
	//
	//   {
	//
	//     "content": "<Customer interrupts> Hey, then who am I?",
	//
	//     "role": "user"
	//
	//   },
	//
	//   {
	//
	//     "content": "What are you talking about?",
	//
	//     "role": "user"
	//
	//   },
	//
	//   {
	//
	//     "content": "Sorry to bother you, Mr. 111.",
	//
	//     "role": "assistant"
	//
	//   },
	//
	//   {
	//
	//     "content": "Have a great day! Goodbye!",
	//
	//     "role": "assistant"
	//
	//   }
	//
	// ]
	ConversationRecord *string `json:"ConversationRecord,omitempty" xml:"ConversationRecord,omitempty"`
	// The duration of the call. The value is 0 if the call is not connected. Unit: seconds.
	//
	// example:
	//
	// 16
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
	// Sample value
	EncryptionType *string `json:"EncryptionType,omitempty" xml:"EncryptionType,omitempty"`
	// The reason for the failure.
	//
	// example:
	//
	// Canceled by the caller
	FailedReason *string `json:"FailedReason,omitempty" xml:"FailedReason,omitempty"`
	// The party that hung up. Valid values:
	//
	// - **0**: user
	//
	// - **1**: chatbot
	//
	// example:
	//
	// User
	HangupDirection *string `json:"HangupDirection,omitempty" xml:"HangupDirection,omitempty"`
	// The primary intent.
	//
	// example:
	//
	// D
	MajorIntent *string `json:"MajorIntent,omitempty" xml:"MajorIntent,omitempty"`
	// The external business transaction ID. You can use a unique ID to associate business data.
	//
	// example:
	//
	// bb3bc32d-54b8-49c4-80d3-61583417d22e
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The list of output tags.
	OutputTags []*QueryConversationDetailInfoResponseBodyDataOutputTags `json:"OutputTags,omitempty" xml:"OutputTags,omitempty" type:"Repeated"`
	// The time when the call was answered. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1754617273000
	PickUpTime *int64 `json:"PickUpTime,omitempty" xml:"PickUpTime,omitempty"`
	// The download URL of the recording file. This field is returned only after the recording file is generated.
	//
	// example:
	//
	// https://********
	RecordingFileDownloadUrl *string `json:"RecordingFileDownloadUrl,omitempty" xml:"RecordingFileDownloadUrl,omitempty"`
	// The time when the call ended. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 98
	ReleaseTime *int64 `json:"ReleaseTime,omitempty" xml:"ReleaseTime,omitempty"`
	// The time when the call started. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 123123123123123
	StartCallTime *int64 `json:"StartCallTime,omitempty" xml:"StartCallTime,omitempty"`
	// The call status code. For more information, see [Call status codes](https://help.aliyun.com/document_detail/112804.html) of Voice Messaging.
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
	// The list of call variables. These are the call variables associated with the call task that you created.
	Variables []*QueryConversationDetailInfoResponseBodyDataVariables `json:"Variables,omitempty" xml:"Variables,omitempty" type:"Repeated"`
}

func (s QueryConversationDetailInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoResponseBodyData) GetCallId() *string {
	return s.CallId
}

func (s *QueryConversationDetailInfoResponseBodyData) GetCallResult() *string {
	return s.CallResult
}

func (s *QueryConversationDetailInfoResponseBodyData) GetCalledPhone() *string {
	return s.CalledPhone
}

func (s *QueryConversationDetailInfoResponseBodyData) GetCallerPhone() *string {
	return s.CallerPhone
}

func (s *QueryConversationDetailInfoResponseBodyData) GetConversationRecord() *string {
	return s.ConversationRecord
}

func (s *QueryConversationDetailInfoResponseBodyData) GetDuration() *int64 {
	return s.Duration
}

func (s *QueryConversationDetailInfoResponseBodyData) GetEncryptionType() *string {
	return s.EncryptionType
}

func (s *QueryConversationDetailInfoResponseBodyData) GetFailedReason() *string {
	return s.FailedReason
}

func (s *QueryConversationDetailInfoResponseBodyData) GetHangupDirection() *string {
	return s.HangupDirection
}

func (s *QueryConversationDetailInfoResponseBodyData) GetMajorIntent() *string {
	return s.MajorIntent
}

func (s *QueryConversationDetailInfoResponseBodyData) GetOutId() *string {
	return s.OutId
}

func (s *QueryConversationDetailInfoResponseBodyData) GetOutputTags() []*QueryConversationDetailInfoResponseBodyDataOutputTags {
	return s.OutputTags
}

func (s *QueryConversationDetailInfoResponseBodyData) GetPickUpTime() *int64 {
	return s.PickUpTime
}

func (s *QueryConversationDetailInfoResponseBodyData) GetRecordingFileDownloadUrl() *string {
	return s.RecordingFileDownloadUrl
}

func (s *QueryConversationDetailInfoResponseBodyData) GetReleaseTime() *int64 {
	return s.ReleaseTime
}

func (s *QueryConversationDetailInfoResponseBodyData) GetStartCallTime() *int64 {
	return s.StartCallTime
}

func (s *QueryConversationDetailInfoResponseBodyData) GetStatusCode() *string {
	return s.StatusCode
}

func (s *QueryConversationDetailInfoResponseBodyData) GetStatusMsg() *string {
	return s.StatusMsg
}

func (s *QueryConversationDetailInfoResponseBodyData) GetVariables() []*QueryConversationDetailInfoResponseBodyDataVariables {
	return s.Variables
}

func (s *QueryConversationDetailInfoResponseBodyData) SetCallId(v string) *QueryConversationDetailInfoResponseBodyData {
	s.CallId = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetCallResult(v string) *QueryConversationDetailInfoResponseBodyData {
	s.CallResult = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetCalledPhone(v string) *QueryConversationDetailInfoResponseBodyData {
	s.CalledPhone = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetCallerPhone(v string) *QueryConversationDetailInfoResponseBodyData {
	s.CallerPhone = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetConversationRecord(v string) *QueryConversationDetailInfoResponseBodyData {
	s.ConversationRecord = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetDuration(v int64) *QueryConversationDetailInfoResponseBodyData {
	s.Duration = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetEncryptionType(v string) *QueryConversationDetailInfoResponseBodyData {
	s.EncryptionType = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetFailedReason(v string) *QueryConversationDetailInfoResponseBodyData {
	s.FailedReason = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetHangupDirection(v string) *QueryConversationDetailInfoResponseBodyData {
	s.HangupDirection = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetMajorIntent(v string) *QueryConversationDetailInfoResponseBodyData {
	s.MajorIntent = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetOutId(v string) *QueryConversationDetailInfoResponseBodyData {
	s.OutId = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetOutputTags(v []*QueryConversationDetailInfoResponseBodyDataOutputTags) *QueryConversationDetailInfoResponseBodyData {
	s.OutputTags = v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetPickUpTime(v int64) *QueryConversationDetailInfoResponseBodyData {
	s.PickUpTime = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetRecordingFileDownloadUrl(v string) *QueryConversationDetailInfoResponseBodyData {
	s.RecordingFileDownloadUrl = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetReleaseTime(v int64) *QueryConversationDetailInfoResponseBodyData {
	s.ReleaseTime = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetStartCallTime(v int64) *QueryConversationDetailInfoResponseBodyData {
	s.StartCallTime = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetStatusCode(v string) *QueryConversationDetailInfoResponseBodyData {
	s.StatusCode = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetStatusMsg(v string) *QueryConversationDetailInfoResponseBodyData {
	s.StatusMsg = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) SetVariables(v []*QueryConversationDetailInfoResponseBodyDataVariables) *QueryConversationDetailInfoResponseBodyData {
	s.Variables = v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyData) Validate() error {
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

type QueryConversationDetailInfoResponseBodyDataOutputTags struct {
	// The ID of the tag.
	//
	// example:
	//
	// 9ca2*****************************
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The description of the tag.
	//
	// example:
	//
	// Evaluate the customer\"s interest in the car model and likelihood of purchase
	OutputTagDescription *string `json:"OutputTagDescription,omitempty" xml:"OutputTagDescription,omitempty"`
	// The name of the tag.
	//
	// example:
	//
	// Customer intent level
	OutputTagName *string `json:"OutputTagName,omitempty" xml:"OutputTagName,omitempty"`
	// The value of the tag.
	//
	// example:
	//
	// ["High (very positive, high probability of conversion)"]
	OutputTagValue *string `json:"OutputTagValue,omitempty" xml:"OutputTagValue,omitempty"`
}

func (s QueryConversationDetailInfoResponseBodyDataOutputTags) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoResponseBodyDataOutputTags) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) GetId() *string {
	return s.Id
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) GetOutputTagDescription() *string {
	return s.OutputTagDescription
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) GetOutputTagName() *string {
	return s.OutputTagName
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) GetOutputTagValue() *string {
	return s.OutputTagValue
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) SetId(v string) *QueryConversationDetailInfoResponseBodyDataOutputTags {
	s.Id = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) SetOutputTagDescription(v string) *QueryConversationDetailInfoResponseBodyDataOutputTags {
	s.OutputTagDescription = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) SetOutputTagName(v string) *QueryConversationDetailInfoResponseBodyDataOutputTags {
	s.OutputTagName = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) SetOutputTagValue(v string) *QueryConversationDetailInfoResponseBodyDataOutputTags {
	s.OutputTagValue = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataOutputTags) Validate() error {
	return dara.Validate(s)
}

type QueryConversationDetailInfoResponseBodyDataVariables struct {
	// The ID of the variable.
	//
	// example:
	//
	// 22
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The key of the variable.
	//
	// example:
	//
	// name
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The name of the variable.
	//
	// example:
	//
	// Name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether the variable is required. Valid values:
	//
	// - true: yes
	//
	// - false: no
	//
	// example:
	//
	// false
	Required *bool `json:"Required,omitempty" xml:"Required,omitempty"`
	// The source of the variable.
	//
	// example:
	//
	// Sample value
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The value of the variable.
	//
	// example:
	//
	// John Doe
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s QueryConversationDetailInfoResponseBodyDataVariables) String() string {
	return dara.Prettify(s)
}

func (s QueryConversationDetailInfoResponseBodyDataVariables) GoString() string {
	return s.String()
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) GetId() *string {
	return s.Id
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) GetKey() *string {
	return s.Key
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) GetName() *string {
	return s.Name
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) GetRequired() *bool {
	return s.Required
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) GetSource() *string {
	return s.Source
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) GetValue() *string {
	return s.Value
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) SetId(v string) *QueryConversationDetailInfoResponseBodyDataVariables {
	s.Id = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) SetKey(v string) *QueryConversationDetailInfoResponseBodyDataVariables {
	s.Key = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) SetName(v string) *QueryConversationDetailInfoResponseBodyDataVariables {
	s.Name = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) SetRequired(v bool) *QueryConversationDetailInfoResponseBodyDataVariables {
	s.Required = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) SetSource(v string) *QueryConversationDetailInfoResponseBodyDataVariables {
	s.Source = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) SetValue(v string) *QueryConversationDetailInfoResponseBodyDataVariables {
	s.Value = &v
	return s
}

func (s *QueryConversationDetailInfoResponseBodyDataVariables) Validate() error {
	return dara.Validate(s)
}
