// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVisitListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *VisitListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *VisitListResponseBody
	GetCode() *string
	SetData(v []*VisitListResponseBodyData) *VisitListResponseBody
	GetData() []*VisitListResponseBodyData
	SetHttpStatusCode(v int32) *VisitListResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *VisitListResponseBody
	GetMessage() *string
	SetMsg(v string) *VisitListResponseBody
	GetMsg() *string
	SetPageNo(v int32) *VisitListResponseBody
	GetPageNo() *int32
	SetPageSize(v int32) *VisitListResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *VisitListResponseBody
	GetRequestId() *string
	SetTotal(v int32) *VisitListResponseBody
	GetTotal() *int32
}

type VisitListResponseBody struct {
	// The details of the access denial. This parameter is returned when the RAM user does not have the required permissions.
	//
	// example:
	//
	// {}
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
	Data []*VisitListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code returned by the API.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The prompt message. This parameter is the same as Message.
	//
	// example:
	//
	// SUCCESS
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The page size.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// RequestId
	//
	// example:
	//
	// 01A017C1-5A89-56EB-B652-E7FA2EF6164A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 10
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s VisitListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s VisitListResponseBody) GoString() string {
	return s.String()
}

func (s *VisitListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *VisitListResponseBody) GetCode() *string {
	return s.Code
}

func (s *VisitListResponseBody) GetData() []*VisitListResponseBodyData {
	return s.Data
}

func (s *VisitListResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *VisitListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *VisitListResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *VisitListResponseBody) GetPageNo() *int32 {
	return s.PageNo
}

func (s *VisitListResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *VisitListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *VisitListResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *VisitListResponseBody) SetAccessDeniedDetail(v string) *VisitListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *VisitListResponseBody) SetCode(v string) *VisitListResponseBody {
	s.Code = &v
	return s
}

func (s *VisitListResponseBody) SetData(v []*VisitListResponseBodyData) *VisitListResponseBody {
	s.Data = v
	return s
}

func (s *VisitListResponseBody) SetHttpStatusCode(v int32) *VisitListResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *VisitListResponseBody) SetMessage(v string) *VisitListResponseBody {
	s.Message = &v
	return s
}

func (s *VisitListResponseBody) SetMsg(v string) *VisitListResponseBody {
	s.Msg = &v
	return s
}

func (s *VisitListResponseBody) SetPageNo(v int32) *VisitListResponseBody {
	s.PageNo = &v
	return s
}

func (s *VisitListResponseBody) SetPageSize(v int32) *VisitListResponseBody {
	s.PageSize = &v
	return s
}

func (s *VisitListResponseBody) SetRequestId(v string) *VisitListResponseBody {
	s.RequestId = &v
	return s
}

func (s *VisitListResponseBody) SetTotal(v int32) *VisitListResponseBody {
	s.Total = &v
	return s
}

func (s *VisitListResponseBody) Validate() error {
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

type VisitListResponseBodyData struct {
	// The check-in time.
	//
	// example:
	//
	// 2026-01-01 10:00:00
	CheckInTime *string `json:"CheckInTime,omitempty" xml:"CheckInTime,omitempty"`
	// The RAM UID of the visitor.
	//
	// example:
	//
	// 234332212221
	CreatorId *int64 `json:"CreatorId,omitempty" xml:"CreatorId,omitempty"`
	// The name of the visitor.
	//
	// example:
	//
	// Zhang San
	CreatorName *string `json:"CreatorName,omitempty" xml:"CreatorName,omitempty"`
	// The customer account.
	//
	// example:
	//
	// test_123
	CustomerAccount *string `json:"CustomerAccount,omitempty" xml:"CustomerAccount,omitempty"`
	// The customer name.
	//
	// example:
	//
	// XXXX Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The customer UID.
	//
	// example:
	//
	// 1271202085096245
	CustomerUid *int64 `json:"CustomerUid,omitempty" xml:"CustomerUid,omitempty"`
	// The ID of the note associated with this visit.
	//
	// example:
	//
	// 12345
	EvolveId *int64 `json:"EvolveId,omitempty" xml:"EvolveId,omitempty"`
	// The time when the note is recorded.
	//
	// example:
	//
	// 2026-01-01 10:00:00
	EvolveTime *string `json:"EvolveTime,omitempty" xml:"EvolveTime,omitempty"`
	// The partner UID.
	//
	// example:
	//
	// 1112332432
	PartnerUid *int64 `json:"PartnerUid,omitempty" xml:"PartnerUid,omitempty"`
	// The status of the visit note.
	//
	// - 2: No note recorded.
	//
	// - 3: Note recorded.
	//
	// example:
	//
	// 3
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The visit address.
	//
	// example:
	//
	// XXX, Chaoyang District, Beijing
	VisitAddress *string `json:"VisitAddress,omitempty" xml:"VisitAddress,omitempty"`
	// The visit date.
	//
	// example:
	//
	// 2026-01-01
	VisitDate *string `json:"VisitDate,omitempty" xml:"VisitDate,omitempty"`
	// The visit ID.
	//
	// example:
	//
	// 1234
	VisitId *int64 `json:"VisitId,omitempty" xml:"VisitId,omitempty"`
	// The visit title.
	//
	// example:
	//
	// Routine visit
	VisitTitle *string `json:"VisitTitle,omitempty" xml:"VisitTitle,omitempty"`
	// The visit scenario.
	//
	// example:
	//
	// 1
	VisitType *int32 `json:"VisitType,omitempty" xml:"VisitType,omitempty"`
}

func (s VisitListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s VisitListResponseBodyData) GoString() string {
	return s.String()
}

func (s *VisitListResponseBodyData) GetCheckInTime() *string {
	return s.CheckInTime
}

func (s *VisitListResponseBodyData) GetCreatorId() *int64 {
	return s.CreatorId
}

func (s *VisitListResponseBodyData) GetCreatorName() *string {
	return s.CreatorName
}

func (s *VisitListResponseBodyData) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *VisitListResponseBodyData) GetCustomerName() *string {
	return s.CustomerName
}

