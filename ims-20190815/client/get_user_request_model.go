// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetUserAccessKeyId(v string) *GetUserRequest
	GetUserAccessKeyId() *string
	SetUserId(v string) *GetUserRequest
	GetUserId() *string
	SetUserPrincipalName(v string) *GetUserRequest
	GetUserPrincipalName() *string
}

type GetUserRequest struct {
	// The AccessKey ID of the Resource Access Management (RAM) user.
	//
	// > You must specify exactly one of the following parameters: `UserPrincipalName`, `UserId`, and `UserAccessKeyId`.
	//
	// example:
	//
	// LTAI*******************
	UserAccessKeyId *string `json:"UserAccessKeyId,omitempty" xml:"UserAccessKeyId,omitempty"`
	// The ID of the Resource Access Management (RAM) user.
	//
	// > You must specify exactly one of the following parameters: `UserPrincipalName`, `UserId`, and `UserAccessKeyId`.
	//
	// example:
	//
	// 20732900249392****
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The logon Resource Access Management (RAM) user.
	//
	// The format is `<username>@<AccountAlias>.onaliyun.com`, where `<username>` is the Resource Access Management (RAM) user and `<AccountAlias>.onaliyun.com` is the default domain name.
	//
	// The `UserPrincipalName` must be 1 to 128 characters in length and can contain letters, digits, periods (.), hyphens (-), and underscores (_). The `<username>` must be 1 to 64 characters in length.
	//
	// > You must specify exactly one of the following parameters: `UserPrincipalName`, `UserId`, and `UserAccessKeyId`.
	//
	// example:
	//
	// test@example.onaliyun.com
	UserPrincipalName *string `json:"UserPrincipalName,omitempty" xml:"UserPrincipalName,omitempty"`
}

func (s GetUserRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserRequest) GoString() string {
	return s.String()
}

func (s *GetUserRequest) GetUserAccessKeyId() *string {
	return s.UserAccessKeyId
}

func (s *GetUserRequest) GetUserId() *string {
	return s.UserId
}

func (s *GetUserRequest) GetUserPrincipalName() *string {
	return s.UserPrincipalName
}

func (s *GetUserRequest) SetUserAccessKeyId(v string) *GetUserRequest {
	s.UserAccessKeyId = &v
	return s
}

func (s *GetUserRequest) SetUserId(v string) *GetUserRequest {
	s.UserId = &v
	return s
}

func (s *GetUserRequest) SetUserPrincipalName(v string) *GetUserRequest {
	s.UserPrincipalName = &v
	return s
}

func (s *GetUserRequest) Validate() error {
	return dara.Validate(s)
}
