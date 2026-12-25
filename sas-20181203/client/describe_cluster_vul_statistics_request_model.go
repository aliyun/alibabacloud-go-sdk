// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeClusterVulStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeClusterVulStatisticsRequest
	GetClusterId() *string
	SetResourceDirectoryAccountId(v int64) *DescribeClusterVulStatisticsRequest
	GetResourceDirectoryAccountId() *int64
	SetTypes(v string) *DescribeClusterVulStatisticsRequest
	GetTypes() *string
}

type DescribeClusterVulStatisticsRequest struct {
	// The ID of the container cluster.
	//
	// > Note: This parameter is actually required. If it is not provided, the API returns error code -101 (HTTP 400) with the error message "illegal parameter, param is clusterId".
	//
	// example:
	//
	// c471f0f61b9c04f8380556e922cf1****
	ClusterId                  *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of vulnerability that you want to query. Valid values:
	//
	// - **cve**: Linux software vulnerabilities
	//
	// - **app**: application vulnerabilities
	//
	// - **sca**: software composition analysis (SCA) vulnerabilities
	//
	// example:
	//
	// cve,app,sca
	Types *string `json:"Types,omitempty" xml:"Types,omitempty"`
}

func (s DescribeClusterVulStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeClusterVulStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeClusterVulStatisticsRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeClusterVulStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeClusterVulStatisticsRequest) GetTypes() *string {
	return s.Types
}

func (s *DescribeClusterVulStatisticsRequest) SetClusterId(v string) *DescribeClusterVulStatisticsRequest {
	s.ClusterId = &v
	return s
}

func (s *DescribeClusterVulStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeClusterVulStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeClusterVulStatisticsRequest) SetTypes(v string) *DescribeClusterVulStatisticsRequest {
	s.Types = &v
	return s
}

func (s *DescribeClusterVulStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
