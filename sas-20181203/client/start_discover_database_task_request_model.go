// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartDiscoverDatabaseTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *StartDiscoverDatabaseTaskRequest
	GetResourceDirectoryAccountId() *int64
}

type StartDiscoverDatabaseTaskRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s StartDiscoverDatabaseTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s StartDiscoverDatabaseTaskRequest) GoString() string {
	return s.String()
}

func (s *StartDiscoverDatabaseTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *StartDiscoverDatabaseTaskRequest) SetResourceDirectoryAccountId(v int64) *StartDiscoverDatabaseTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *StartDiscoverDatabaseTaskRequest) Validate() error {
	return dara.Validate(s)
}
