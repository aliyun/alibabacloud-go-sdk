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
	// The cluster name.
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
	// example:
	//
	// 117.71.xx.xx
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The cluster remark.
	//
	// example:
	//
	// testRemark
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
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
