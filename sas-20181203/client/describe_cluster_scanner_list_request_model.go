// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeClusterScannerListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterIdList(v []*string) *DescribeClusterScannerListRequest
	GetClusterIdList() []*string
	SetLang(v string) *DescribeClusterScannerListRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeClusterScannerListRequest
	GetResourceDirectoryAccountId() *int64
	SetStatusList(v []*string) *DescribeClusterScannerListRequest
	GetStatusList() []*string
}

type DescribeClusterScannerListRequest struct {
	// The list of cluster IDs.
	//
	// You must specify at least one of StatusList and ClusterIdList. If neither is specified, the API returns HTTP 400 with the error code InvalidParam.
	//
	// An ACK container cluster must exist before the call. You can obtain cluster IDs by calling the [DescribeClusters](https://api.aliyun.com/document/CS/2015-12-15/DescribeClusters) operation of Container Service.
	ClusterIdList []*string `json:"ClusterIdList,omitempty" xml:"ClusterIdList,omitempty" type:"Repeated"`
	// The language of the request and response.
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of scanner statuses. Valid values:
	//
	// - **online**: Running
	//
	// - **offline**: Offline
	//
	// - **not_installed**: Not installed
	//
	// You must specify at least one of StatusList and ClusterIdList. If neither is specified, the API returns HTTP 400 with the error code InvalidParam.
	//
	// If you specify a value other than online, offline, or not_installed, the service does not return a parameter validation error. Instead, it returns an empty list.
	StatusList []*string `json:"StatusList,omitempty" xml:"StatusList,omitempty" type:"Repeated"`
}

func (s DescribeClusterScannerListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeClusterScannerListRequest) GoString() string {
	return s.String()
}

func (s *DescribeClusterScannerListRequest) GetClusterIdList() []*string {
	return s.ClusterIdList
}

func (s *DescribeClusterScannerListRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeClusterScannerListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeClusterScannerListRequest) GetStatusList() []*string {
	return s.StatusList
}

func (s *DescribeClusterScannerListRequest) SetClusterIdList(v []*string) *DescribeClusterScannerListRequest {
	s.ClusterIdList = v
	return s
}

func (s *DescribeClusterScannerListRequest) SetLang(v string) *DescribeClusterScannerListRequest {
	s.Lang = &v
	return s
}

func (s *DescribeClusterScannerListRequest) SetResourceDirectoryAccountId(v int64) *DescribeClusterScannerListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeClusterScannerListRequest) SetStatusList(v []*string) *DescribeClusterScannerListRequest {
	s.StatusList = v
	return s
}

func (s *DescribeClusterScannerListRequest) Validate() error {
	return dara.Validate(s)
}
