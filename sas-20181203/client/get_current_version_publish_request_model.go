// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCurrentVersionPublishRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetCurrentVersionPublishRequest
	GetResourceDirectoryAccountId() *int64
}

type GetCurrentVersionPublishRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetCurrentVersionPublishRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCurrentVersionPublishRequest) GoString() string {
	return s.String()
}

func (s *GetCurrentVersionPublishRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetCurrentVersionPublishRequest) SetResourceDirectoryAccountId(v int64) *GetCurrentVersionPublishRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetCurrentVersionPublishRequest) Validate() error {
	return dara.Validate(s)
}
