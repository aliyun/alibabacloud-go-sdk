// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileProtectClientRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *GetFileProtectClientRuleRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *GetFileProtectClientRuleRequest
	GetResourceDirectoryAccountId() *int64
}

type GetFileProtectClientRuleRequest struct {
	// The policy ID.
	//
	// example:
	//
	// 123
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetFileProtectClientRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileProtectClientRuleRequest) GoString() string {
	return s.String()
}

func (s *GetFileProtectClientRuleRequest) GetId() *int64 {
	return s.Id
}

func (s *GetFileProtectClientRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileProtectClientRuleRequest) SetId(v int64) *GetFileProtectClientRuleRequest {
	s.Id = &v
	return s
}

func (s *GetFileProtectClientRuleRequest) SetResourceDirectoryAccountId(v int64) *GetFileProtectClientRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileProtectClientRuleRequest) Validate() error {
	return dara.Validate(s)
}
