// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOpaPluginStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterIds(v []*string) *GetOpaPluginStatusRequest
	GetClusterIds() []*string
	SetResourceDirectoryAccountId(v int64) *GetOpaPluginStatusRequest
	GetResourceDirectoryAccountId() *int64
}

type GetOpaPluginStatusRequest struct {
	// The list of cluster IDs. You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to query the value.
	//
	// This parameter is required.
	ClusterIds []*string `json:"ClusterIds,omitempty" xml:"ClusterIds,omitempty" type:"Repeated"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetOpaPluginStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOpaPluginStatusRequest) GoString() string {
	return s.String()
}

func (s *GetOpaPluginStatusRequest) GetClusterIds() []*string {
	return s.ClusterIds
}

func (s *GetOpaPluginStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOpaPluginStatusRequest) SetClusterIds(v []*string) *GetOpaPluginStatusRequest {
	s.ClusterIds = v
	return s
}

func (s *GetOpaPluginStatusRequest) SetResourceDirectoryAccountId(v int64) *GetOpaPluginStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOpaPluginStatusRequest) Validate() error {
	return dara.Validate(s)
}
