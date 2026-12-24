// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteMaliciousFileWhitelistConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigIdList(v []*int64) *BatchDeleteMaliciousFileWhitelistConfigRequest
	GetConfigIdList() []*int64
	SetResourceDirectoryAccountId(v int64) *BatchDeleteMaliciousFileWhitelistConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type BatchDeleteMaliciousFileWhitelistConfigRequest struct {
	// The IDs of the sensitive file whitelist rules. You can call the [ListMaliciousFileWhitelistConfigs](~~ListMaliciousFileWhitelistConfigs~~) operation to query the IDs of sensitive file whitelist rules.
	ConfigIdList []*int64 `json:"ConfigIdList,omitempty" xml:"ConfigIdList,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource directory folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s BatchDeleteMaliciousFileWhitelistConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteMaliciousFileWhitelistConfigRequest) GoString() string {
	return s.String()
}

func (s *BatchDeleteMaliciousFileWhitelistConfigRequest) GetConfigIdList() []*int64 {
	return s.ConfigIdList
}

func (s *BatchDeleteMaliciousFileWhitelistConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *BatchDeleteMaliciousFileWhitelistConfigRequest) SetConfigIdList(v []*int64) *BatchDeleteMaliciousFileWhitelistConfigRequest {
	s.ConfigIdList = v
	return s
}

func (s *BatchDeleteMaliciousFileWhitelistConfigRequest) SetResourceDirectoryAccountId(v int64) *BatchDeleteMaliciousFileWhitelistConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *BatchDeleteMaliciousFileWhitelistConfigRequest) Validate() error {
	return dara.Validate(s)
}
