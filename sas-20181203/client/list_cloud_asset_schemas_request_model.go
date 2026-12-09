// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCloudAssetSchemasRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssociatedDataOnly(v bool) *ListCloudAssetSchemasRequest
	GetAssociatedDataOnly() *bool
	SetCloudAssetTypes(v []*ListCloudAssetSchemasRequestCloudAssetTypes) *ListCloudAssetSchemasRequest
	GetCloudAssetTypes() []*ListCloudAssetSchemasRequestCloudAssetTypes
	SetCurrentPage(v int32) *ListCloudAssetSchemasRequest
	GetCurrentPage() *int32
	SetDataNames(v []*string) *ListCloudAssetSchemasRequest
	GetDataNames() []*string
	SetLang(v string) *ListCloudAssetSchemasRequest
	GetLang() *string
	SetPageSize(v int32) *ListCloudAssetSchemasRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListCloudAssetSchemasRequest
	GetResourceDirectoryAccountId() *int64
}

type ListCloudAssetSchemasRequest struct {
	// Specifies whether to filter out the properties that can be associated with other assets.
	//
	// example:
	//
	// true
	AssociatedDataOnly *bool `json:"AssociatedDataOnly,omitempty" xml:"AssociatedDataOnly,omitempty"`
	// The list of asset type information for cloud assets.
	CloudAssetTypes []*ListCloudAssetSchemasRequestCloudAssetTypes `json:"CloudAssetTypes,omitempty" xml:"CloudAssetTypes,omitempty" type:"Repeated"`
	// The page number of the current page in a paging query. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The list of asset data names.
	DataNames []*string `json:"DataNames,omitempty" xml:"DataNames,omitempty" type:"Repeated"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of whitelist rules to return on each page in a paging query. Default value: **10**, which indicates that 10 whitelist rules are displayed on each page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListCloudAssetSchemasRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCloudAssetSchemasRequest) GoString() string {
	return s.String()
}

func (s *ListCloudAssetSchemasRequest) GetAssociatedDataOnly() *bool {
	return s.AssociatedDataOnly
}

func (s *ListCloudAssetSchemasRequest) GetCloudAssetTypes() []*ListCloudAssetSchemasRequestCloudAssetTypes {
	return s.CloudAssetTypes
}

func (s *ListCloudAssetSchemasRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCloudAssetSchemasRequest) GetDataNames() []*string {
	return s.DataNames
}

func (s *ListCloudAssetSchemasRequest) GetLang() *string {
	return s.Lang
}

func (s *ListCloudAssetSchemasRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCloudAssetSchemasRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCloudAssetSchemasRequest) SetAssociatedDataOnly(v bool) *ListCloudAssetSchemasRequest {
	s.AssociatedDataOnly = &v
	return s
}

func (s *ListCloudAssetSchemasRequest) SetCloudAssetTypes(v []*ListCloudAssetSchemasRequestCloudAssetTypes) *ListCloudAssetSchemasRequest {
	s.CloudAssetTypes = v
	return s
}

func (s *ListCloudAssetSchemasRequest) SetCurrentPage(v int32) *ListCloudAssetSchemasRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListCloudAssetSchemasRequest) SetDataNames(v []*string) *ListCloudAssetSchemasRequest {
	s.DataNames = v
	return s
}

func (s *ListCloudAssetSchemasRequest) SetLang(v string) *ListCloudAssetSchemasRequest {
	s.Lang = &v
	return s
}

func (s *ListCloudAssetSchemasRequest) SetPageSize(v int32) *ListCloudAssetSchemasRequest {
	s.PageSize = &v
	return s
}

func (s *ListCloudAssetSchemasRequest) SetResourceDirectoryAccountId(v int64) *ListCloudAssetSchemasRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCloudAssetSchemasRequest) Validate() error {
	if s.CloudAssetTypes != nil {
		for _, item := range s.CloudAssetTypes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCloudAssetSchemasRequestCloudAssetTypes struct {
	// The child class of the cloud service. Asset type-child class. Valid values:
	//
	// - **0**: Elastic Compute Service (ECS)
	//
	//     	- **1**: Disk (storage)
	//
	//     	- **2**: Security group
	//
	//     	- **100**: Instance
	//
	// - **1**: load balancing
	//
	//     	- **0**: Server Load Balancer
	//
	//     	- **1**: Application Load Balancer
	//
	// - **3**: ApsaraDB RDS database
	//
	//     	- **0**: Instance
	//
	// - **4**: ApsaraDB for MongoDB database
	//
	//     	- **0**: Instance
	//
	// - **5**: Tair (Redis® OSS-Compatible) database
	//
	//     	- **0**: Instance
	//
	// - **6**: Container Registry
	//
	//     	- **1**: Enterprise Edition
	//
	//     	- **2**: Personal Edition
	//
	// - **8**: Container Service for Kubernetes
	//
	//     	- **0**: Cluster
	//
	// - **9**: Virtual Private Cloud (VPC)
	//
	//     	- **0**: NAT gateway
	//
	//     	- **1**: EIP
	//
	//     	- **2**: VPN
	//
	//     	- **3**: Flow log
	//
	// - **11**: ActionTrail
	//
	//     	- **0**: Trail
	//
	// - **12**: Alibaba Cloud CDN
	//
	//     	- **0**: Instance
	//
	// - **13**: Certificate Management Service
	//
	//     	- **0**: Certificate
	//
	// - **14**: Yunxiao
	//
	//     	- **0**: Organization
	//
	// - **16**: Anti-DDoS
	//
	//     	- **0**: Instance
	//
	// - **17**: Web Application Firewall (WAF)
	//
	//     	- **0**: Domain name
	//
	// - **18**: Object Storage Service (OSS)
	//
	//     	- **0**: Bucket
	//
	// - **19**: PolarDB cloud-native relational database
	//
	//     	- **0**: Cluster
	//
	// - **20**: ApsaraDB RDS for PostgreSQL database
	//
	//     	- **0**: Instance
	//
	// - **21**: Microservices DPI engine
	//
	//     	- **0**: Cluster
	//
	// - **22**: File Storage NAS
	//
	//     	- **0**: File system
	//
	// - **23**: Data Security Center
	//
	//     	- **0**: Instance
	//
	// - **24**: Elastic IP Address
	//
	//     	- **0**: Anycast EIP
	//
	// - **25**: EIAM
	//
	//     	- **0**: Instance
	//
	// - **26**: PolarDB-X
	//
	//     	- **0**: Instance
	//
	// - **27**: Elasticsearch
	//
	//     	- **0**: Instance
	//
	// example:
	//
	// 0
	AssetSubType *int32 `json:"AssetSubType,omitempty" xml:"AssetSubType,omitempty"`
	// The type of the asset. Valid values:
	//
	// - **0**: Elastic Compute Service (ECS) server
	//
	// - **1**: load balancing
	//
	// - **3**: ApsaraDB RDS database
	//
	// - **4**: ApsaraDB for MongoDB database
	//
	// - **5**: Tair (Redis® OSS-Compatible) database
	//
	// - **6**: Container Registry
	//
	// - **8**: Container Service for Kubernetes
	//
	// - **9**: Virtual Private Cloud (VPC)
	//
	// - **11**: ActionTrail
	//
	// - **12**: Alibaba Cloud CDN
	//
	// - **13**: Certificate Management Service
	//
	// - **14**: Yunxiao
	//
	// - **16**: Anti-DDoS
	//
	// - **17**: Web Application Firewall (WAF)
	//
	// - **18**: Object Storage Service (OSS)
	//
	// - **19**: PolarDB cloud-native relational database
	//
	// - **20**: ApsaraDB RDS for PostgreSQL database
	//
	// - **21**: Microservices DPI engine
	//
	// - **22**: File Storage NAS
	//
	// - **23**: Data Security Center
	//
	// - **24**: Elastic IP Address
	//
	// - **25**: EIAM
	//
	// - **26**: PolarDB-X
	//
	// - **27**: Elasticsearch
	//
	// example:
	//
	// 0
	AssetType *int32 `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// The server vendor. Valid values:
	//
	// - **0**: Alibaba Cloud asset
	//
	// - **1**: Non-cloud asset
	//
	// - **2**: IDC asset
	//
	// - **3**, **4**, **5**, **7**: Other cloud assets
	//
	// - **8**: Lightweight asset
	//
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListCloudAssetSchemasRequestCloudAssetTypes) String() string {
	return dara.Prettify(s)
}

func (s ListCloudAssetSchemasRequestCloudAssetTypes) GoString() string {
	return s.String()
}

func (s *ListCloudAssetSchemasRequestCloudAssetTypes) GetAssetSubType() *int32 {
	return s.AssetSubType
}

func (s *ListCloudAssetSchemasRequestCloudAssetTypes) GetAssetType() *int32 {
	return s.AssetType
}

func (s *ListCloudAssetSchemasRequestCloudAssetTypes) GetVendor() *int32 {
	return s.Vendor
}

func (s *ListCloudAssetSchemasRequestCloudAssetTypes) SetAssetSubType(v int32) *ListCloudAssetSchemasRequestCloudAssetTypes {
	s.AssetSubType = &v
	return s
}

func (s *ListCloudAssetSchemasRequestCloudAssetTypes) SetAssetType(v int32) *ListCloudAssetSchemasRequestCloudAssetTypes {
	s.AssetType = &v
	return s
}

func (s *ListCloudAssetSchemasRequestCloudAssetTypes) SetVendor(v int32) *ListCloudAssetSchemasRequestCloudAssetTypes {
	s.Vendor = &v
	return s
}

func (s *ListCloudAssetSchemasRequestCloudAssetTypes) Validate() error {
	return dara.Validate(s)
}
