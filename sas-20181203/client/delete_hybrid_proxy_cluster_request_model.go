// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteHybridProxyClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterName(v string) *DeleteHybridProxyClusterRequest
	GetClusterName() *string
	SetResourceDirectoryAccountId(v int64) *DeleteHybridProxyClusterRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteHybridProxyClusterRequest struct {
	// The name of the proxy cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// proxy
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteHybridProxyClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteHybridProxyClusterRequest) GoString() string {
	return s.String()
}

func (s *DeleteHybridProxyClusterRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *DeleteHybridProxyClusterRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteHybridProxyClusterRequest) SetClusterName(v string) *DeleteHybridProxyClusterRequest {
	s.ClusterName = &v
	return s
}

func (s *DeleteHybridProxyClusterRequest) SetResourceDirectoryAccountId(v int64) *DeleteHybridProxyClusterRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteHybridProxyClusterRequest) Validate() error {
	return dara.Validate(s)
}
