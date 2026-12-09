// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSupervisonInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeSupervisonInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeSupervisonInfoRequest struct {
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeSupervisonInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSupervisonInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeSupervisonInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSupervisonInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeSupervisonInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSupervisonInfoRequest) Validate() error {
	return dara.Validate(s)
}
