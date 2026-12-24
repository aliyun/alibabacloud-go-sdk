// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserInvitationCodesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListUserInvitationCodesResponseBody
	GetCode() *string
	SetCurrentPage(v int32) *ListUserInvitationCodesResponseBody
	GetCurrentPage() *int32
	SetData(v []*ListUserInvitationCodesResponseBodyData) *ListUserInvitationCodesResponseBody
	GetData() []*ListUserInvitationCodesResponseBodyData
	SetHttpStatusCode(v int32) *ListUserInvitationCodesResponseBody
	GetHttpStatusCode() *int32
	SetIsVip(v int32) *ListUserInvitationCodesResponseBody
	GetIsVip() *int32
	SetMessage(v string) *ListUserInvitationCodesResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListUserInvitationCodesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListUserInvitationCodesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *ListUserInvitationCodesResponseBody
	GetTotalCount() *int32
}

type ListUserInvitationCodesResponseBody struct {
	// The business error code. This field can be empty if the query is successful.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The current page number. Pages start from 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The matched invitation code records on the current page, returned in descending order of record ID.
	Data []*ListUserInvitationCodesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// A reserved field in the paginated response. This value is not set in this operation. Use Status, Expired, and Uuid to determine the invitation code status.
	//
	// example:
	//
	// 0
	IsVip *int32 `json:"IsVip,omitempty" xml:"IsVip,omitempty"`
	// The business error message. This field can be empty if the query is successful.
	//
	// example:
	//
	// Parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request, which can be used to locate call logs.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the query is successful. true indicates success. false indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of records that meet the filter conditions.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListUserInvitationCodesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUserInvitationCodesResponseBody) GoString() string {
	return s.String()
}

func (s *ListUserInvitationCodesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListUserInvitationCodesResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListUserInvitationCodesResponseBody) GetData() []*ListUserInvitationCodesResponseBodyData {
	return s.Data
}

func (s *ListUserInvitationCodesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListUserInvitationCodesResponseBody) GetIsVip() *int32 {
	return s.IsVip
}

func (s *ListUserInvitationCodesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListUserInvitationCodesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListUserInvitationCodesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListUserInvitationCodesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListUserInvitationCodesResponseBody) SetCode(v string) *ListUserInvitationCodesResponseBody {
	s.Code = &v
	return s
}

func (s *ListUserInvitationCodesResponseBody) SetCurrentPage(v int32) *ListUserInvitationCodesResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *ListUserInvitationCodesResponseBody) SetData(v []*ListUserInvitationCodesResponseBodyData) *ListUserInvitationCodesResponseBody {
	s.Data = v
	return s
}

func (s *ListUserInvitationCodesResponseBody) SetHttpStatusCode(v int32) *ListUserInvitationCodesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListUserInvitationCodesResponseBody) SetIsVip(v int32) *ListUserInvitationCodesResponseBody {
	s.IsVip = &v
	return s
}

func (s *ListUserInvitationCodesResponseBody) SetMessage(v string) *ListUserInvitationCodesResponseBody {
	s.Message = &v
	return s
}

func (s *ListUserInvitationCodesResponseBody) SetRequestId(v string) *ListUserInvitationCodesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListUserInvitationCodesResponseBody) SetSuccess(v bool) *ListUserInvitationCodesResponseBody {
	s.Success = &v
	return s
}

