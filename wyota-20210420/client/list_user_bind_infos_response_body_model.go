// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserBindInfosResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListUserBindInfosResponseBody
	GetCode() *string
	SetData(v []*ListUserBindInfosResponseBodyData) *ListUserBindInfosResponseBody
	GetData() []*ListUserBindInfosResponseBodyData
	SetHttpStatusCode(v int32) *ListUserBindInfosResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListUserBindInfosResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListUserBindInfosResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListUserBindInfosResponseBody
	GetSuccess() *bool
}

type ListUserBindInfosResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message for troubleshooting.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The list of restricted logon client information for users.
	Data []*ListUserBindInfosResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID used to locate the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. Valid values:
	//
	// - true: The call was successful.
	//
	// - false: The call failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListUserBindInfosResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUserBindInfosResponseBody) GoString() string {
	return s.String()
}

func (s *ListUserBindInfosResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListUserBindInfosResponseBody) GetData() []*ListUserBindInfosResponseBodyData {
	return s.Data
}

func (s *ListUserBindInfosResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListUserBindInfosResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListUserBindInfosResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListUserBindInfosResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListUserBindInfosResponseBody) SetCode(v string) *ListUserBindInfosResponseBody {
	s.Code = &v
	return s
}

func (s *ListUserBindInfosResponseBody) SetData(v []*ListUserBindInfosResponseBodyData) *ListUserBindInfosResponseBody {
	s.Data = v
	return s
}

func (s *ListUserBindInfosResponseBody) SetHttpStatusCode(v int32) *ListUserBindInfosResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListUserBindInfosResponseBody) SetMessage(v string) *ListUserBindInfosResponseBody {
	s.Message = &v
	return s
}

func (s *ListUserBindInfosResponseBody) SetRequestId(v string) *ListUserBindInfosResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListUserBindInfosResponseBody) SetSuccess(v bool) *ListUserBindInfosResponseBody {
	s.Success = &v
	return s
}

func (s *ListUserBindInfosResponseBody) Validate() error {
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

type ListUserBindInfosResponseBodyData struct {
	// The Active Directory (AD) domain.
	//
	// example:
	//
	// ad.example.com
	AdDomain *string `json:"AdDomain,omitempty" xml:"AdDomain,omitempty"`
	// The number of restricted logon clients.
	//
	// example:
	//
	// 2
	BindCount *int32 `json:"BindCount,omitempty" xml:"BindCount,omitempty"`
	// The list of restricted logon clients.
	Clients []*ListUserBindInfosResponseBodyDataClients `json:"Clients,omitempty" xml:"Clients,omitempty" type:"Repeated"`
	// directoryId
	//
	// example:
	//
	// d-83k2example
	DirectoryId *string `json:"DirectoryId,omitempty" xml:"DirectoryId,omitempty"`
	// The convenience account.
	//
	// example:
	//
	// user-001
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The user type. Valid values: SIMPLE and AD.
	//
	// example:
	//
	// SIMPLE
	UserType *string `json:"UserType,omitempty" xml:"UserType,omitempty"`
}

func (s ListUserBindInfosResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListUserBindInfosResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListUserBindInfosResponseBodyData) GetAdDomain() *string {
	return s.AdDomain
}

func (s *ListUserBindInfosResponseBodyData) GetBindCount() *int32 {
	return s.BindCount
}

func (s *ListUserBindInfosResponseBodyData) GetClients() []*ListUserBindInfosResponseBodyDataClients {
	return s.Clients
}

func (s *ListUserBindInfosResponseBodyData) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *ListUserBindInfosResponseBodyData) GetEndUserId() *string {
	return s.EndUserId
}

func (s *ListUserBindInfosResponseBodyData) GetUserType() *string {
	return s.UserType
}

func (s *ListUserBindInfosResponseBodyData) SetAdDomain(v string) *ListUserBindInfosResponseBodyData {
	s.AdDomain = &v
	return s
}

func (s *ListUserBindInfosResponseBodyData) SetBindCount(v int32) *ListUserBindInfosResponseBodyData {
	s.BindCount = &v
	return s
}

func (s *ListUserBindInfosResponseBodyData) SetClients(v []*ListUserBindInfosResponseBodyDataClients) *ListUserBindInfosResponseBodyData {
	s.Clients = v
	return s
}

func (s *ListUserBindInfosResponseBodyData) SetDirectoryId(v string) *ListUserBindInfosResponseBodyData {
	s.DirectoryId = &v
	return s
}

func (s *ListUserBindInfosResponseBodyData) SetEndUserId(v string) *ListUserBindInfosResponseBodyData {
	s.EndUserId = &v
	return s
}

func (s *ListUserBindInfosResponseBodyData) SetUserType(v string) *ListUserBindInfosResponseBodyData {
	s.UserType = &v
	return s
}

func (s *ListUserBindInfosResponseBodyData) Validate() error {
	if s.Clients != nil {
		for _, item := range s.Clients {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListUserBindInfosResponseBodyDataClients struct {
	// The client type. Valid values:
	//
	// - 1: Zero client.
	//
	// - 2: Software client.
	//
	// example:
	//
	// 1
	ClientType *int32 `json:"ClientType,omitempty" xml:"ClientType,omitempty"`
	// The serial number.
	//
	// example:
	//
	// ODN49YQCPQYC****
	SerialNumber *string `json:"SerialNumber,omitempty" xml:"SerialNumber,omitempty"`
	// uuid
	//
	// example:
	//
	// 04873D3898B51A7DF2455C1E1DC9****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ListUserBindInfosResponseBodyDataClients) String() string {
	return dara.Prettify(s)
}

func (s ListUserBindInfosResponseBodyDataClients) GoString() string {
	return s.String()
}

func (s *ListUserBindInfosResponseBodyDataClients) GetClientType() *int32 {
	return s.ClientType
}

func (s *ListUserBindInfosResponseBodyDataClients) GetSerialNumber() *string {
	return s.SerialNumber
}

func (s *ListUserBindInfosResponseBodyDataClients) GetUuid() *string {
	return s.Uuid
}

func (s *ListUserBindInfosResponseBodyDataClients) SetClientType(v int32) *ListUserBindInfosResponseBodyDataClients {
	s.ClientType = &v
	return s
}

func (s *ListUserBindInfosResponseBodyDataClients) SetSerialNumber(v string) *ListUserBindInfosResponseBodyDataClients {
	s.SerialNumber = &v
	return s
}

func (s *ListUserBindInfosResponseBodyDataClients) SetUuid(v string) *ListUserBindInfosResponseBodyDataClients {
	s.Uuid = &v
	return s
}

func (s *ListUserBindInfosResponseBodyDataClients) Validate() error {
	return dara.Validate(s)
}
