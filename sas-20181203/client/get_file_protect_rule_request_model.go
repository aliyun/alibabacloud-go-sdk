// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileProtectRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *GetFileProtectRuleRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *GetFileProtectRuleRequest
	GetResourceDirectoryAccountId() *int64
}

type GetFileProtectRuleRequest struct {
	// The rule ID.
	//
	// example:
	//
	// 245
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetFileProtectRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileProtectRuleRequest) GoString() string {
	return s.String()
}

func (s *GetFileProtectRuleRequest) GetId() *int64 {
	return s.Id
}

func (s *GetFileProtectRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileProtectRuleRequest) SetId(v int64) *GetFileProtectRuleRequest {
	s.Id = &v
	return s
}

func (s *GetFileProtectRuleRequest) SetResourceDirectoryAccountId(v int64) *GetFileProtectRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileProtectRuleRequest) Validate() error {
	return dara.Validate(s)
}
