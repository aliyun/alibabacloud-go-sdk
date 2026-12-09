// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstanceAuthRangeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetInstanceAuthRangeRequest
	GetResourceDirectoryAccountId() *int64
}

type GetInstanceAuthRangeRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetInstanceAuthRangeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceAuthRangeRequest) GoString() string {
	return s.String()
}

func (s *GetInstanceAuthRangeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetInstanceAuthRangeRequest) SetResourceDirectoryAccountId(v int64) *GetInstanceAuthRangeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetInstanceAuthRangeRequest) Validate() error {
	return dara.Validate(s)
}
