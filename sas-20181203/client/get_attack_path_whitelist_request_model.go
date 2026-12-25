// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackPathWhitelistRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttackPathWhitelistId(v string) *GetAttackPathWhitelistRequest
	GetAttackPathWhitelistId() *string
	SetResourceDirectoryAccountId(v int64) *GetAttackPathWhitelistRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAttackPathWhitelistRequest struct {
	// The ID of the attack path whitelist.
	//
	// > You can call the [ListAttackPathWhitelist](~~ListAttackPathWhitelist~~) operation to query the attack path whitelist ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// apwl-b33dec0acf9b42aabde032d656c0****
	AttackPathWhitelistId *string `json:"AttackPathWhitelistId,omitempty" xml:"AttackPathWhitelistId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >To obtain this parameter, invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAttackPathWhitelistRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAttackPathWhitelistRequest) GoString() string {
	return s.String()
}

func (s *GetAttackPathWhitelistRequest) GetAttackPathWhitelistId() *string {
	return s.AttackPathWhitelistId
}

func (s *GetAttackPathWhitelistRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAttackPathWhitelistRequest) SetAttackPathWhitelistId(v string) *GetAttackPathWhitelistRequest {
	s.AttackPathWhitelistId = &v
	return s
}

func (s *GetAttackPathWhitelistRequest) SetResourceDirectoryAccountId(v int64) *GetAttackPathWhitelistRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAttackPathWhitelistRequest) Validate() error {
	return dara.Validate(s)
}
