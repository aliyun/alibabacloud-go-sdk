// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateHybridProxyClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterName(v string) *CreateHybridProxyClusterRequest
	GetClusterName() *string
	SetIp(v string) *CreateHybridProxyClusterRequest
	GetIp() *string
	SetRemark(v string) *CreateHybridProxyClusterRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *CreateHybridProxyClusterRequest
	GetResourceDirectoryAccountId() *int64
}

type CreateHybridProxyClusterRequest struct {
	// The name of the cluster. This parameter is required. The cluster name must be unique within the same account. If a duplicate name is used, DataExists is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// hybrid-proxy-cluster-01
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The access address of the cluster.
	//
	// > The access IP address or domain name.
	//
	// This parameter is required. If it is not provided, ILLEGAL_PARAM is returned.
	//
	// example:
	//
	// 117.71.xx.xx
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The description of the cluster.
	//
	// example:
	//
	// testRemark
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CreateHybridProxyClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateHybridProxyClusterRequest) GoString() string {
	return s.String()
}

func (s *CreateHybridProxyClusterRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *CreateHybridProxyClusterRequest) GetIp() *string {
	return s.Ip
}

func (s *CreateHybridProxyClusterRequest) GetRemark() *string {
	return s.Remark
}

func (s *CreateHybridProxyClusterRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateHybridProxyClusterRequest) SetClusterName(v string) *CreateHybridProxyClusterRequest {
	s.ClusterName = &v
	return s
}

func (s *CreateHybridProxyClusterRequest) SetIp(v string) *CreateHybridProxyClusterRequest {
	s.Ip = &v
	return s
}

func (s *CreateHybridProxyClusterRequest) SetRemark(v string) *CreateHybridProxyClusterRequest {
	s.Remark = &v
	return s
}

func (s *CreateHybridProxyClusterRequest) SetResourceDirectoryAccountId(v int64) *CreateHybridProxyClusterRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateHybridProxyClusterRequest) Validate() error {
	return dara.Validate(s)
}
