// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVisitDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *VisitDetailResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *VisitDetailResponseBody
	GetCode() *string
	SetData(v *VisitDetailResponseBodyData) *VisitDetailResponseBody
	GetData() *VisitDetailResponseBodyData
	SetHttpStatusCode(v int32) *VisitDetailResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *VisitDetailResponseBody
	GetMessage() *string
	SetMsg(v string) *VisitDetailResponseBody
	GetMsg() *string
	SetRequestId(v string) *VisitDetailResponseBody
	GetRequestId() *string
}

type VisitDetailResponseBody struct {
	// The details of the access denial. This parameter is returned by the POP API when the RAM user does not have the required permissions.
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
	// {}
	Data *VisitDetailResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code returned by the POP API.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The prompt message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The prompt message. This parameter is the same as Message.
	//
	// example:
	//
	// success
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 56379CD4-4405-56CD-B6F7-3ED9C60E8E1D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s VisitDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s VisitDetailResponseBody) GoString() string {
	return s.String()
}

func (s *VisitDetailResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *VisitDetailResponseBody) GetCode() *string {
	return s.Code
}

func (s *VisitDetailResponseBody) GetData() *VisitDetailResponseBodyData {
	return s.Data
}

func (s *VisitDetailResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *VisitDetailResponseBody) GetMessage() *string {
	return s.Message
}

func (s *VisitDetailResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *VisitDetailResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *VisitDetailResponseBody) SetAccessDeniedDetail(v string) *VisitDetailResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *VisitDetailResponseBody) SetCode(v string) *VisitDetailResponseBody {
	s.Code = &v
	return s
}

func (s *VisitDetailResponseBody) SetData(v *VisitDetailResponseBodyData) *VisitDetailResponseBody {
	s.Data = v
	return s
}

func (s *VisitDetailResponseBody) SetHttpStatusCode(v int32) *VisitDetailResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *VisitDetailResponseBody) SetMessage(v string) *VisitDetailResponseBody {
	s.Message = &v
	return s
}

func (s *VisitDetailResponseBody) SetMsg(v string) *VisitDetailResponseBody {
	s.Msg = &v
	return s
}

func (s *VisitDetailResponseBody) SetRequestId(v string) *VisitDetailResponseBody {
	s.RequestId = &v
	return s
}

func (s *VisitDetailResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type VisitDetailResponseBodyData struct {
	// The check-in time.
	//
	// example:
	//
	// 2026-11-01 10:00:01
	CheckInTime *string `json:"CheckInTime,omitempty" xml:"CheckInTime,omitempty"`
	// The RAM UID of the visitor.
	//
	// example:
	//
	// 1210309446492139
	CreatorId *int64 `json:"CreatorId,omitempty" xml:"CreatorId,omitempty"`
	// The name of the visitor.
	//
	// example:
	//
	// Zhang San
	CreatorName *string `json:"CreatorName,omitempty" xml:"CreatorName,omitempty"`
	// The account of the customer.
	//
	// example:
	//
	// test_123
	CustomerAccount *string `json:"CustomerAccount,omitempty" xml:"CustomerAccount,omitempty"`
	// The name of the customer.
	//
	// example:
	//
	// XXXX Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The UID of the customer.
	//
	// example:
	//
	// 1271202085096245
	CustomerUid *int64 `json:"CustomerUid,omitempty" xml:"CustomerUid,omitempty"`
	// The list of visit notes. This list is retrieved from the Devata visit basic service and is empty if the query fails.
	NoteList []*VisitDetailResponseBodyDataNoteList `json:"NoteList,omitempty" xml:"NoteList,omitempty" type:"Repeated"`
	// The UID of the primary account of the partner to which the customer belongs.
	//
	// example:
	//
	// 1112332432
	PartnerUid *int64 `json:"PartnerUid,omitempty" xml:"PartnerUid,omitempty"`
	// The status of the visit note. Valid values:
	//
	// - 2: Pending recording.
	//
	// - 3: Recorded.
	//
	// example:
	//
	// 3
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The address of the visit.
	//
	// example:
	//
	// XXXX, Chaoyang District, Beijing
	VisitAddress *string `json:"VisitAddress,omitempty" xml:"VisitAddress,omitempty"`
	// The date of the visit.
	//
	// example:
	//
	// 2026-11-01
	VisitDate *string `json:"VisitDate,omitempty" xml:"VisitDate,omitempty"`
	// The visit ID.
	//
	// example:
	//
	// 1234
	VisitId *int64 `json:"VisitId,omitempty" xml:"VisitId,omitempty"`
	// The title of the visit.
	//
	// example:
	//
	// Routine visit
	VisitTitle *string `json:"VisitTitle,omitempty" xml:"VisitTitle,omitempty"`
}

func (s VisitDetailResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s VisitDetailResponseBodyData) GoString() string {
	return s.String()
}

func (s *VisitDetailResponseBodyData) GetCheckInTime() *string {
	return s.CheckInTime
}

func (s *VisitDetailResponseBodyData) GetCreatorId() *int64 {
	return s.CreatorId
}

func (s *VisitDetailResponseBodyData) GetCreatorName() *string {
	return s.CreatorName
}

func (s *VisitDetailResponseBodyData) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *VisitDetailResponseBodyData) GetCustomerName() *string {
	return s.CustomerName
}

