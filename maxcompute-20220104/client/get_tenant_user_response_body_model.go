// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetTenantUserResponseBodyData) *GetTenantUserResponseBody
	GetData() *GetTenantUserResponseBodyData
	SetErrorCode(v string) *GetTenantUserResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetTenantUserResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetTenantUserResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetTenantUserResponseBody
	GetRequestId() *string
}

type GetTenantUserResponseBody struct {
	// The business data of the queried tenant user.
	Data *GetTenantUserResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request, which can be used to troubleshoot issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetTenantUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTenantUserResponseBody) GoString() string {
	return s.String()
}

func (s *GetTenantUserResponseBody) GetData() *GetTenantUserResponseBodyData {
	return s.Data
}

func (s *GetTenantUserResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetTenantUserResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetTenantUserResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetTenantUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTenantUserResponseBody) SetData(v *GetTenantUserResponseBodyData) *GetTenantUserResponseBody {
	s.Data = v
	return s
}

func (s *GetTenantUserResponseBody) SetErrorCode(v string) *GetTenantUserResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetTenantUserResponseBody) SetErrorMsg(v string) *GetTenantUserResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetTenantUserResponseBody) SetHttpCode(v int32) *GetTenantUserResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetTenantUserResponseBody) SetRequestId(v string) *GetTenantUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTenantUserResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTenantUserResponseBodyData struct {
	// The ID of the user account in the MaxCompute tenant.
	//
	// example:
	//
	// 100931896542****
	AccountId *string `json:"accountId,omitempty" xml:"accountId,omitempty"`
	// The account name of the tenant user.
	//
	// example:
	//
	// RAM$example:analytics_reader
	AccountName *string `json:"accountName,omitempty" xml:"accountName,omitempty"`
	// The account type of the tenant user. A value of sub indicates a RAM user.
	//
	// example:
	//
	// sub
	AccountType *string `json:"accountType,omitempty" xml:"accountType,omitempty"`
	// The display name of the tenant user.
	//
	// example:
	//
	// analytics_reader
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The list of role names associated with the tenant user.
	Roles []*string `json:"roles,omitempty" xml:"roles,omitempty" type:"Repeated"`
	// The ID of the MaxCompute tenant to which the user belongs.
	//
	// example:
	//
	// mc-tenant-123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetTenantUserResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTenantUserResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTenantUserResponseBodyData) GetAccountId() *string {
	return s.AccountId
}

func (s *GetTenantUserResponseBodyData) GetAccountName() *string {
	return s.AccountName
}

func (s *GetTenantUserResponseBodyData) GetAccountType() *string {
	return s.AccountType
}

func (s *GetTenantUserResponseBodyData) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetTenantUserResponseBodyData) GetRoles() []*string {
	return s.Roles
}

func (s *GetTenantUserResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *GetTenantUserResponseBodyData) SetAccountId(v string) *GetTenantUserResponseBodyData {
	s.AccountId = &v
	return s
}

func (s *GetTenantUserResponseBodyData) SetAccountName(v string) *GetTenantUserResponseBodyData {
	s.AccountName = &v
	return s
}

func (s *GetTenantUserResponseBodyData) SetAccountType(v string) *GetTenantUserResponseBodyData {
	s.AccountType = &v
	return s
}

func (s *GetTenantUserResponseBodyData) SetDisplayName(v string) *GetTenantUserResponseBodyData {
	s.DisplayName = &v
	return s
}

func (s *GetTenantUserResponseBodyData) SetRoles(v []*string) *GetTenantUserResponseBodyData {
	s.Roles = v
	return s
}

func (s *GetTenantUserResponseBodyData) SetTenantId(v string) *GetTenantUserResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetTenantUserResponseBodyData) Validate() error {
	return dara.Validate(s)
}
