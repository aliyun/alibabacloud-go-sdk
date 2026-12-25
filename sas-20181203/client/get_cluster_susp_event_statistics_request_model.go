// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetClusterSuspEventStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *GetClusterSuspEventStatisticsRequest
	GetClusterId() *string
	SetFrom(v string) *GetClusterSuspEventStatisticsRequest
	GetFrom() *string
	SetResourceDirectoryAccountId(v int64) *GetClusterSuspEventStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type GetClusterSuspEventStatisticsRequest struct {
	// The ID of the container cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// example:
	//
	// c6094b964bfc145fe9e418c869e7e****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The identifier of the request source. The value is fixed to sas.
	//
	// example:
	//
	// sas
	From                       *string `json:"From,omitempty" xml:"From,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetClusterSuspEventStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetClusterSuspEventStatisticsRequest) GoString() string {
	return s.String()
}

func (s *GetClusterSuspEventStatisticsRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *GetClusterSuspEventStatisticsRequest) GetFrom() *string {
	return s.From
}

func (s *GetClusterSuspEventStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetClusterSuspEventStatisticsRequest) SetClusterId(v string) *GetClusterSuspEventStatisticsRequest {
	s.ClusterId = &v
	return s
}

func (s *GetClusterSuspEventStatisticsRequest) SetFrom(v string) *GetClusterSuspEventStatisticsRequest {
	s.From = &v
	return s
}

func (s *GetClusterSuspEventStatisticsRequest) SetResourceDirectoryAccountId(v int64) *GetClusterSuspEventStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetClusterSuspEventStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
