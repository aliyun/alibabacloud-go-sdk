// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsProcessRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *LeadsProcessRecordsResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *LeadsProcessRecordsResponseBody
	GetCode() *string
	SetData(v []*LeadsProcessRecordsResponseBodyData) *LeadsProcessRecordsResponseBody
	GetData() []*LeadsProcessRecordsResponseBodyData
	SetHttpStatusCode(v int32) *LeadsProcessRecordsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *LeadsProcessRecordsResponseBody
	GetMessage() *string
	SetMsg(v string) *LeadsProcessRecordsResponseBody
	GetMsg() *string
	SetRequestId(v string) *LeadsProcessRecordsResponseBody
	GetRequestId() *string
}

type LeadsProcessRecordsResponseBody struct {
	// The details of the access denial when the RAM user does not have the required permissions.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code of the response. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// []
	Data []*LeadsProcessRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	Msg     *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9C14ADFE-DF0A-54D4-8BD5-45D0839246B4
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s LeadsProcessRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s LeadsProcessRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *LeadsProcessRecordsResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *LeadsProcessRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *LeadsProcessRecordsResponseBody) GetData() []*LeadsProcessRecordsResponseBodyData {
	return s.Data
}

func (s *LeadsProcessRecordsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *LeadsProcessRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *LeadsProcessRecordsResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *LeadsProcessRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *LeadsProcessRecordsResponseBody) SetAccessDeniedDetail(v string) *LeadsProcessRecordsResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *LeadsProcessRecordsResponseBody) SetCode(v string) *LeadsProcessRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *LeadsProcessRecordsResponseBody) SetData(v []*LeadsProcessRecordsResponseBodyData) *LeadsProcessRecordsResponseBody {
	s.Data = v
	return s
}

func (s *LeadsProcessRecordsResponseBody) SetHttpStatusCode(v int32) *LeadsProcessRecordsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *LeadsProcessRecordsResponseBody) SetMessage(v string) *LeadsProcessRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *LeadsProcessRecordsResponseBody) SetMsg(v string) *LeadsProcessRecordsResponseBody {
	s.Msg = &v
	return s
}

func (s *LeadsProcessRecordsResponseBody) SetRequestId(v string) *LeadsProcessRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *LeadsProcessRecordsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type LeadsProcessRecordsResponseBodyData struct {
	// The outbound call summary.
	//
	// example:
	//
	// {"Communication script":"Opening greeting, stating partner identity and ending with an apology","Customer intention":{"Intention":"None","Explicitly refused":"No"},"Cloud resource status":"Not mentioned","Contact information":{"Provided":"No","Contact information":"None"},"Next steps":{"Mentioned":"No","Follow-up measures":"None"}}
	CallSummary *string `json:"CallSummary,omitempty" xml:"CallSummary,omitempty"`
	// The feedback information.
	//
	// example:
	//
	// Contacted the customer and obtained the contact information. The customer scenario is an office scenario. A customer visit will be arranged later
	FeedbackInfo *string `json:"FeedbackInfo,omitempty" xml:"FeedbackInfo,omitempty"`
	// The creation time. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1765937045000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The status after the change.
	//
	// example:
	//
	// 2
	LeadsStatusAfter *int32 `json:"LeadsStatusAfter,omitempty" xml:"LeadsStatusAfter,omitempty"`
	// The status before the change.
	//
	// example:
	//
	// 1
	LeadsStatusBefore *int32 `json:"LeadsStatusBefore,omitempty" xml:"LeadsStatusBefore,omitempty"`
	// The reason for no intention. This field is filled when the status is 3. Valid values:
	//
	// - refuse: The customer explicitly refused to be contacted.
	//
	// - competitor: The customer is already using a competitor\"s product.
	//
	// - closed: The customer\"s business is closed.
	//
	// - unreachable: The customer is unreachable.
	//
	// - other: Other reasons.
	//
	// example:
	//
	// refuse
	NoIntentionReason *string `json:"NoIntentionReason,omitempty" xml:"NoIntentionReason,omitempty"`
	// The name of the operator.
	//
	// - If the operation is performed by the Alibaba Cloud account, the value is the UID of the Alibaba Cloud account.
	//
	// - If the operation is performed by a RAM user, the value is the UID of the RAM user.
	//
	// example:
	//
	// finance@cathay-ins.com.cn
	OperatorName *string `json:"OperatorName,omitempty" xml:"OperatorName,omitempty"`
	// The record type. Valid values:
	//
	// - create: The lead is created.
	//
	// - change: The status is changed.
	//
	// - update: The feedback information is updated.
	//
	// example:
	//
	// create
	RecordType *string `json:"RecordType,omitempty" xml:"RecordType,omitempty"`
}

func (s LeadsProcessRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s LeadsProcessRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *LeadsProcessRecordsResponseBodyData) GetCallSummary() *string {
	return s.CallSummary
}

func (s *LeadsProcessRecordsResponseBodyData) GetFeedbackInfo() *string {
	return s.FeedbackInfo
}

func (s *LeadsProcessRecordsResponseBodyData) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *LeadsProcessRecordsResponseBodyData) GetLeadsStatusAfter() *int32 {
	return s.LeadsStatusAfter
}

func (s *LeadsProcessRecordsResponseBodyData) GetLeadsStatusBefore() *int32 {
	return s.LeadsStatusBefore
}

func (s *LeadsProcessRecordsResponseBodyData) GetNoIntentionReason() *string {
	return s.NoIntentionReason
}

func (s *LeadsProcessRecordsResponseBodyData) GetOperatorName() *string {
	return s.OperatorName
}

func (s *LeadsProcessRecordsResponseBodyData) GetRecordType() *string {
	return s.RecordType
}

func (s *LeadsProcessRecordsResponseBodyData) SetCallSummary(v string) *LeadsProcessRecordsResponseBodyData {
	s.CallSummary = &v
	return s
}

func (s *LeadsProcessRecordsResponseBodyData) SetFeedbackInfo(v string) *LeadsProcessRecordsResponseBodyData {
	s.FeedbackInfo = &v
	return s
}

func (s *LeadsProcessRecordsResponseBodyData) SetGmtCreate(v int64) *LeadsProcessRecordsResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *LeadsProcessRecordsResponseBodyData) SetLeadsStatusAfter(v int32) *LeadsProcessRecordsResponseBodyData {
	s.LeadsStatusAfter = &v
	return s
}

func (s *LeadsProcessRecordsResponseBodyData) SetLeadsStatusBefore(v int32) *LeadsProcessRecordsResponseBodyData {
	s.LeadsStatusBefore = &v
	return s
}

func (s *LeadsProcessRecordsResponseBodyData) SetNoIntentionReason(v string) *LeadsProcessRecordsResponseBodyData {
	s.NoIntentionReason = &v
	return s
}

func (s *LeadsProcessRecordsResponseBodyData) SetOperatorName(v string) *LeadsProcessRecordsResponseBodyData {
	s.OperatorName = &v
	return s
}

func (s *LeadsProcessRecordsResponseBodyData) SetRecordType(v string) *LeadsProcessRecordsResponseBodyData {
	s.RecordType = &v
	return s
}

func (s *LeadsProcessRecordsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
