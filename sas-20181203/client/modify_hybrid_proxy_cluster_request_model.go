// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyHybridProxyClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterName(v string) *ModifyHybridProxyClusterRequest
	GetClusterName() *string
	SetRemark(v string) *ModifyHybridProxyClusterRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *ModifyHybridProxyClusterRequest
	GetResourceDirectoryAccountId() *int64
}

type ModifyHybridProxyClusterRequest struct {
	// The name of the proxy cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// sas-test-cnnf
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The remark of the proxy cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ModifyHybridProxyClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyHybridProxyClusterRequest) GoString() string {
	return s.String()
}

func (s *ModifyHybridProxyClusterRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *ModifyHybridProxyClusterRequest) GetRemark() *string {
	return s.Remark
}

func (s *ModifyHybridProxyClusterRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyHybridProxyClusterRequest) SetClusterName(v string) *ModifyHybridProxyClusterRequest {
	s.ClusterName = &v
	return s
}

func (s *ModifyHybridProxyClusterRequest) SetRemark(v string) *ModifyHybridProxyClusterRequest {
	s.Remark = &v
	return s
}

func (s *ModifyHybridProxyClusterRequest) SetResourceDirectoryAccountId(v int64) *ModifyHybridProxyClusterRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyHybridProxyClusterRequest) Validate() error {
	return dara.Validate(s)
}
