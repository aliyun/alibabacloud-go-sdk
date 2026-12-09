// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSupportRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeSupportRegionRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeSupportRegionRequest struct {
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeSupportRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSupportRegionRequest) GoString() string {
	return s.String()
}

func (s *DescribeSupportRegionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSupportRegionRequest) SetResourceDirectoryAccountId(v int64) *DescribeSupportRegionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSupportRegionRequest) Validate() error {
	return dara.Validate(s)
}
