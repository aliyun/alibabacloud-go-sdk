// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAccountPasswordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountName(v string) *ModifyAccountPasswordRequest
	GetAccountName() *string
	SetClientToken(v string) *ModifyAccountPasswordRequest
	GetClientToken() *string
	SetDBClusterId(v string) *ModifyAccountPasswordRequest
	GetDBClusterId() *string
	SetDryRun(v bool) *ModifyAccountPasswordRequest
	GetDryRun() *bool
	SetNewAccountPassword(v string) *ModifyAccountPasswordRequest
	GetNewAccountPassword() *string
	SetOwnerAccount(v string) *ModifyAccountPasswordRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyAccountPasswordRequest
	GetOwnerId() *int64
	SetPasswordType(v string) *ModifyAccountPasswordRequest
	GetPasswordType() *string
	SetResourceOwnerAccount(v string) *ModifyAccountPasswordRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyAccountPasswordRequest
	GetResourceOwnerId() *int64
}

type ModifyAccountPasswordRequest struct {
	// The account name.
	//
	// This parameter is required.
	//
	// example:
	//
	// testacc
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, but you must make sure that the token is unique among different requests. The token can be up to 64 ASCII characters in length and is case-sensitive.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - true: performs a dry run. The system checks your identity and permissions, and verifies the request parameters and the target cluster. If the request passes the dry run, the DryRunOperation error code is returned, and no actual resource changes or tasks are performed. If the dry run fails, the corresponding error code is returned, such as InvalidAccountPassword.Malformed. For example, if DryRun is set to true and the checks pass, Code=DryRunOperation is returned. If the checks fail, Code=InvalidAccountPassword.Malformed is returned. A dry run does not cover all quota, dependency, or conflict checks in the actual execution phase. Passing a dry run does not guarantee that the subsequent formal execution will succeed.
	//
	// - false: performs actual operations.
	//
	// Default value: false.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The new password of the account. The password must meet the following requirements:
	//
	// 	- It must contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters.
	//
	// 	- It must be 8 to 32 characters in length.
	//
	// 	- Special characters include `!@#$%^&*()_+-=`.
	//
	// This parameter is required.
	//
	// example:
	//
	// Pw123456
	NewAccountPassword *string `json:"NewAccountPassword,omitempty" xml:"NewAccountPassword,omitempty"`
	OwnerAccount       *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId            *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The password type.
	//
	// example:
	//
	// Tair
	PasswordType         *string `json:"PasswordType,omitempty" xml:"PasswordType,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s ModifyAccountPasswordRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAccountPasswordRequest) GoString() string {
	return s.String()
}

func (s *ModifyAccountPasswordRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *ModifyAccountPasswordRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyAccountPasswordRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyAccountPasswordRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyAccountPasswordRequest) GetNewAccountPassword() *string {
	return s.NewAccountPassword
}

func (s *ModifyAccountPasswordRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyAccountPasswordRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyAccountPasswordRequest) GetPasswordType() *string {
	return s.PasswordType
}

func (s *ModifyAccountPasswordRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyAccountPasswordRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyAccountPasswordRequest) SetAccountName(v string) *ModifyAccountPasswordRequest {
	s.AccountName = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetClientToken(v string) *ModifyAccountPasswordRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetDBClusterId(v string) *ModifyAccountPasswordRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetDryRun(v bool) *ModifyAccountPasswordRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetNewAccountPassword(v string) *ModifyAccountPasswordRequest {
	s.NewAccountPassword = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetOwnerAccount(v string) *ModifyAccountPasswordRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetOwnerId(v int64) *ModifyAccountPasswordRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetPasswordType(v string) *ModifyAccountPasswordRequest {
	s.PasswordType = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetResourceOwnerAccount(v string) *ModifyAccountPasswordRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyAccountPasswordRequest) SetResourceOwnerId(v int64) *ModifyAccountPasswordRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyAccountPasswordRequest) Validate() error {
	return dara.Validate(s)
}
