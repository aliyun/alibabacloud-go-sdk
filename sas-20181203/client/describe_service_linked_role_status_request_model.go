// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeServiceLinkedRoleStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeServiceLinkedRoleStatusRequest
	GetResourceDirectoryAccountId() *int64
	SetServiceLinkedRole(v string) *DescribeServiceLinkedRoleStatusRequest
	GetServiceLinkedRole() *string
}

type DescribeServiceLinkedRoleStatusRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The service-linked role. Default value: **AliyunServiceRoleForSas**. Valid values:
	//
	// - **AliyunServiceRoleForSas**: the service-linked role for Security Center. Security Center uses this role to access your resources in other Alibaba Cloud services.
	//
	// - **AliyunServiceRoleForSasCspm**: the service-linked role for Cloud Security Posture Management (CSPM) of Security Center. CSPM uses this role to access your resources in other Alibaba Cloud services.
	//
	// example:
	//
	// AliyunServiceRoleForSas
	ServiceLinkedRole *string `json:"ServiceLinkedRole,omitempty" xml:"ServiceLinkedRole,omitempty"`
}

func (s DescribeServiceLinkedRoleStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeServiceLinkedRoleStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeServiceLinkedRoleStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeServiceLinkedRoleStatusRequest) GetServiceLinkedRole() *string {
	return s.ServiceLinkedRole
}

func (s *DescribeServiceLinkedRoleStatusRequest) SetResourceDirectoryAccountId(v int64) *DescribeServiceLinkedRoleStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeServiceLinkedRoleStatusRequest) SetServiceLinkedRole(v string) *DescribeServiceLinkedRoleStatusRequest {
	s.ServiceLinkedRole = &v
	return s
}

func (s *DescribeServiceLinkedRoleStatusRequest) Validate() error {
	return dara.Validate(s)
}
