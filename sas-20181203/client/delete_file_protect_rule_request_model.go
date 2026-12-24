// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFileProtectRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v []*int64) *DeleteFileProtectRuleRequest
	GetId() []*int64
	SetResourceDirectoryAccountId(v int64) *DeleteFileProtectRuleRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteFileProtectRuleRequest struct {
	// The list of rule IDs to delete.
	Id []*int64 `json:"Id,omitempty" xml:"Id,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteFileProtectRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteFileProtectRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteFileProtectRuleRequest) GetId() []*int64 {
	return s.Id
}

func (s *DeleteFileProtectRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteFileProtectRuleRequest) SetId(v []*int64) *DeleteFileProtectRuleRequest {
	s.Id = v
	return s
}

func (s *DeleteFileProtectRuleRequest) SetResourceDirectoryAccountId(v int64) *DeleteFileProtectRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteFileProtectRuleRequest) Validate() error {
	return dara.Validate(s)
}
