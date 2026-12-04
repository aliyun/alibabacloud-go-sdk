// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPageQueryProjectUserInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *PageQueryProjectUserInfoResponseBodyData) *PageQueryProjectUserInfoResponseBody
	GetData() *PageQueryProjectUserInfoResponseBodyData
	SetErrorCode(v string) *PageQueryProjectUserInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *PageQueryProjectUserInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *PageQueryProjectUserInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *PageQueryProjectUserInfoResponseBody
	GetRequestId() *string
}

type PageQueryProjectUserInfoResponseBody struct {
	// The project members and pagination information returned based on the filter conditions.
	Data *PageQueryProjectUserInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The HTTP status code returned for an error response. The example indicates a parameter validation failure.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use the request ID to query logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s PageQueryProjectUserInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PageQueryProjectUserInfoResponseBody) GoString() string {
	return s.String()
}

func (s *PageQueryProjectUserInfoResponseBody) GetData() *PageQueryProjectUserInfoResponseBodyData {
	return s.Data
}

func (s *PageQueryProjectUserInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *PageQueryProjectUserInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *PageQueryProjectUserInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *PageQueryProjectUserInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PageQueryProjectUserInfoResponseBody) SetData(v *PageQueryProjectUserInfoResponseBodyData) *PageQueryProjectUserInfoResponseBody {
	s.Data = v
	return s
}

func (s *PageQueryProjectUserInfoResponseBody) SetErrorCode(v string) *PageQueryProjectUserInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBody) SetErrorMsg(v string) *PageQueryProjectUserInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBody) SetHttpCode(v int32) *PageQueryProjectUserInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBody) SetRequestId(v string) *PageQueryProjectUserInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PageQueryProjectUserInfoResponseBodyData struct {
	// The page number of the current query.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page requested.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The list of members on the current page.
	ProjectUserInfoList []*PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList `json:"projectUserInfoList,omitempty" xml:"projectUserInfoList,omitempty" type:"Repeated"`
	// The total number of members that meet the filter conditions.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s PageQueryProjectUserInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s PageQueryProjectUserInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *PageQueryProjectUserInfoResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *PageQueryProjectUserInfoResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *PageQueryProjectUserInfoResponseBodyData) GetProjectUserInfoList() []*PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList {
	return s.ProjectUserInfoList
}

func (s *PageQueryProjectUserInfoResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *PageQueryProjectUserInfoResponseBodyData) SetPageNumber(v int64) *PageQueryProjectUserInfoResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyData) SetPageSize(v int64) *PageQueryProjectUserInfoResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyData) SetProjectUserInfoList(v []*PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) *PageQueryProjectUserInfoResponseBodyData {
	s.ProjectUserInfoList = v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyData) SetTotalCount(v int64) *PageQueryProjectUserInfoResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyData) Validate() error {
	if s.ProjectUserInfoList != nil {
		for _, item := range s.ProjectUserInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList struct {
	// The account type. sub indicates a RAM user, customer indicates an Alibaba Cloud account, and AssumedRoleUser indicates a temporary role identity.
	//
	// example:
	//
	// sub
	AccountType *string `json:"accountType,omitempty" xml:"accountType,omitempty"`
	// The display name in the user profile. This field may not be returned if the profile is unavailable.
	//
	// example:
	//
	// Sample user
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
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
	// The project security level returned in the current list. If not set, 0 is returned.
	//
	// example:
	//
	// 0
	SecurityLevel *int32 `json:"securityLevel,omitempty" xml:"securityLevel,omitempty"`
}

func (s PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) String() string {
	return dara.Prettify(s)
}

func (s PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) GoString() string {
	return s.String()
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) GetAccountType() *string {
	return s.AccountType
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) GetDisplayName() *string {
	return s.DisplayName
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) GetId() *string {
	return s.Id
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) GetName() *string {
	return s.Name
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) GetSecurityLevel() *int32 {
	return s.SecurityLevel
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) SetAccountType(v string) *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList {
	s.AccountType = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) SetDisplayName(v string) *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList {
	s.DisplayName = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) SetId(v string) *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList {
	s.Id = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) SetName(v string) *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList {
	s.Name = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) SetSecurityLevel(v int32) *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList {
	s.SecurityLevel = &v
	return s
}

func (s *PageQueryProjectUserInfoResponseBodyDataProjectUserInfoList) Validate() error {
	return dara.Validate(s)
}
