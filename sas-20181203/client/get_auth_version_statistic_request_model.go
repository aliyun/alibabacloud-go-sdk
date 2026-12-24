// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAuthVersionStatisticRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetAuthVersionStatisticRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAuthVersionStatisticRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAuthVersionStatisticRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAuthVersionStatisticRequest) GoString() string {
	return s.String()
}

func (s *GetAuthVersionStatisticRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAuthVersionStatisticRequest) SetResourceDirectoryAccountId(v int64) *GetAuthVersionStatisticRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAuthVersionStatisticRequest) Validate() error {
	return dara.Validate(s)
}
