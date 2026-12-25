// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListClusterCnnfStatusDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterIds(v []*string) *ListClusterCnnfStatusDetailRequest
	GetClusterIds() []*string
	SetResourceDirectoryAccountId(v int64) *ListClusterCnnfStatusDetailRequest
	GetResourceDirectoryAccountId() *int64
}

type ListClusterCnnfStatusDetailRequest struct {
	// The list of cluster IDs. Note: This parameter is actually required. If it is not provided, the API returns an HTTP 400 error (Code: -101, Message: missing clusterIds).
	ClusterIds []*string `json:"ClusterIds,omitempty" xml:"ClusterIds,omitempty" type:"Repeated"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListClusterCnnfStatusDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s ListClusterCnnfStatusDetailRequest) GoString() string {
	return s.String()
}

func (s *ListClusterCnnfStatusDetailRequest) GetClusterIds() []*string {
	return s.ClusterIds
}

func (s *ListClusterCnnfStatusDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListClusterCnnfStatusDetailRequest) SetClusterIds(v []*string) *ListClusterCnnfStatusDetailRequest {
	s.ClusterIds = v
	return s
}

func (s *ListClusterCnnfStatusDetailRequest) SetResourceDirectoryAccountId(v int64) *ListClusterCnnfStatusDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListClusterCnnfStatusDetailRequest) Validate() error {
	return dara.Validate(s)
}
