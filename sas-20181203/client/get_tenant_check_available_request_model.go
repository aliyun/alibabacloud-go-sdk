// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantCheckAvailableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetTenantCheckAvailableRequest
	GetResourceDirectoryAccountId() *int64
}

type GetTenantCheckAvailableRequest struct {
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetTenantCheckAvailableRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTenantCheckAvailableRequest) GoString() string {
	return s.String()
}

func (s *GetTenantCheckAvailableRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetTenantCheckAvailableRequest) SetResourceDirectoryAccountId(v int64) *GetTenantCheckAvailableRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetTenantCheckAvailableRequest) Validate() error {
	return dara.Validate(s)
}
