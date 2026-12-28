// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserVpcRequest interface {
	dara.Model
	String() string
	GoString() string
	SetK8sRegionId(v string) *ListUserVpcRequest
	GetK8sRegionId() *string
	SetResourceDirectoryAccountId(v int64) *ListUserVpcRequest
	GetResourceDirectoryAccountId() *int64
}

type ListUserVpcRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	K8sRegionId *string `json:"K8sRegionId,omitempty" xml:"K8sRegionId,omitempty"`
	// The ID of the member accounts in the resource directory folder. The member accounts are Alibaba Cloud accounts.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListUserVpcRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUserVpcRequest) GoString() string {
	return s.String()
}

func (s *ListUserVpcRequest) GetK8sRegionId() *string {
	return s.K8sRegionId
}

func (s *ListUserVpcRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListUserVpcRequest) SetK8sRegionId(v string) *ListUserVpcRequest {
	s.K8sRegionId = &v
	return s
}

func (s *ListUserVpcRequest) SetResourceDirectoryAccountId(v int64) *ListUserVpcRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListUserVpcRequest) Validate() error {
	return dara.Validate(s)
}
