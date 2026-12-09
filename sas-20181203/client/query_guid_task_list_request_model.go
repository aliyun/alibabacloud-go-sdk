// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryGuidTaskListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *QueryGuidTaskListRequest
	GetResourceDirectoryAccountId() *int64
}

type QueryGuidTaskListRequest struct {
	// The ID of the member account in the resource directory. The member account is an Alibaba Cloud account.
	//
	// > Call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s QueryGuidTaskListRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryGuidTaskListRequest) GoString() string {
	return s.String()
}

func (s *QueryGuidTaskListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *QueryGuidTaskListRequest) SetResourceDirectoryAccountId(v int64) *QueryGuidTaskListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *QueryGuidTaskListRequest) Validate() error {
	return dara.Validate(s)
}
