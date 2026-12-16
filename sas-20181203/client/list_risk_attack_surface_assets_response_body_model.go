// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRiskAttackSurfaceAssetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageInfo(v *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) *ListRiskAttackSurfaceAssetsResponseBody
	GetPageInfo() *ListRiskAttackSurfaceAssetsResponseBodyPageInfo
	SetRequestId(v string) *ListRiskAttackSurfaceAssetsResponseBody
	GetRequestId() *string
	SetRiskAssets(v []*ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) *ListRiskAttackSurfaceAssetsResponseBody
	GetRiskAssets() []*ListRiskAttackSurfaceAssetsResponseBodyRiskAssets
}

type ListRiskAttackSurfaceAssetsResponseBody struct {
	// The pagination information.
	PageInfo *ListRiskAttackSurfaceAssetsResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 3956048F-9D73-5EDB-834B-4827BB48****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of risky assets. Each item represents an attack surface risk record where the cloud asset serves as the endpoint.
	RiskAssets []*ListRiskAttackSurfaceAssetsResponseBodyRiskAssets `json:"RiskAssets,omitempty" xml:"RiskAssets,omitempty" type:"Repeated"`
}

func (s ListRiskAttackSurfaceAssetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListRiskAttackSurfaceAssetsResponseBody) GoString() string {
	return s.String()
}

func (s *ListRiskAttackSurfaceAssetsResponseBody) GetPageInfo() *ListRiskAttackSurfaceAssetsResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListRiskAttackSurfaceAssetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListRiskAttackSurfaceAssetsResponseBody) GetRiskAssets() []*ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	return s.RiskAssets
}

func (s *ListRiskAttackSurfaceAssetsResponseBody) SetPageInfo(v *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) *ListRiskAttackSurfaceAssetsResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBody) SetRequestId(v string) *ListRiskAttackSurfaceAssetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBody) SetRiskAssets(v []*ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) *ListRiskAttackSurfaceAssetsResponseBody {
	s.RiskAssets = v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBody) Validate() error {
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	if s.RiskAssets != nil {
		for _, item := range s.RiskAssets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListRiskAttackSurfaceAssetsResponseBodyPageInfo struct {
	// The number of entries returned on the current page in a paged query.
	//
	// example:
	//
	// 0
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The current page number returned in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries returned per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of risky assets that meet the filter conditions.
	//
	// example:
	//
	// 0
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListRiskAttackSurfaceAssetsResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListRiskAttackSurfaceAssetsResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) SetCount(v int32) *ListRiskAttackSurfaceAssetsResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) SetCurrentPage(v int32) *ListRiskAttackSurfaceAssetsResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) SetPageSize(v int32) *ListRiskAttackSurfaceAssetsResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) SetTotalCount(v int32) *ListRiskAttackSurfaceAssetsResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}

