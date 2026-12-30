// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAccountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountDescription(v string) *CreateAccountRequest
	GetAccountDescription() *string
	SetAccountName(v string) *CreateAccountRequest
	GetAccountName() *string
	SetAccountPassword(v string) *CreateAccountRequest
	GetAccountPassword() *string
	SetAccountType(v string) *CreateAccountRequest
	GetAccountType() *string
	SetDBClusterId(v string) *CreateAccountRequest
	GetDBClusterId() *string
	SetEngine(v string) *CreateAccountRequest
	GetEngine() *string
	SetPromqlInsertPrivileges(v []*string) *CreateAccountRequest
	GetPromqlInsertPrivileges() []*string
	SetPromqlSelectNodePercentage(v float64) *CreateAccountRequest
	GetPromqlSelectNodePercentage() *float64
	SetPromqlSelectPrivileges(v []*string) *CreateAccountRequest
	GetPromqlSelectPrivileges() []*string
	SetRamUserList(v []*string) *CreateAccountRequest
	GetRamUserList() []*string
	SetResourceGroupName(v string) *CreateAccountRequest
	GetResourceGroupName() *string
}

type CreateAccountRequest struct {
	// The description of the account. The description must meet the following requirements:
	//
	// - It cannot start with `http://` or `https://`.
	//
	// - It can be up to 256 characters in length.
	//
	// example:
	//
	// Database connection test account
	AccountDescription *string `json:"AccountDescription,omitempty" xml:"AccountDescription,omitempty"`
	// The name of the database account. The name must meet the following requirements:
	//
	// - It must start with a lowercase letter and end with a lowercase letter or a digit.
	//
	// - It can contain only lowercase letters, digits, and underscores (_).
	//
	// This parameter is required.
	//
	// example:
	//
	// test_accout
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The password of the database account. The password must meet the following requirements:
	//
	// - It must contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters.
	//
	// - Special characters include: `!@#$%^&*()_+-=`
	//
	// - It must be 8 to 32 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Test_accout1
	AccountPassword *string `json:"AccountPassword,omitempty" xml:"AccountPassword,omitempty"`
	// The type of the account. Valid values:
	//
	// - **Normal**: regular account.
	//
	// - **Super**: privileged account.
	//
	// This parameter is required.
	//
	// example:
	//
	// Normal
	AccountType *string `json:"AccountType,omitempty" xml:"AccountType,omitempty"`
	// <props="china">The ID of the Enterprise Edition, Basic Edition, or Data Lakehouse Edition cluster.
	//
	// <props="intl">The ID of the Data Lakehouse Edition cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp11q28kvl688****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The database engine. Valid values:
	//
	// - **AnalyticDB*	- (default): AnalyticDB for MySQL engine.
	//
	// - **Clickhouse**: wide table engine.
	//
	// example:
	//
	// Clickhouse
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The list of PromQL write permissions.
	PromqlInsertPrivileges []*string `json:"PromqlInsertPrivileges,omitempty" xml:"PromqlInsertPrivileges,omitempty" type:"Repeated"`
	// The percentage of PromQL query nodes.
	//
	// example:
	//
	// 0.6
	PromqlSelectNodePercentage *float64 `json:"PromqlSelectNodePercentage,omitempty" xml:"PromqlSelectNodePercentage,omitempty"`
	// The list of PromQL query permissions.
	PromqlSelectPrivileges []*string `json:"PromqlSelectPrivileges,omitempty" xml:"PromqlSelectPrivileges,omitempty" type:"Repeated"`
	// The list of IDs of the Alibaba Cloud Resource Access Management (RAM) users to be bound. Currently, only one RAM user can be bound.
	RamUserList []*string `json:"RamUserList,omitempty" xml:"RamUserList,omitempty" type:"Repeated"`
	// The name of the resource group.
	//
	// example:
	//
	// test_group
	ResourceGroupName *string `json:"ResourceGroupName,omitempty" xml:"ResourceGroupName,omitempty"`
}

func (s CreateAccountRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAccountRequest) GoString() string {
	return s.String()
}

func (s *CreateAccountRequest) GetAccountDescription() *string {
	return s.AccountDescription
}

func (s *CreateAccountRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *CreateAccountRequest) GetAccountPassword() *string {
	return s.AccountPassword
}

func (s *CreateAccountRequest) GetAccountType() *string {
	return s.AccountType
}

func (s *CreateAccountRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *CreateAccountRequest) GetEngine() *string {
	return s.Engine
}

func (s *CreateAccountRequest) GetPromqlInsertPrivileges() []*string {
	return s.PromqlInsertPrivileges
}

func (s *CreateAccountRequest) GetPromqlSelectNodePercentage() *float64 {
	return s.PromqlSelectNodePercentage
}

func (s *CreateAccountRequest) GetPromqlSelectPrivileges() []*string {
	return s.PromqlSelectPrivileges
}

func (s *CreateAccountRequest) GetRamUserList() []*string {
	return s.RamUserList
}

func (s *CreateAccountRequest) GetResourceGroupName() *string {
	return s.ResourceGroupName
}

func (s *CreateAccountRequest) SetAccountDescription(v string) *CreateAccountRequest {
	s.AccountDescription = &v
	return s
}

func (s *CreateAccountRequest) SetAccountName(v string) *CreateAccountRequest {
	s.AccountName = &v
	return s
}

func (s *CreateAccountRequest) SetAccountPassword(v string) *CreateAccountRequest {
	s.AccountPassword = &v
	return s
}

func (s *CreateAccountRequest) SetAccountType(v string) *CreateAccountRequest {
	s.AccountType = &v
	return s
}

func (s *CreateAccountRequest) SetDBClusterId(v string) *CreateAccountRequest {
	s.DBClusterId = &v
	return s
}

func (s *CreateAccountRequest) SetEngine(v string) *CreateAccountRequest {
	s.Engine = &v
	return s
}

func (s *CreateAccountRequest) SetPromqlInsertPrivileges(v []*string) *CreateAccountRequest {
	s.PromqlInsertPrivileges = v
	return s
}

func (s *CreateAccountRequest) SetPromqlSelectNodePercentage(v float64) *CreateAccountRequest {
	s.PromqlSelectNodePercentage = &v
	return s
}

func (s *CreateAccountRequest) SetPromqlSelectPrivileges(v []*string) *CreateAccountRequest {
	s.PromqlSelectPrivileges = v
	return s
}

func (s *CreateAccountRequest) SetRamUserList(v []*string) *CreateAccountRequest {
	s.RamUserList = v
	return s
}

func (s *CreateAccountRequest) SetResourceGroupName(v string) *CreateAccountRequest {
	s.ResourceGroupName = &v
	return s
}

func (s *CreateAccountRequest) Validate() error {
	return dara.Validate(s)
}
