// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUsersInfoByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *ListUsersInfoByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListUsersInfoByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListUsersInfoByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListUsersInfoByProjectResponseBody
	GetRequestId() *string
	SetUserInfo(v []*ListUsersInfoByProjectResponseBodyUserInfo) *ListUsersInfoByProjectResponseBody
	GetUserInfo() []*ListUsersInfoByProjectResponseBodyUserInfo
}

type ListUsersInfoByProjectResponseBody struct {
	// The error code returned when the call fails.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// projectName cannot be empty
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code returned for an error response, such as a parameter validation failure.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of project members.
	UserInfo []*ListUsersInfoByProjectResponseBodyUserInfo `json:"userInfo,omitempty" xml:"userInfo,omitempty" type:"Repeated"`
}

func (s ListUsersInfoByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUsersInfoByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *ListUsersInfoByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListUsersInfoByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListUsersInfoByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListUsersInfoByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListUsersInfoByProjectResponseBody) GetUserInfo() []*ListUsersInfoByProjectResponseBodyUserInfo {
	return s.UserInfo
}

func (s *ListUsersInfoByProjectResponseBody) SetErrorCode(v string) *ListUsersInfoByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListUsersInfoByProjectResponseBody) SetErrorMsg(v string) *ListUsersInfoByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListUsersInfoByProjectResponseBody) SetHttpCode(v int32) *ListUsersInfoByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListUsersInfoByProjectResponseBody) SetRequestId(v string) *ListUsersInfoByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListUsersInfoByProjectResponseBody) SetUserInfo(v []*ListUsersInfoByProjectResponseBodyUserInfo) *ListUsersInfoByProjectResponseBody {
	s.UserInfo = v
	return s
}

func (s *ListUsersInfoByProjectResponseBody) Validate() error {
	if s.UserInfo != nil {
		for _, item := range s.UserInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListUsersInfoByProjectResponseBodyUserInfo struct {
	// The user ID of the project member.
	//
	// example:
	//
	// 1234567890123456
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the user in the project.
	//
	// example:
	//
	// RAM$example_account:example_user
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListUsersInfoByProjectResponseBodyUserInfo) String() string {
	return dara.Prettify(s)
}

func (s ListUsersInfoByProjectResponseBodyUserInfo) GoString() string {
	return s.String()
}

func (s *ListUsersInfoByProjectResponseBodyUserInfo) GetId() *string {
	return s.Id
}

func (s *ListUsersInfoByProjectResponseBodyUserInfo) GetName() *string {
	return s.Name
}

func (s *ListUsersInfoByProjectResponseBodyUserInfo) SetId(v string) *ListUsersInfoByProjectResponseBodyUserInfo {
	s.Id = &v
	return s
}

func (s *ListUsersInfoByProjectResponseBodyUserInfo) SetName(v string) *ListUsersInfoByProjectResponseBodyUserInfo {
	s.Name = &v
	return s
}

func (s *ListUsersInfoByProjectResponseBodyUserInfo) Validate() error {
	return dara.Validate(s)
}
