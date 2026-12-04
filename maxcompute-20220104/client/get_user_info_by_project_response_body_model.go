// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserInfoByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetUserInfoByProjectResponseBodyData) *GetUserInfoByProjectResponseBody
	GetData() *GetUserInfoByProjectResponseBodyData
	SetErrorCode(v string) *GetUserInfoByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetUserInfoByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetUserInfoByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetUserInfoByProjectResponseBody
	GetRequestId() *string
}

type GetUserInfoByProjectResponseBody struct {
	// The information about the specified project member.
	Data *GetUserInfoByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The HTTP status code returned for an error response. The example value indicates a parameter validation failure.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use this ID to query request logs and locate exceptions.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetUserInfoByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetUserInfoByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetUserInfoByProjectResponseBody) GetData() *GetUserInfoByProjectResponseBodyData {
	return s.Data
}

func (s *GetUserInfoByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetUserInfoByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetUserInfoByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetUserInfoByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetUserInfoByProjectResponseBody) SetData(v *GetUserInfoByProjectResponseBodyData) *GetUserInfoByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetUserInfoByProjectResponseBody) SetErrorCode(v string) *GetUserInfoByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetUserInfoByProjectResponseBody) SetErrorMsg(v string) *GetUserInfoByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetUserInfoByProjectResponseBody) SetHttpCode(v int32) *GetUserInfoByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetUserInfoByProjectResponseBody) SetRequestId(v string) *GetUserInfoByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetUserInfoByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetUserInfoByProjectResponseBodyData struct {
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
	// The security level of the project member.
	//
	// example:
	//
	// 0
	SecurityLevel *int32 `json:"securityLevel,omitempty" xml:"securityLevel,omitempty"`
}

func (s GetUserInfoByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetUserInfoByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetUserInfoByProjectResponseBodyData) GetId() *string {
	return s.Id
}

func (s *GetUserInfoByProjectResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetUserInfoByProjectResponseBodyData) GetSecurityLevel() *int32 {
	return s.SecurityLevel
}

func (s *GetUserInfoByProjectResponseBodyData) SetId(v string) *GetUserInfoByProjectResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetUserInfoByProjectResponseBodyData) SetName(v string) *GetUserInfoByProjectResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetUserInfoByProjectResponseBodyData) SetSecurityLevel(v int32) *GetUserInfoByProjectResponseBodyData {
	s.SecurityLevel = &v
	return s
}

func (s *GetUserInfoByProjectResponseBodyData) Validate() error {
	return dara.Validate(s)
}
