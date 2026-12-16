// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAttackSurfacePathEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetRegionId(v string) *ListAttackSurfacePathEventRequest
	GetAssetRegionId() *string
	SetAssetSubType(v int32) *ListAttackSurfacePathEventRequest
	GetAssetSubType() *int32
	SetAssetType(v int32) *ListAttackSurfacePathEventRequest
	GetAssetType() *int32
	SetCriteria(v string) *ListAttackSurfacePathEventRequest
	GetCriteria() *string
	SetCurrentPage(v int32) *ListAttackSurfacePathEventRequest
	GetCurrentPage() *int32
	SetInstanceId(v string) *ListAttackSurfacePathEventRequest
	GetInstanceId() *string
	SetLang(v string) *ListAttackSurfacePathEventRequest
	GetLang() *string
	SetPageSize(v int32) *ListAttackSurfacePathEventRequest
	GetPageSize() *int32
	SetVendor(v int32) *ListAttackSurfacePathEventRequest
	GetVendor() *int32
}

type ListAttackSurfacePathEventRequest struct {
	// The region ID of the asset. This parameter is actually required. If it is left empty, an invalid parameter error is returned.
	//
	// example:
	//
	// cn-hangzhou
	AssetRegionId *string `json:"AssetRegionId,omitempty" xml:"AssetRegionId,omitempty"`
	// The subtype encoding of the cloud service asset, which is interpreted together with AssetType. Valid values:
	//
	// - When AssetType is **0*	- (ECS): **100**.
	//
	// - When AssetType is **1*	- (load balancing): **0*	- for CLB, **1*	- for ALB, and **3*	- for NLB.
	//
	// - When AssetType is **9*	- (VPC): **0*	- for NAT and **1*	- for EIP.
	//
	// This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100
	AssetSubType *int32 `json:"AssetSubType,omitempty" xml:"AssetSubType,omitempty"`
	// The asset type encoding of the cloud service asset in the cloud asset platform encoding system. This parameter forms a triplet with Vendor and AssetSubType to locate the asset type. Valid values:
	//
	// - **0**: ECS.
	//
	// - **1**: load balancing (CLB/ALB/NLB).
	//
	// - **3**: ApsaraDB RDS.
	//
	// - **4**: ApsaraDB for MongoDB.
	//
	// - **5**: ApsaraDB for Redis.
	//
	// - **9**: VPC (NAT/EIP).
	//
	// - **12**: Alibaba Cloud CDN.
	//
	// - **13**: Certificate.
	//
	// - **17**: WAF.
	//
	// - **18**: OSS.
	//
	// - **30**: API Gateway.
	//
	// - **38**: ECI.
	//
	// - **40**: Function Compute.
	//
	// - **50**: Domain name.
	//
	// - **53**: PAI.
	//
	// - **71**: ApsaraDB for Memcache.
	//
	// This parameter is required and used together with Vendor, AssetSubType, region, and instance ID to locate the destination asset.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	AssetType *int32 `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// The advanced filter conditions in JSON string format. The structure is {"combinator":"AND or OR","rules":[{"name":"filter key","operator":"operator","value":"filter value"}]}. The rules can be nested. Supported filter keys:
	//
	// - **pathName**: Fuzzy match by path name description.
	//
	// - **pathVerifyStatus**: The path verification status. If the operator is **NE**, it means not equal to; otherwise, it means equal to. Valid values: **NOT_TRIGGERED*	- (verification not triggered), **PROCESSING*	- (verifying), **COMPLETED*	- (completed), **FAILED*	- (failed), and **TIMEOUT*	- (timed out).
	//
	// example:
	//
	// {"combinator":"AND","rules":[{"name":"pathVerifyStatus","operator":"NE","value":"NOT_TRIGGERED"}]}
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The page number of the returned page. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The instance ID of the destination asset. This parameter is actually required. If it is left empty, an invalid parameter error is returned.
	//
	// example:
	//
	// i-bp1g6wxdwps7s9dz****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The rendering language for the path name and path type descriptions. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page during paging in a paged query. Default value: **10**. Maximum value: 200.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The vendor code of the cloud service asset. Valid values:
	//
	// - **0**: Alibaba Cloud.
	//
	// - **3**: Tencent Cloud.
	//
	// - **4**: Huawei Cloud.
	//
	// - **5**: Azure.
	//
	// - **7**: AWS.
	//
	// - **14**: Volcengine.
	//
	// - **16**: GCP.
	//
	// This parameter is required and used to locate the destination asset of the path.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListAttackSurfacePathEventRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAttackSurfacePathEventRequest) GoString() string {
	return s.String()
}

func (s *ListAttackSurfacePathEventRequest) GetAssetRegionId() *string {
	return s.AssetRegionId
}

func (s *ListAttackSurfacePathEventRequest) GetAssetSubType() *int32 {
	return s.AssetSubType
}

func (s *ListAttackSurfacePathEventRequest) GetAssetType() *int32 {
	return s.AssetType
}

func (s *ListAttackSurfacePathEventRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *ListAttackSurfacePathEventRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListAttackSurfacePathEventRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListAttackSurfacePathEventRequest) GetLang() *string {
	return s.Lang
}

func (s *ListAttackSurfacePathEventRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAttackSurfacePathEventRequest) GetVendor() *int32 {
	return s.Vendor
}

func (s *ListAttackSurfacePathEventRequest) SetAssetRegionId(v string) *ListAttackSurfacePathEventRequest {
	s.AssetRegionId = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) SetAssetSubType(v int32) *ListAttackSurfacePathEventRequest {
	s.AssetSubType = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) SetAssetType(v int32) *ListAttackSurfacePathEventRequest {
	s.AssetType = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) SetCriteria(v string) *ListAttackSurfacePathEventRequest {
	s.Criteria = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) SetCurrentPage(v int32) *ListAttackSurfacePathEventRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) SetInstanceId(v string) *ListAttackSurfacePathEventRequest {
	s.InstanceId = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) SetLang(v string) *ListAttackSurfacePathEventRequest {
	s.Lang = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) SetPageSize(v int32) *ListAttackSurfacePathEventRequest {
	s.PageSize = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) SetVendor(v int32) *ListAttackSurfacePathEventRequest {
	s.Vendor = &v
	return s
}

func (s *ListAttackSurfacePathEventRequest) Validate() error {
	return dara.Validate(s)
}
