// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAttackPathWhitelistRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttackPathWhitelistId(v string) *DeleteAttackPathWhitelistRequest
	GetAttackPathWhitelistId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteAttackPathWhitelistRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteAttackPathWhitelistRequest struct {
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
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteAttackPathWhitelistRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAttackPathWhitelistRequest) GoString() string {
	return s.String()
}

func (s *DeleteAttackPathWhitelistRequest) GetAttackPathWhitelistId() *string {
	return s.AttackPathWhitelistId
}

func (s *DeleteAttackPathWhitelistRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteAttackPathWhitelistRequest) SetAttackPathWhitelistId(v string) *DeleteAttackPathWhitelistRequest {
	s.AttackPathWhitelistId = &v
	return s
}

func (s *DeleteAttackPathWhitelistRequest) SetResourceDirectoryAccountId(v int64) *DeleteAttackPathWhitelistRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteAttackPathWhitelistRequest) Validate() error {
	return dara.Validate(s)
}
