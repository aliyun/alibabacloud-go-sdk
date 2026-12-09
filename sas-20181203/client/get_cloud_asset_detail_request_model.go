// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCloudAssetDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetSubType(v int32) *GetCloudAssetDetailRequest
	GetAssetSubType() *int32
	SetAssetType(v int32) *GetCloudAssetDetailRequest
	GetAssetType() *int32
	SetCloudAssetInstances(v []*GetCloudAssetDetailRequestCloudAssetInstances) *GetCloudAssetDetailRequest
	GetCloudAssetInstances() []*GetCloudAssetDetailRequestCloudAssetInstances
	SetResourceDirectoryAccountId(v int64) *GetCloudAssetDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetVendor(v int32) *GetCloudAssetDetailRequest
	GetVendor() *int32
}

type GetCloudAssetDetailRequest struct {
	// The subtype of the cloud asset.
	//
	// example:
	//
	// 0
	AssetSubType *int32 `json:"AssetSubType,omitempty" xml:"AssetSubType,omitempty"`
	// The type of the cloud asset. Valid values:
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
	// - **8**: Container Service for Kubernetes (ACK)
	//
	// - **9**: Virtual Private Cloud (VPC)
	//
	// - **11**: ActionTrail
	//
	// - **12**: Content Delivery Network (CDN)
	//
	// - **13**: Certificate Management Service
	//
	// - **14**: Yunxiao
	//
	// - **15**: Resource Access Management (RAM)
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
	// - **22**: Apsara File Storage NAS
	//
	// - **23**: Data Security Center (DSC)
	//
	// - **24**: Elastic IP Address (EIP)
	//
	// - **25**: Identity as a Service (IDaaS) EIAM
	//
	// - **26**: PolarDB-X
	//
	// - **27**: Elasticsearch
	//
	// example:
	//
	// 14
	AssetType *int32 `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// The list of detailed asset information.
	CloudAssetInstances []*GetCloudAssetDetailRequestCloudAssetInstances `json:"CloudAssetInstances,omitempty" xml:"CloudAssetInstances,omitempty" type:"Repeated"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The vendor of the cloud asset. Valid values:
	//
	// - **0**: Alibaba Cloud assets
	//
	// - **1**: Non-cloud assets
	//
	// - **2**: IDC assets
	//
	// - **3**, **4**, **5**, and **7**: Other cloud assets
	//
	// - **8**: Simple Application Server
	//
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s GetCloudAssetDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCloudAssetDetailRequest) GoString() string {
	return s.String()
}

func (s *GetCloudAssetDetailRequest) GetAssetSubType() *int32 {
	return s.AssetSubType
}

func (s *GetCloudAssetDetailRequest) GetAssetType() *int32 {
	return s.AssetType
}

func (s *GetCloudAssetDetailRequest) GetCloudAssetInstances() []*GetCloudAssetDetailRequestCloudAssetInstances {
	return s.CloudAssetInstances
}

func (s *GetCloudAssetDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetCloudAssetDetailRequest) GetVendor() *int32 {
	return s.Vendor
}

func (s *GetCloudAssetDetailRequest) SetAssetSubType(v int32) *GetCloudAssetDetailRequest {
	s.AssetSubType = &v
	return s
}

func (s *GetCloudAssetDetailRequest) SetAssetType(v int32) *GetCloudAssetDetailRequest {
	s.AssetType = &v
	return s
}

func (s *GetCloudAssetDetailRequest) SetCloudAssetInstances(v []*GetCloudAssetDetailRequestCloudAssetInstances) *GetCloudAssetDetailRequest {
	s.CloudAssetInstances = v
	return s
}

func (s *GetCloudAssetDetailRequest) SetResourceDirectoryAccountId(v int64) *GetCloudAssetDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetCloudAssetDetailRequest) SetVendor(v int32) *GetCloudAssetDetailRequest {
	s.Vendor = &v
	return s
}

func (s *GetCloudAssetDetailRequest) Validate() error {
	if s.CloudAssetInstances != nil {
		for _, item := range s.CloudAssetInstances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetCloudAssetDetailRequestCloudAssetInstances struct {
	// The instance ID of the cloud asset.
	//
	// example:
	//
	// sg-wz9hf86vbzbrrde7****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the cloud asset is located.
	//
	// > For the mappings between region IDs and region names, see [Regions and zones](https://help.aliyun.com/document_detail/40654.html).
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetCloudAssetDetailRequestCloudAssetInstances) String() string {
	return dara.Prettify(s)
}

func (s GetCloudAssetDetailRequestCloudAssetInstances) GoString() string {
	return s.String()
}

func (s *GetCloudAssetDetailRequestCloudAssetInstances) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetCloudAssetDetailRequestCloudAssetInstances) GetRegionId() *string {
	return s.RegionId
}

func (s *GetCloudAssetDetailRequestCloudAssetInstances) SetInstanceId(v string) *GetCloudAssetDetailRequestCloudAssetInstances {
	s.InstanceId = &v
	return s
}

func (s *GetCloudAssetDetailRequestCloudAssetInstances) SetRegionId(v string) *GetCloudAssetDetailRequestCloudAssetInstances {
	s.RegionId = &v
	return s
}

func (s *GetCloudAssetDetailRequestCloudAssetInstances) Validate() error {
	return dara.Validate(s)
}
