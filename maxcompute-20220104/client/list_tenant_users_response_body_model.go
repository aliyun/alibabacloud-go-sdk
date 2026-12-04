// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTenantUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListTenantUsersResponseBodyData) *ListTenantUsersResponseBody
	GetData() *ListTenantUsersResponseBodyData
	SetRequestId(v string) *ListTenantUsersResponseBody
	GetRequestId() *string
}

type ListTenantUsersResponseBody struct {
	// The list of tenant users.
	Data *ListTenantUsersResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListTenantUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTenantUsersResponseBody) GoString() string {
	return s.String()
}

func (s *ListTenantUsersResponseBody) GetData() *ListTenantUsersResponseBodyData {
	return s.Data
}

func (s *ListTenantUsersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTenantUsersResponseBody) SetData(v *ListTenantUsersResponseBodyData) *ListTenantUsersResponseBody {
	s.Data = v
	return s
}

func (s *ListTenantUsersResponseBody) SetRequestId(v string) *ListTenantUsersResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTenantUsersResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTenantUsersResponseBodyData struct {
	// The users and roles in the tenant.
	Users []*ListTenantUsersResponseBodyDataUsers `json:"users,omitempty" xml:"users,omitempty" type:"Repeated"`
}

func (s ListTenantUsersResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTenantUsersResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTenantUsersResponseBodyData) GetUsers() []*ListTenantUsersResponseBodyDataUsers {
	return s.Users
}

func (s *ListTenantUsersResponseBodyData) SetUsers(v []*ListTenantUsersResponseBodyDataUsers) *ListTenantUsersResponseBodyData {
	s.Users = v
	return s
}

func (s *ListTenantUsersResponseBodyData) Validate() error {
	if s.Users != nil {
		for _, item := range s.Users {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTenantUsersResponseBodyDataUsers struct {
	// The account ID of the user.
	//
	// example:
	//
	// 1234567890123457
	AccountId *string `json:"accountId,omitempty" xml:"accountId,omitempty"`
	// The full account name used in MaxCompute.
	//
	// example:
	//
	// RAM$example-owner@example.com:analyst
	AccountName *string `json:"accountName,omitempty" xml:"accountName,omitempty"`
	// The account type, which is determined by the prefix before the first dollar sign in the account name.
	//
	// example:
	//
	// RAM
	AccountType *string `json:"accountType,omitempty" xml:"accountType,omitempty"`
	// The display name of the user in the console.
	//
	// example:
	//
	// analyst
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The list of tenant role names granted to the user.
	Roles []*string `json:"roles,omitempty" xml:"roles,omitempty" type:"Repeated"`
	// The MaxCompute tenant ID.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListTenantUsersResponseBodyDataUsers) String() string {
	return dara.Prettify(s)
}

func (s ListTenantUsersResponseBodyDataUsers) GoString() string {
	return s.String()
}

func (s *ListTenantUsersResponseBodyDataUsers) GetAccountId() *string {
	return s.AccountId
}

func (s *ListTenantUsersResponseBodyDataUsers) GetAccountName() *string {
	return s.AccountName
}

func (s *ListTenantUsersResponseBodyDataUsers) GetAccountType() *string {
	return s.AccountType
}

func (s *ListTenantUsersResponseBodyDataUsers) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListTenantUsersResponseBodyDataUsers) GetRoles() []*string {
	return s.Roles
}

func (s *ListTenantUsersResponseBodyDataUsers) GetTenantId() *string {
	return s.TenantId
}

func (s *ListTenantUsersResponseBodyDataUsers) SetAccountId(v string) *ListTenantUsersResponseBodyDataUsers {
	s.AccountId = &v
	return s
}

func (s *ListTenantUsersResponseBodyDataUsers) SetAccountName(v string) *ListTenantUsersResponseBodyDataUsers {
	s.AccountName = &v
	return s
}

func (s *ListTenantUsersResponseBodyDataUsers) SetAccountType(v string) *ListTenantUsersResponseBodyDataUsers {
	s.AccountType = &v
	return s
}

func (s *ListTenantUsersResponseBodyDataUsers) SetDisplayName(v string) *ListTenantUsersResponseBodyDataUsers {
	s.DisplayName = &v
	return s
}

func (s *ListTenantUsersResponseBodyDataUsers) SetRoles(v []*string) *ListTenantUsersResponseBodyDataUsers {
	s.Roles = v
	return s
}

func (s *ListTenantUsersResponseBodyDataUsers) SetTenantId(v string) *ListTenantUsersResponseBodyDataUsers {
	s.TenantId = &v
	return s
}

func (s *ListTenantUsersResponseBodyDataUsers) Validate() error {
	return dara.Validate(s)
}