func (s *VisitDetailResponseBodyData) GetCustomerUid() *int64 {
	return s.CustomerUid
}

func (s *VisitDetailResponseBodyData) GetNoteList() []*VisitDetailResponseBodyDataNoteList {
	return s.NoteList
}

func (s *VisitDetailResponseBodyData) GetPartnerUid() *int64 {
	return s.PartnerUid
}

func (s *VisitDetailResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *VisitDetailResponseBodyData) GetVisitAddress() *string {
	return s.VisitAddress
}

func (s *VisitDetailResponseBodyData) GetVisitDate() *string {
	return s.VisitDate
}

func (s *VisitDetailResponseBodyData) GetVisitId() *int64 {
	return s.VisitId
}

func (s *VisitDetailResponseBodyData) GetVisitTitle() *string {
	return s.VisitTitle
}

func (s *VisitDetailResponseBodyData) SetCheckInTime(v string) *VisitDetailResponseBodyData {
	s.CheckInTime = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetCreatorId(v int64) *VisitDetailResponseBodyData {
	s.CreatorId = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetCreatorName(v string) *VisitDetailResponseBodyData {
	s.CreatorName = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetCustomerAccount(v string) *VisitDetailResponseBodyData {
	s.CustomerAccount = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetCustomerName(v string) *VisitDetailResponseBodyData {
	s.CustomerName = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetCustomerUid(v int64) *VisitDetailResponseBodyData {
	s.CustomerUid = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetNoteList(v []*VisitDetailResponseBodyDataNoteList) *VisitDetailResponseBodyData {
	s.NoteList = v
	return s
}

func (s *VisitDetailResponseBodyData) SetPartnerUid(v int64) *VisitDetailResponseBodyData {
	s.PartnerUid = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetStatus(v int32) *VisitDetailResponseBodyData {
	s.Status = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetVisitAddress(v string) *VisitDetailResponseBodyData {
	s.VisitAddress = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetVisitDate(v string) *VisitDetailResponseBodyData {
	s.VisitDate = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetVisitId(v int64) *VisitDetailResponseBodyData {
	s.VisitId = &v
	return s
}

func (s *VisitDetailResponseBodyData) SetVisitTitle(v string) *VisitDetailResponseBodyData {
	s.VisitTitle = &v
	return s
}

func (s *VisitDetailResponseBodyData) Validate() error {
	if s.NoteList != nil {
		for _, item := range s.NoteList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type VisitDetailResponseBodyDataNoteList struct {
	// The business progress.
	//
	// example:
	//
	// None
	BizProgress *string `json:"BizProgress,omitempty" xml:"BizProgress,omitempty"`
	// The contact.
	//
	// example:
	//
	// Zhang San
	Contacts *string `json:"Contacts,omitempty" xml:"Contacts,omitempty"`
	// The ID of the note.
	//
	// example:
	//
	// 4211963
	NoteId *string `json:"NoteId,omitempty" xml:"NoteId,omitempty"`
	// The time when the note was created.
	//
	// example:
	//
	// 2026-11-01 11:00:01
	NoteTime *string `json:"NoteTime,omitempty" xml:"NoteTime,omitempty"`
	// The phone number.
	//
	// example:
	//
	// 18518886666
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
	// The plan for the next step.
	//
	// example:
	//
	// Conduct a POC test
	PushPlan *string `json:"PushPlan,omitempty" xml:"PushPlan,omitempty"`
}

func (s VisitDetailResponseBodyDataNoteList) String() string {
	return dara.Prettify(s)
}

func (s VisitDetailResponseBodyDataNoteList) GoString() string {
	return s.String()
}

func (s *VisitDetailResponseBodyDataNoteList) GetBizProgress() *string {
	return s.BizProgress
}

func (s *VisitDetailResponseBodyDataNoteList) GetContacts() *string {
	return s.Contacts
}

func (s *VisitDetailResponseBodyDataNoteList) GetNoteId() *string {
	return s.NoteId
}

func (s *VisitDetailResponseBodyDataNoteList) GetNoteTime() *string {
	return s.NoteTime
}

func (s *VisitDetailResponseBodyDataNoteList) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *VisitDetailResponseBodyDataNoteList) GetPushPlan() *string {
	return s.PushPlan
}

func (s *VisitDetailResponseBodyDataNoteList) SetBizProgress(v string) *VisitDetailResponseBodyDataNoteList {
	s.BizProgress = &v
	return s
}

func (s *VisitDetailResponseBodyDataNoteList) SetContacts(v string) *VisitDetailResponseBodyDataNoteList {
	s.Contacts = &v
	return s
}

func (s *VisitDetailResponseBodyDataNoteList) SetNoteId(v string) *VisitDetailResponseBodyDataNoteList {
	s.NoteId = &v
	return s
}

func (s *VisitDetailResponseBodyDataNoteList) SetNoteTime(v string) *VisitDetailResponseBodyDataNoteList {
	s.NoteTime = &v
	return s
}

func (s *VisitDetailResponseBodyDataNoteList) SetPhoneNumber(v string) *VisitDetailResponseBodyDataNoteList {
	s.PhoneNumber = &v
	return s
}

func (s *VisitDetailResponseBodyDataNoteList) SetPushPlan(v string) *VisitDetailResponseBodyDataNoteList {
	s.PushPlan = &v
	return s
}

func (s *VisitDetailResponseBodyDataNoteList) Validate() error {
	return dara.Validate(s)
}
