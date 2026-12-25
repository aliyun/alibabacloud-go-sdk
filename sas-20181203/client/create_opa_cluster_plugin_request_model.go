// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOpaClusterPluginRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterIds(v []*string) *CreateOpaClusterPluginRequest
	GetClusterIds() []*string
	SetResourceDirectoryAccountId(v int64) *CreateOpaClusterPluginRequest
	GetResourceDirectoryAccountId() *int64
}

type CreateOpaClusterPluginRequest struct {
	// The list of container cluster IDs.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to query this value.
	//
	// This parameter is required.
	ClusterIds []*string `json:"ClusterIds,omitempty" xml:"ClusterIds,omitempty" type:"Repeated"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CreateOpaClusterPluginRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaClusterPluginRequest) GoString() string {
	return s.String()
}

func (s *CreateOpaClusterPluginRequest) GetClusterIds() []*string {
	return s.ClusterIds
}

func (s *CreateOpaClusterPluginRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateOpaClusterPluginRequest) SetClusterIds(v []*string) *CreateOpaClusterPluginRequest {
	s.ClusterIds = v
	return s
}

func (s *CreateOpaClusterPluginRequest) SetResourceDirectoryAccountId(v int64) *CreateOpaClusterPluginRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateOpaClusterPluginRequest) Validate() error {
	return dara.Validate(s)
}
