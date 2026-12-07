// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBindAccountLessLoginUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListBindAccountLessLoginUserResponseBody
	GetCode() *string
	SetData(v []*ListBindAccountLessLoginUserResponseBodyData) *ListBindAccountLessLoginUserResponseBody
	GetData() []*ListBindAccountLessLoginUserResponseBodyData
	SetHttpStatusCode(v int32) *ListBindAccountLessLoginUserResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListBindAccountLessLoginUserResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListBindAccountLessLoginUserResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListBindAccountLessLoginUserResponseBody
	GetSuccess() *bool
}

type ListBindAccountLessLoginUserResponseBody struct {
	// The status code that indicates the business processing result. You can use this code along with the error message for troubleshooting when a call fails.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The list of users with password-free logon.
	Data []*ListBindAccountLessLoginUserResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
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
	// The ID of the request.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. Valid values: true: Successful. false: Failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListBindAccountLessLoginUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListBindAccountLessLoginUserResponseBody) GoString() string {
	return s.String()
}

func (s *ListBindAccountLessLoginUserResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListBindAccountLessLoginUserResponseBody) GetData() []*ListBindAccountLessLoginUserResponseBodyData {
	return s.Data
}

func (s *ListBindAccountLessLoginUserResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListBindAccountLessLoginUserResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListBindAccountLessLoginUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListBindAccountLessLoginUserResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListBindAccountLessLoginUserResponseBody) SetCode(v string) *ListBindAccountLessLoginUserResponseBody {
	s.Code = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBody) SetData(v []*ListBindAccountLessLoginUserResponseBodyData) *ListBindAccountLessLoginUserResponseBody {
	s.Data = v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBody) SetHttpStatusCode(v int32) *ListBindAccountLessLoginUserResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBody) SetMessage(v string) *ListBindAccountLessLoginUserResponseBody {
	s.Message = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBody) SetRequestId(v string) *ListBindAccountLessLoginUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBody) SetSuccess(v bool) *ListBindAccountLessLoginUserResponseBody {
	s.Success = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBody) Validate() error {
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

type ListBindAccountLessLoginUserResponseBodyData struct {
	// The number of terminals with password-free logon.
	//
	// example:
	//
	// 2
	BindCount *int32 `json:"BindCount,omitempty" xml:"BindCount,omitempty"`
	// The list of terminals restricted for logon.
	Clients []*ListBindAccountLessLoginUserResponseBodyDataClients `json:"Clients,omitempty" xml:"Clients,omitempty" type:"Repeated"`
	// The convenience account.
	//
	// example:
	//
	// user-001
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// Indicates whether the terminal is bound for password-free logon.
	IsBindDevice *bool `json:"IsBindDevice,omitempty" xml:"IsBindDevice,omitempty"`
	// The user type. Valid values: SIMPLE, AD.
	//
	// example:
	//
	// SIMPLE
	UserType *string `json:"UserType,omitempty" xml:"UserType,omitempty"`
}

func (s ListBindAccountLessLoginUserResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListBindAccountLessLoginUserResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListBindAccountLessLoginUserResponseBodyData) GetBindCount() *int32 {
	return s.BindCount
}

func (s *ListBindAccountLessLoginUserResponseBodyData) GetClients() []*ListBindAccountLessLoginUserResponseBodyDataClients {
	return s.Clients
}

func (s *ListBindAccountLessLoginUserResponseBodyData) GetEndUserId() *string {
	return s.EndUserId
}

func (s *ListBindAccountLessLoginUserResponseBodyData) GetIsBindDevice() *bool {
	return s.IsBindDevice
}

func (s *ListBindAccountLessLoginUserResponseBodyData) GetUserType() *string {
	return s.UserType
}

func (s *ListBindAccountLessLoginUserResponseBodyData) SetBindCount(v int32) *ListBindAccountLessLoginUserResponseBodyData {
	s.BindCount = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBodyData) SetClients(v []*ListBindAccountLessLoginUserResponseBodyDataClients) *ListBindAccountLessLoginUserResponseBodyData {
	s.Clients = v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBodyData) SetEndUserId(v string) *ListBindAccountLessLoginUserResponseBodyData {
	s.EndUserId = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBodyData) SetIsBindDevice(v bool) *ListBindAccountLessLoginUserResponseBodyData {
	s.IsBindDevice = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBodyData) SetUserType(v string) *ListBindAccountLessLoginUserResponseBodyData {
	s.UserType = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBodyData) Validate() error {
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

type ListBindAccountLessLoginUserResponseBodyDataClients struct {
	// The terminal type. Valid values: 1: Zero client. 2: Soft client.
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

func (s ListBindAccountLessLoginUserResponseBodyDataClients) String() string {
	return dara.Prettify(s)
}

func (s ListBindAccountLessLoginUserResponseBodyDataClients) GoString() string {
	return s.String()
}

func (s *ListBindAccountLessLoginUserResponseBodyDataClients) GetClientType() *int32 {
	return s.ClientType
}

func (s *ListBindAccountLessLoginUserResponseBodyDataClients) GetSerialNumber() *string {
	return s.SerialNumber
}

func (s *ListBindAccountLessLoginUserResponseBodyDataClients) GetUuid() *string {
	return s.Uuid
}

func (s *ListBindAccountLessLoginUserResponseBodyDataClients) SetClientType(v int32) *ListBindAccountLessLoginUserResponseBodyDataClients {
	s.ClientType = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBodyDataClients) SetSerialNumber(v string) *ListBindAccountLessLoginUserResponseBodyDataClients {
	s.SerialNumber = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBodyDataClients) SetUuid(v string) *ListBindAccountLessLoginUserResponseBodyDataClients {
	s.Uuid = &v
	return s
}

func (s *ListBindAccountLessLoginUserResponseBodyDataClients) Validate() error {
	return dara.Validate(s)
}
