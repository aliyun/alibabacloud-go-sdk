// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDefenceCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetDefenceCountRequest
	GetResourceDirectoryAccountId() *int64
}

type GetDefenceCountRequest struct {
	// The ID of the member account in the resource directory. The member account is an Alibaba Cloud account. You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetDefenceCountRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDefenceCountRequest) GoString() string {
	return s.String()
}

func (s *GetDefenceCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetDefenceCountRequest) SetResourceDirectoryAccountId(v int64) *GetDefenceCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetDefenceCountRequest) Validate() error {
	return dara.Validate(s)
}
