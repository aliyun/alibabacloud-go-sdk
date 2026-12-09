// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackTypeListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetAttackTypeListRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAttackTypeListRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAttackTypeListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAttackTypeListRequest) GoString() string {
	return s.String()
}

func (s *GetAttackTypeListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAttackTypeListRequest) SetResourceDirectoryAccountId(v int64) *GetAttackTypeListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAttackTypeListRequest) Validate() error {
	return dara.Validate(s)
}
