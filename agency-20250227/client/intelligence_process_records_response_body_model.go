// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceProcessRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *IntelligenceProcessRecordsResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *IntelligenceProcessRecordsResponseBody
	GetCode() *string
	SetData(v []*IntelligenceProcessRecordsResponseBodyData) *IntelligenceProcessRecordsResponseBody
	GetData() []*IntelligenceProcessRecordsResponseBodyData
	SetHttpStatusCode(v int32) *IntelligenceProcessRecordsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *IntelligenceProcessRecordsResponseBody
	GetMessage() *string
	SetMsg(v string) *IntelligenceProcessRecordsResponseBody
	GetMsg() *string
	SetRequestId(v string) *IntelligenceProcessRecordsResponseBody
	GetRequestId() *string
}

type IntelligenceProcessRecordsResponseBody struct {
	// The detailed access denial information returned when the RAM user lacks permissions.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code.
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
	Data []*IntelligenceProcessRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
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
	// SUCCESS
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	Msg     *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 019F449A-85D2-5943-B7E1-B963D236BC09
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s IntelligenceProcessRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceProcessRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *IntelligenceProcessRecordsResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *IntelligenceProcessRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *IntelligenceProcessRecordsResponseBody) GetData() []*IntelligenceProcessRecordsResponseBodyData {
	return s.Data
}

func (s *IntelligenceProcessRecordsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *IntelligenceProcessRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *IntelligenceProcessRecordsResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *IntelligenceProcessRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *IntelligenceProcessRecordsResponseBody) SetAccessDeniedDetail(v string) *IntelligenceProcessRecordsResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBody) SetCode(v string) *IntelligenceProcessRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBody) SetData(v []*IntelligenceProcessRecordsResponseBodyData) *IntelligenceProcessRecordsResponseBody {
	s.Data = v
	return s
}

func (s *IntelligenceProcessRecordsResponseBody) SetHttpStatusCode(v int32) *IntelligenceProcessRecordsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBody) SetMessage(v string) *IntelligenceProcessRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBody) SetMsg(v string) *IntelligenceProcessRecordsResponseBody {
	s.Msg = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBody) SetRequestId(v string) *IntelligenceProcessRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBody) Validate() error {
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

type IntelligenceProcessRecordsResponseBodyData struct {
	// The outbound call summary.
	//
	// example:
	//
	// {"Conversation script":"Opening greeting, stating partner identity, and ending with an apology","Customer interest":{"Interest":"None","Explicitly rejected":"No"},"Cloud resource status":"Not mentioned","Contact information":{"Provided":"No","Contact information":"None"},"Next action":{"Mentioned":"No","Follow-up measures":"None"}}
	CallSummary *string `json:"CallSummary,omitempty" xml:"CallSummary,omitempty"`
	// The feedback information.
	//
	// example:
	//
	// Interested. The customer has placed an order
	FeedbackInfo *string `json:"FeedbackInfo,omitempty" xml:"FeedbackInfo,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-05-07 10:27:46
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The reason for no interest.
	NoIntentionReason *string `json:"NoIntentionReason,omitempty" xml:"NoIntentionReason,omitempty"`
	// The operator.
	//
	// - If the operation is performed by the Alibaba Cloud account, the value is the UID of the Alibaba Cloud account.
	//
	// - If the operation is performed by an employee account, the value is the UID of the employee account.
	//
	// example:
	//
	// 1928456199615678
	OperatorEmpId *string `json:"OperatorEmpId,omitempty" xml:"OperatorEmpId,omitempty"`
	// The name of the operator.
	//
	// - If the operation is performed by the Alibaba Cloud account, the value is the logon name of the Alibaba Cloud account.
	//
	// - If the operation is performed by an employee account, the value is the logon name of the employee account.
	//
	// example:
	//
	// finance@cathay-ins.com.cn
	OperatorName *string `json:"OperatorName,omitempty" xml:"OperatorName,omitempty"`
	// The record type. Valid values:
	//
	// - create: Creation.
	//
	// - update: Update.
	//
	// example:
	//
	// create
	RecordType *string `json:"RecordType,omitempty" xml:"RecordType,omitempty"`
	// The status after the change.
	//
	// example:
	//
	// 2
	StatusAfter *int32 `json:"StatusAfter,omitempty" xml:"StatusAfter,omitempty"`
	// The status before the change.
	//
	// example:
	//
	// 1
	StatusBefore *int32 `json:"StatusBefore,omitempty" xml:"StatusBefore,omitempty"`
}

func (s IntelligenceProcessRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceProcessRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetCallSummary() *string {
	return s.CallSummary
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetFeedbackInfo() *string {
	return s.FeedbackInfo
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetNoIntentionReason() *string {
	return s.NoIntentionReason
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetOperatorEmpId() *string {
	return s.OperatorEmpId
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetOperatorName() *string {
	return s.OperatorName
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetRecordType() *string {
	return s.RecordType
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetStatusAfter() *int32 {
	return s.StatusAfter
}

func (s *IntelligenceProcessRecordsResponseBodyData) GetStatusBefore() *int32 {
	return s.StatusBefore
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetCallSummary(v string) *IntelligenceProcessRecordsResponseBodyData {
	s.CallSummary = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetFeedbackInfo(v string) *IntelligenceProcessRecordsResponseBodyData {
	s.FeedbackInfo = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetGmtCreate(v string) *IntelligenceProcessRecordsResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetNoIntentionReason(v string) *IntelligenceProcessRecordsResponseBodyData {
	s.NoIntentionReason = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetOperatorEmpId(v string) *IntelligenceProcessRecordsResponseBodyData {
	s.OperatorEmpId = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetOperatorName(v string) *IntelligenceProcessRecordsResponseBodyData {
	s.OperatorName = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetRecordType(v string) *IntelligenceProcessRecordsResponseBodyData {
	s.RecordType = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetStatusAfter(v int32) *IntelligenceProcessRecordsResponseBodyData {
	s.StatusAfter = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) SetStatusBefore(v int32) *IntelligenceProcessRecordsResponseBodyData {
	s.StatusBefore = &v
	return s
}

func (s *IntelligenceProcessRecordsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