func (s *VisitListResponseBodyData) GetCustomerUid() *int64 {
	return s.CustomerUid
}

func (s *VisitListResponseBodyData) GetEvolveId() *int64 {
	return s.EvolveId
}

func (s *VisitListResponseBodyData) GetEvolveTime() *string {
	return s.EvolveTime
}

func (s *VisitListResponseBodyData) GetPartnerUid() *int64 {
	return s.PartnerUid
}

func (s *VisitListResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *VisitListResponseBodyData) GetVisitAddress() *string {
	return s.VisitAddress
}

func (s *VisitListResponseBodyData) GetVisitDate() *string {
	return s.VisitDate
}

func (s *VisitListResponseBodyData) GetVisitId() *int64 {
	return s.VisitId
}

func (s *VisitListResponseBodyData) GetVisitTitle() *string {
	return s.VisitTitle
}

func (s *VisitListResponseBodyData) GetVisitType() *int32 {
	return s.VisitType
}

func (s *VisitListResponseBodyData) SetCheckInTime(v string) *VisitListResponseBodyData {
	s.CheckInTime = &v
	return s
}

func (s *VisitListResponseBodyData) SetCreatorId(v int64) *VisitListResponseBodyData {
	s.CreatorId = &v
	return s
}

func (s *VisitListResponseBodyData) SetCreatorName(v string) *VisitListResponseBodyData {
	s.CreatorName = &v
	return s
}

func (s *VisitListResponseBodyData) SetCustomerAccount(v string) *VisitListResponseBodyData {
	s.CustomerAccount = &v
	return s
}

func (s *VisitListResponseBodyData) SetCustomerName(v string) *VisitListResponseBodyData {
	s.CustomerName = &v
	return s
}

func (s *VisitListResponseBodyData) SetCustomerUid(v int64) *VisitListResponseBodyData {
	s.CustomerUid = &v
	return s
}

func (s *VisitListResponseBodyData) SetEvolveId(v int64) *VisitListResponseBodyData {
	s.EvolveId = &v
	return s
}

func (s *VisitListResponseBodyData) SetEvolveTime(v string) *VisitListResponseBodyData {
	s.EvolveTime = &v
	return s
}

func (s *VisitListResponseBodyData) SetPartnerUid(v int64) *VisitListResponseBodyData {
	s.PartnerUid = &v
	return s
}

func (s *VisitListResponseBodyData) SetStatus(v int32) *VisitListResponseBodyData {
	s.Status = &v
	return s
}

func (s *VisitListResponseBodyData) SetVisitAddress(v string) *VisitListResponseBodyData {
	s.VisitAddress = &v
	return s
}

func (s *VisitListResponseBodyData) SetVisitDate(v string) *VisitListResponseBodyData {
	s.VisitDate = &v
	return s
}

func (s *VisitListResponseBodyData) SetVisitId(v int64) *VisitListResponseBodyData {
	s.VisitId = &v
	return s
}

func (s *VisitListResponseBodyData) SetVisitTitle(v string) *VisitListResponseBodyData {
	s.VisitTitle = &v
	return s
}

func (s *VisitListResponseBodyData) SetVisitType(v int32) *VisitListResponseBodyData {
	s.VisitType = &v
	return s
}

func (s *VisitListResponseBodyData) Validate() error {
	return dara.Validate(s)
}
