// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerInvitationListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetCustomerInvitationListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *GetCustomerInvitationListResponseBody
	GetCode() *string
	SetData(v []*GetCustomerInvitationListResponseBodyData) *GetCustomerInvitationListResponseBody
	GetData() []*GetCustomerInvitationListResponseBodyData
	SetHttpStatusCode(v int32) *GetCustomerInvitationListResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetCustomerInvitationListResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetCustomerInvitationListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetCustomerInvitationListResponseBody
	GetSuccess() *bool
}

type GetCustomerInvitationListResponseBody struct {
	// The details of the RAM permission denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The result code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The list of invitation records.
	Data []*GetCustomerInvitationListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code. This parameter is returned when permission verification fails.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 2103a30617045934095083027d88c5
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetCustomerInvitationListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerInvitationListResponseBody) GoString() string {
	return s.String()
}

func (s *GetCustomerInvitationListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetCustomerInvitationListResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetCustomerInvitationListResponseBody) GetData() []*GetCustomerInvitationListResponseBodyData {
	return s.Data
}

func (s *GetCustomerInvitationListResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetCustomerInvitationListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetCustomerInvitationListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCustomerInvitationListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetCustomerInvitationListResponseBody) SetAccessDeniedDetail(v string) *GetCustomerInvitationListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetCustomerInvitationListResponseBody) SetCode(v string) *GetCustomerInvitationListResponseBody {
	s.Code = &v
	return s
}

func (s *GetCustomerInvitationListResponseBody) SetData(v []*GetCustomerInvitationListResponseBodyData) *GetCustomerInvitationListResponseBody {
	s.Data = v
	return s
}

func (s *GetCustomerInvitationListResponseBody) SetHttpStatusCode(v int32) *GetCustomerInvitationListResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetCustomerInvitationListResponseBody) SetMessage(v string) *GetCustomerInvitationListResponseBody {
	s.Message = &v
	return s
}

func (s *GetCustomerInvitationListResponseBody) SetRequestId(v string) *GetCustomerInvitationListResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCustomerInvitationListResponseBody) SetSuccess(v bool) *GetCustomerInvitationListResponseBody {
	s.Success = &v
	return s
}

func (s *GetCustomerInvitationListResponseBody) Validate() error {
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

type GetCustomerInvitationListResponseBodyData struct {
	// The time when the invitation was canceled. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1741008566000
	CancellationTime *int64 `json:"CancellationTime,omitempty" xml:"CancellationTime,omitempty"`
	// The user who canceled the invitation. The value can be the logon name of the Alibaba Cloud account or the name of a RAM user.
	//
	// example:
	//
	// test_123
	CancelledBy *string `json:"CancelledBy,omitempty" xml:"CancelledBy,omitempty"`
	// The transaction mode. Valid values:
	//
	// - 1: Domestic agency.
	//
	// - 2: Domestic payment on behalf.
	//
	// example:
	//
	// 1
	CustomerRebateType *int32 `json:"CustomerRebateType,omitempty" xml:"CustomerRebateType,omitempty"`
	// The invitation email address.
	//
	// example:
	//
	// test****@example.com
	InvitationEmail *string `json:"InvitationEmail,omitempty" xml:"InvitationEmail,omitempty"`
	// The ID of the invitation record.
	//
	// example:
	//
	// 20001
	InvitationId *int64 `json:"InvitationId,omitempty" xml:"InvitationId,omitempty"`
	// The invitation status. Valid values:
	//
	// - 0: Pending registration.
	//
	// - 2: Registered.
	//
	// - 5: Canceled.
	//
	// - 9: Associated.
	//
	// example:
	//
	// 9
	InvitationStatus *int32 `json:"InvitationStatus,omitempty" xml:"InvitationStatus,omitempty"`
	// The nickname.
	//
	// example:
	//
	// Zhang San
	Nickname *string `json:"Nickname,omitempty" xml:"Nickname,omitempty"`
	// The ID of the registration record.
	//
	// example:
	//
	// 10001
	RecordId *int64 `json:"RecordId,omitempty" xml:"RecordId,omitempty"`
}

func (s GetCustomerInvitationListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerInvitationListResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetCustomerInvitationListResponseBodyData) GetCancellationTime() *int64 {
	return s.CancellationTime
}

func (s *GetCustomerInvitationListResponseBodyData) GetCancelledBy() *string {
	return s.CancelledBy
}

func (s *GetCustomerInvitationListResponseBodyData) GetCustomerRebateType() *int32 {
	return s.CustomerRebateType
}

func (s *GetCustomerInvitationListResponseBodyData) GetInvitationEmail() *string {
	return s.InvitationEmail
}

func (s *GetCustomerInvitationListResponseBodyData) GetInvitationId() *int64 {
	return s.InvitationId
}

func (s *GetCustomerInvitationListResponseBodyData) GetInvitationStatus() *int32 {
	return s.InvitationStatus
}

func (s *GetCustomerInvitationListResponseBodyData) GetNickname() *string {
	return s.Nickname
}

func (s *GetCustomerInvitationListResponseBodyData) GetRecordId() *int64 {
	return s.RecordId
}

func (s *GetCustomerInvitationListResponseBodyData) SetCancellationTime(v int64) *GetCustomerInvitationListResponseBodyData {
	s.CancellationTime = &v
	return s
}

func (s *GetCustomerInvitationListResponseBodyData) SetCancelledBy(v string) *GetCustomerInvitationListResponseBodyData {
	s.CancelledBy = &v
	return s
}

func (s *GetCustomerInvitationListResponseBodyData) SetCustomerRebateType(v int32) *GetCustomerInvitationListResponseBodyData {
	s.CustomerRebateType = &v
	return s
}

func (s *GetCustomerInvitationListResponseBodyData) SetInvitationEmail(v string) *GetCustomerInvitationListResponseBodyData {
	s.InvitationEmail = &v
	return s
}

func (s *GetCustomerInvitationListResponseBodyData) SetInvitationId(v int64) *GetCustomerInvitationListResponseBodyData {
	s.InvitationId = &v
	return s
}

func (s *GetCustomerInvitationListResponseBodyData) SetInvitationStatus(v int32) *GetCustomerInvitationListResponseBodyData {
	s.InvitationStatus = &v
	return s
}

func (s *GetCustomerInvitationListResponseBodyData) SetNickname(v string) *GetCustomerInvitationListResponseBodyData {
	s.Nickname = &v
	return s
}

func (s *GetCustomerInvitationListResponseBodyData) SetRecordId(v int64) *GetCustomerInvitationListResponseBodyData {
	s.RecordId = &v
	return s
}

func (s *GetCustomerInvitationListResponseBodyData) Validate() error {
	return dara.Validate(s)
}
