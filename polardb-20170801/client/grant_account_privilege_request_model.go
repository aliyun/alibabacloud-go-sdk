// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGrantAccountPrivilegeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountName(v string) *GrantAccountPrivilegeRequest
	GetAccountName() *string
	SetAccountPrivilege(v string) *GrantAccountPrivilegeRequest
	GetAccountPrivilege() *string
	SetClientToken(v string) *GrantAccountPrivilegeRequest
	GetClientToken() *string
	SetDBClusterId(v string) *GrantAccountPrivilegeRequest
	GetDBClusterId() *string
	SetDBName(v string) *GrantAccountPrivilegeRequest
	GetDBName() *string
	SetDryRun(v bool) *GrantAccountPrivilegeRequest
	GetDryRun() *bool
	SetOwnerAccount(v string) *GrantAccountPrivilegeRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *GrantAccountPrivilegeRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *GrantAccountPrivilegeRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *GrantAccountPrivilegeRequest
	GetResourceOwnerId() *int64
}

type GrantAccountPrivilegeRequest struct {
	// The account name.
	//
	// This parameter is required.
	//
	// example:
	//
	// testacc
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The permissions of the account. Valid values:
	//
	// 	- **ReadWrite**: read and write
	//
	// 	- **ReadOnly**: read-only
	//
	// 	- **DMLOnly**: DML only
	//
	// 	- **DDLOnly**: DDL only
	//
	// 	- **ReadIndex**: read-only and index
	//
	// > The number of values specified for **AccountPrivilege*	- must be the same as the number of values specified for **DBName**, and the values must be in the same order. For example, if **DBName*	- is set to `testdb_1,testdb_2` and **AccountPrivilege*	- is set to `ReadWrite,ReadOnly`, the target account is granted the **read and write*	- permissions on the **testdb_1*	- database and the **read-only*	- permissions on the **testdb_2*	- database.
	//
	// This parameter is required.
	//
	// example:
	//
	// ReadWrite,ReadOnly
	AccountPrivilege *string `json:"AccountPrivilege,omitempty" xml:"AccountPrivilege,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, and you must make sure that the token is unique across different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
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
	// pc-****************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The name of the database to which you want to grant access. You can grant access to one or more databases at a time. Separate multiple database names with commas (,).
	//
	// This parameter is required.
	//
	// example:
	//
	// testdb_1,testdb_2
	DBName *string `json:"DBName,omitempty" xml:"DBName,omitempty"`
	// Specifies whether to perform a dry run. true: performs a dry run without making actual changes. If the dry run succeeds, DryRunOperation is returned. If the dry run fails, an error code is returned. false (default): performs the operation.
	DryRun               *bool   `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s GrantAccountPrivilegeRequest) String() string {
	return dara.Prettify(s)
}

func (s GrantAccountPrivilegeRequest) GoString() string {
	return s.String()
}

func (s *GrantAccountPrivilegeRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *GrantAccountPrivilegeRequest) GetAccountPrivilege() *string {
	return s.AccountPrivilege
}

func (s *GrantAccountPrivilegeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *GrantAccountPrivilegeRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *GrantAccountPrivilegeRequest) GetDBName() *string {
	return s.DBName
}

func (s *GrantAccountPrivilegeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *GrantAccountPrivilegeRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *GrantAccountPrivilegeRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *GrantAccountPrivilegeRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *GrantAccountPrivilegeRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *GrantAccountPrivilegeRequest) SetAccountName(v string) *GrantAccountPrivilegeRequest {
	s.AccountName = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetAccountPrivilege(v string) *GrantAccountPrivilegeRequest {
	s.AccountPrivilege = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetClientToken(v string) *GrantAccountPrivilegeRequest {
	s.ClientToken = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetDBClusterId(v string) *GrantAccountPrivilegeRequest {
	s.DBClusterId = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetDBName(v string) *GrantAccountPrivilegeRequest {
	s.DBName = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetDryRun(v bool) *GrantAccountPrivilegeRequest {
	s.DryRun = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetOwnerAccount(v string) *GrantAccountPrivilegeRequest {
	s.OwnerAccount = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetOwnerId(v int64) *GrantAccountPrivilegeRequest {
	s.OwnerId = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetResourceOwnerAccount(v string) *GrantAccountPrivilegeRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) SetResourceOwnerId(v int64) *GrantAccountPrivilegeRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *GrantAccountPrivilegeRequest) Validate() error {
	return dara.Validate(s)
}
