// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshAssetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetType(v string) *RefreshAssetsRequest
	GetAssetType() *string
	SetAuthIds(v []*int64) *RefreshAssetsRequest
	GetAuthIds() []*int64
	SetClientToken(v string) *RefreshAssetsRequest
	GetClientToken() *string
	SetCloudAssetSubType(v int32) *RefreshAssetsRequest
	GetCloudAssetSubType() *int32
	SetCloudAssetType(v int32) *RefreshAssetsRequest
	GetCloudAssetType() *int32
	SetClusterIds(v []*string) *RefreshAssetsRequest
	GetClusterIds() []*string
	SetResourceDirectoryAccountId(v int64) *RefreshAssetsRequest
	GetResourceDirectoryAccountId() *int64
	SetScopeIds(v []*string) *RefreshAssetsRequest
	GetScopeIds() []*string
	SetVendor(v int32) *RefreshAssetsRequest
	GetVendor() *int32
}

type RefreshAssetsRequest struct {
	// The asset type for synchronization. Default value: **ecs**. Valid values:
	//
	// - **cloud_product**: Cloud service
	//
	// - **ecs**: Server
	//
	// - **container_image**: Container image
	//
	// - **cloud_k8s**: Multi-cloud Kubernetes clusters and nodes. If you specify this value, you must also specify Vendor and ClientToken. The API only accepts asynchronous tasks. You can call the GetCloudK8sSyncTask operation to query the result.
	//
	// example:
	//
	// cloud_product
	AssetType *string `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// The IDs of the authorization records. You can specify up to 1,000 IDs. This parameter is only used when AssetType is set to cloud_k8s. If you do not specify this parameter or specify an empty array, all available authorizations for the specified cloud provider under the current tenant are selected.
	AuthIds []*int64 `json:"AuthIds,omitempty" xml:"AuthIds,omitempty" type:"Repeated"`
	// The idempotency key that is 1 to 128 characters in length. This parameter is required when AssetType is set to cloud_k8s. For other asset types, this parameter is optional and validated by the backend based on specific conditions.
	//
	// example:
	//
	// cloud-k8s-sync-example-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The subtype of the cloud service.
	//
	// > For more information about valid values, see the following list.
	//
	// example:
	//
	// 0
	CloudAssetSubType *int32 `json:"CloudAssetSubType,omitempty" xml:"CloudAssetSubType,omitempty"`
	// The type of the cloud service. Valid values:
	//
	// - **0**: Elastic Compute Service (ECS) server
	//
	// - **1**: Server Load Balancer (SLB)
	//
	// - **3**: ApsaraDB RDS
	//
	// - **4**: ApsaraDB for MongoDB
	//
	// - **5**: Tair (Redis® OSS-Compatible)
	//
	// - **6**: Container Registry
	//
	// - **8**: Container Service for Kubernetes (ACK)
	//
	// - **9**: Virtual Private Cloud (VPC)
	//
	// - **11**: ActionTrail
	//
	// - **12**: Content Delivery Network (CDN)
	//
	// - **13**: SSL Certificates Service
	//
	// - **14**: Apsara DevOps
	//
	// - **15**: Resource Access Management (RAM)
	//
	// - **16**: Anti-DDoS
	//
	// - **17**: Web Application Firewall (WAF)
	//
	// - **18**: Object Storage Service (OSS)
	//
	// - **19**: PolarDB
	//
	// - **20**: ApsaraDB RDS for PostgreSQL
	//
	// - **21**: Microservices Engine (MSE)
	//
	// - **22**: Apsara File Storage NAS
	//
	// - **23**: Data Security Center (DSC)
	//
	// - **24**: Elastic IP Address (EIP)
	//
	// example:
	//
	// 0
	CloudAssetType *int32 `json:"CloudAssetType,omitempty" xml:"CloudAssetType,omitempty"`
	// The locators of the cloud provider clusters. You can specify up to 1,000 locators. This parameter is only used when AssetType is set to cloud_k8s. If you do not specify this parameter or specify an empty array, it indicates full coverage of the region.
	ClusterIds []*string `json:"ClusterIds,omitempty" xml:"ClusterIds,omitempty" type:"Repeated"`
	// The ID of the Alibaba Cloud account that is one of the resource directory member accounts.
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The regions of the cloud provider. You can specify up to 1,000 regions. This parameter is only used when AssetType is set to cloud_k8s. If you do not specify this parameter or specify an empty array, the regions are expanded by using the region API.
	ScopeIds []*string `json:"ScopeIds,omitempty" xml:"ScopeIds,omitempty" type:"Repeated"`
	// The cloud provider of the server. Valid values:
	//
	// - **0**: Alibaba Cloud assets
	//
	// - **1**: Assets outside Alibaba Cloud
	//
	// - **2**: IDC assets
	//
	// - **3**, **4**, **5**, and **7**: Assets on other cloud platforms
	//
	// - **8**: Simple Application Server assets
	//
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s RefreshAssetsRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshAssetsRequest) GoString() string {
	return s.String()
}

func (s *RefreshAssetsRequest) GetAssetType() *string {
	return s.AssetType
}

func (s *RefreshAssetsRequest) GetAuthIds() []*int64 {
	return s.AuthIds
}

func (s *RefreshAssetsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RefreshAssetsRequest) GetCloudAssetSubType() *int32 {
	return s.CloudAssetSubType
}

func (s *RefreshAssetsRequest) GetCloudAssetType() *int32 {
	return s.CloudAssetType
}

func (s *RefreshAssetsRequest) GetClusterIds() []*string {
	return s.ClusterIds
}

func (s *RefreshAssetsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RefreshAssetsRequest) GetScopeIds() []*string {
	return s.ScopeIds
}

func (s *RefreshAssetsRequest) GetVendor() *int32 {
	return s.Vendor
}

func (s *RefreshAssetsRequest) SetAssetType(v string) *RefreshAssetsRequest {
	s.AssetType = &v
	return s
}

func (s *RefreshAssetsRequest) SetAuthIds(v []*int64) *RefreshAssetsRequest {
	s.AuthIds = v
	return s
}

func (s *RefreshAssetsRequest) SetClientToken(v string) *RefreshAssetsRequest {
	s.ClientToken = &v
	return s
}

func (s *RefreshAssetsRequest) SetCloudAssetSubType(v int32) *RefreshAssetsRequest {
	s.CloudAssetSubType = &v
	return s
}

func (s *RefreshAssetsRequest) SetCloudAssetType(v int32) *RefreshAssetsRequest {
	s.CloudAssetType = &v
	return s
}

func (s *RefreshAssetsRequest) SetClusterIds(v []*string) *RefreshAssetsRequest {
	s.ClusterIds = v
	return s
}

func (s *RefreshAssetsRequest) SetResourceDirectoryAccountId(v int64) *RefreshAssetsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RefreshAssetsRequest) SetScopeIds(v []*string) *RefreshAssetsRequest {
	s.ScopeIds = v
	return s
}

func (s *RefreshAssetsRequest) SetVendor(v int32) *RefreshAssetsRequest {
	s.Vendor = &v
	return s
}

func (s *RefreshAssetsRequest) Validate() error {
	return dara.Validate(s)
}