func (s *ListUserInvitationCodesResponseBody) SetTotalCount(v int32) *ListUserInvitationCodesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListUserInvitationCodesResponseBody) Validate() error {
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

type ListUserInvitationCodesResponseBodyData struct {
	// The enterprise AD domain name. This field is empty for convenience accounts.
	//
	// example:
	//
	// corp.example.com
	AdDomain *string `json:"AdDomain,omitempty" xml:"AdDomain,omitempty"`
	// The time when the binding of the code is completed, including the time zone offset. This field is empty if the binding is not completed.
	//
	// example:
	//
	// 2026-10-15T08:05:00.000+00:00
	BindTime *string `json:"BindTime,omitempty" xml:"BindTime,omitempty"`
	// The user logon name corresponding to the code.
	//
	// example:
	//
	// user-001
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The expiration time of the invitation code, including the time zone offset. This field is empty if the code is permanently valid.
	//
	// example:
	//
	// 2026-10-16T08:00:00.000+00:00
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The expiration flag determined by the server. true indicates that the code has expired. false indicates that the code has not expired or is permanently valid. To determine the binding result, you must also read Status.
	//
	// example:
	//
	// false
	Expired *bool `json:"Expired,omitempty" xml:"Expired,omitempty"`
	// The creation time of the invitation code, including the time zone offset.
	//
	// example:
	//
	// 2026-10-15T08:00:00.000+00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The user-specific eight-digit management invitation code, which may contain leading zeros.
	//
	// example:
	//
	// 01234567
	InvitationCode *string `json:"InvitationCode,omitempty" xml:"InvitationCode,omitempty"`
	// The client platform of the terminal. This field can be empty if platform information is not obtained.
	//
	// example:
	//
	// Windows
	Platform *string `json:"Platform,omitempty" xml:"Platform,omitempty"`
	// The usage status of the invitation code. USED indicates that the binding is completed. ACTIVE indicates that the binding is not completed. If the status is ACTIVE and Uuid has a value, it indicates that the device has occupied the code.
	//
	// example:
	//
	// USED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the terminal group corresponding to the code.
	//
	// example:
	//
	// tg-example
	TerminalGroupId *string `json:"TerminalGroupId,omitempty" xml:"TerminalGroupId,omitempty"`
	// The name of the terminal group. This field can be empty if group information is not obtained.
	//
	// example:
	//
	// R&D terminal
	TerminalGroupName *string `json:"TerminalGroupName,omitempty" xml:"TerminalGroupName,omitempty"`
	// The display name of the user. If the user has a different nickname, both the logon name and the nickname are returned. This field can be empty if user details are not obtained.
	//
	// example:
	//
	// user-001 (Xiaoyun)
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
	// The account type. Valid values: SIMPLE (convenience account) and AD (enterprise AD domain account).
	//
	// example:
	//
	// AD
	UserType *string `json:"UserType,omitempty" xml:"UserType,omitempty"`
	// The UUID of the terminal that occupies or has redeemed the code. An empty value indicates that no device currently occupies the code. If a value is present, check Status to determine whether the binding is completed.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000002
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
	// The validity period of the invitation code, in minutes. A value of -1 indicates that the code is permanently valid.
	//
	// example:
	//
	// 1440
	ValidityMinutes *int32 `json:"ValidityMinutes,omitempty" xml:"ValidityMinutes,omitempty"`
}

func (s ListUserInvitationCodesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListUserInvitationCodesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListUserInvitationCodesResponseBodyData) GetAdDomain() *string {
	return s.AdDomain
}

func (s *ListUserInvitationCodesResponseBodyData) GetBindTime() *string {
	return s.BindTime
}

func (s *ListUserInvitationCodesResponseBodyData) GetEndUserId() *string {
	return s.EndUserId
}

func (s *ListUserInvitationCodesResponseBodyData) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *ListUserInvitationCodesResponseBodyData) GetExpired() *bool {
	return s.Expired
}

func (s *ListUserInvitationCodesResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListUserInvitationCodesResponseBodyData) GetInvitationCode() *string {
	return s.InvitationCode
}

func (s *ListUserInvitationCodesResponseBodyData) GetPlatform() *string {
	return s.Platform
}

func (s *ListUserInvitationCodesResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *ListUserInvitationCodesResponseBodyData) GetTerminalGroupId() *string {
	return s.TerminalGroupId
}

func (s *ListUserInvitationCodesResponseBodyData) GetTerminalGroupName() *string {
	return s.TerminalGroupName
}

func (s *ListUserInvitationCodesResponseBodyData) GetUserName() *string {
	return s.UserName
}

func (s *ListUserInvitationCodesResponseBodyData) GetUserType() *string {
	return s.UserType
}

func (s *ListUserInvitationCodesResponseBodyData) GetUuid() *string {
	return s.Uuid
}

func (s *ListUserInvitationCodesResponseBodyData) GetValidityMinutes() *int32 {
	return s.ValidityMinutes
}

func (s *ListUserInvitationCodesResponseBodyData) SetAdDomain(v string) *ListUserInvitationCodesResponseBodyData {
	s.AdDomain = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetBindTime(v string) *ListUserInvitationCodesResponseBodyData {
	s.BindTime = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetEndUserId(v string) *ListUserInvitationCodesResponseBodyData {
	s.EndUserId = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetExpireTime(v string) *ListUserInvitationCodesResponseBodyData {
	s.ExpireTime = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetExpired(v bool) *ListUserInvitationCodesResponseBodyData {
	s.Expired = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetGmtCreate(v string) *ListUserInvitationCodesResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetInvitationCode(v string) *ListUserInvitationCodesResponseBodyData {
	s.InvitationCode = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetPlatform(v string) *ListUserInvitationCodesResponseBodyData {
	s.Platform = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetStatus(v string) *ListUserInvitationCodesResponseBodyData {
	s.Status = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetTerminalGroupId(v string) *ListUserInvitationCodesResponseBodyData {
	s.TerminalGroupId = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetTerminalGroupName(v string) *ListUserInvitationCodesResponseBodyData {
	s.TerminalGroupName = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetUserName(v string) *ListUserInvitationCodesResponseBodyData {
	s.UserName = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetUserType(v string) *ListUserInvitationCodesResponseBodyData {
	s.UserType = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetUuid(v string) *ListUserInvitationCodesResponseBodyData {
	s.Uuid = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) SetValidityMinutes(v int32) *ListUserInvitationCodesResponseBodyData {
	s.ValidityMinutes = &v
	return s
}

func (s *ListUserInvitationCodesResponseBodyData) Validate() error {
	return dara.Validate(s)
}