type ListRiskAttackSurfaceAssetsResponseBodyRiskAssets struct {
	// The asset subtype code of the cloud service asset. This parameter is interpreted together with AssetType. Known valid values:
	//
	// - When AssetType is 0 (ECS): **100**.
	//
	// - When AssetType is 1 (Load balancing): **0*	- indicates CLB, **1*	- indicates ALB, and **3*	- indicates NLB.
	//
	// - When AssetType is 9 (VPC): **0*	- indicates NAT gateway, and **1*	- indicates EIP.
	//
	// example:
	//
	// 100
	AssetSubType *int32 `json:"AssetSubType,omitempty" xml:"AssetSubType,omitempty"`
	// The asset type code of the cloud service asset in the cloud asset platform coding system. This parameter, together with Vendor and AssetSubType, forms a triplet to locate the asset type. Known valid values:
	//
	// - **0**: ECS.
	//
	// - **1**: Load balancing (CLB, ALB, or NLB).
	//
	// - **3**: ApsaraDB RDS.
	//
	// - **4**: ApsaraDB for MongoDB.
	//
	// - **5**: ApsaraDB for Redis.
	//
	// - **9**: VPC (NAT gateway or EIP).
	//
	// - **12**: CDN.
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
	// example:
	//
	// 0
	AssetType *int32 `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// The ID of the risky asset record. This ID can be used as the value for the id filter key in Criteria.
	//
	// example:
	//
	// 1024
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The instance ID of the cloud service asset.
	//
	// example:
	//
	// i-bp1g6wxdwps7s9dz****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The instance name. For ECS assets, the value is the machine name from the basic asset information in Security Center. For non-ECS assets, the value is the instance name from the cloud asset details. If the instance name cannot be obtained, the instance ID is used.
	//
	// example:
	//
	// abc_centos7.2_005
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The public IP address of the server. This field is returned only for ECS assets. For non-ECS assets, this field is empty.
	//
	// example:
	//
	// 116.12.XX.XX
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The private IP address of the server. This field is returned only for ECS assets. For non-ECS assets, this field is empty.
	//
	// example:
	//
	// 192.168.XX.XX
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// The number of reachable attack paths that end at this asset. If the value is empty, 0 is returned.
	//
	// example:
	//
	// 0
	PathCnt *int32 `json:"PathCnt,omitempty" xml:"PathCnt,omitempty"`
	// The statistics of risk levels for attack paths that end at this asset. The paths are counted in tiers based on path scores and thresholds.
	PathStatistics *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics `json:"PathStatistics,omitempty" xml:"PathStatistics,omitempty" type:"Struct"`
	// The region ID of the asset.
	//
	// > For the mappings between region IDs and region names, see [Regions and zones](https://help.aliyun.com/document_detail/40654.html).
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of asset risk tags.
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The UUID of the asset. For ECS assets, the value is the UUID of the Security Center agent on the server. For non-ECS assets, the value is the cloud service instance ID.
	//
	// example:
	//
	// dd803d9e-a337-4add-9c5b-7d503e08****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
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
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) String() string {
	return dara.Prettify(s)
}

func (s ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GoString() string {
	return s.String()
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetAssetSubType() *int32 {
	return s.AssetSubType
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetAssetType() *int32 {
	return s.AssetType
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetId() *int64 {
	return s.Id
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetInternetIp() *string {
	return s.InternetIp
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetPathCnt() *int32 {
	return s.PathCnt
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetPathStatistics() *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics {
	return s.PathStatistics
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetRegionId() *string {
	return s.RegionId
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetTags() []*string {
	return s.Tags
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetUuid() *string {
	return s.Uuid
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) GetVendor() *int32 {
	return s.Vendor
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetAssetSubType(v int32) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.AssetSubType = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetAssetType(v int32) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.AssetType = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetId(v int64) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.Id = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetInstanceId(v string) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.InstanceId = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetInstanceName(v string) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.InstanceName = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetInternetIp(v string) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.InternetIp = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetIntranetIp(v string) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.IntranetIp = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetPathCnt(v int32) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.PathCnt = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetPathStatistics(v *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.PathStatistics = v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetRegionId(v string) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.RegionId = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetTags(v []*string) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.Tags = v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetUuid(v string) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.Uuid = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) SetVendor(v int32) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets {
	s.Vendor = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssets) Validate() error {
	if s.PathStatistics != nil {
		if err := s.PathStatistics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics struct {
	// The number of high-risk paths. A path is considered high-risk if its score is not lower than the high-risk threshold. The default threshold is 80 and can be configured on the server.
	//
	// example:
	//
	// 0
	HighCnt *int32 `json:"HighCnt,omitempty" xml:"HighCnt,omitempty"`
	// The number of low-risk paths. A path is considered low-risk if its score is lower than the medium-risk threshold. The default threshold is 50 and can be configured on the server.
	//
	// example:
	//
	// 0
	LowCnt *int32 `json:"LowCnt,omitempty" xml:"LowCnt,omitempty"`
	// The number of medium-risk paths. A path is considered medium-risk if its score is not lower than the medium-risk threshold (default: 50) and lower than the high-risk threshold (default: 80). The thresholds can be configured on the server.
	//
	// example:
	//
	// 0
	MediumCnt *int32 `json:"MediumCnt,omitempty" xml:"MediumCnt,omitempty"`
}

func (s ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) String() string {
	return dara.Prettify(s)
}

func (s ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) GoString() string {
	return s.String()
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) GetHighCnt() *int32 {
	return s.HighCnt
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) GetLowCnt() *int32 {
	return s.LowCnt
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) GetMediumCnt() *int32 {
	return s.MediumCnt
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) SetHighCnt(v int32) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics {
	s.HighCnt = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) SetLowCnt(v int32) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics {
	s.LowCnt = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) SetMediumCnt(v int32) *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics {
	s.MediumCnt = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponseBodyRiskAssetsPathStatistics) Validate() error {
	return dara.Validate(s)
}
