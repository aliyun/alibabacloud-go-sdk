// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitTenantCheckRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *SubmitTenantCheckRequest
	GetResourceDirectoryAccountId() *int64
}

type SubmitTenantCheckRequest struct {
	// The ID of the member accounts in the resource folder, which are Alibaba Cloud accounts.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s SubmitTenantCheckRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitTenantCheckRequest) GoString() string {
	return s.String()
}

func (s *SubmitTenantCheckRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *SubmitTenantCheckRequest) SetResourceDirectoryAccountId(v int64) *SubmitTenantCheckRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *SubmitTenantCheckRequest) Validate() error {
	return dara.Validate(s)
}
