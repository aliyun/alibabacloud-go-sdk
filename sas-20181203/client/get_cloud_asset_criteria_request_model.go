// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCloudAssetCriteriaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloudAssetTypes(v []*GetCloudAssetCriteriaRequestCloudAssetTypes) *GetCloudAssetCriteriaRequest
	GetCloudAssetTypes() []*GetCloudAssetCriteriaRequestCloudAssetTypes
	SetResourceDirectoryAccountId(v int64) *GetCloudAssetCriteriaRequest
	GetResourceDirectoryAccountId() *int64
	SetValue(v string) *GetCloudAssetCriteriaRequest
	GetValue() *string
}

type GetCloudAssetCriteriaRequest struct {
	// The list of asset type information for cloud assets.
	CloudAssetTypes []*GetCloudAssetCriteriaRequestCloudAssetTypes `json:"CloudAssetTypes,omitempty" xml:"CloudAssetTypes,omitempty" type:"Repeated"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The fuzzy match value entered when querying cloud assets.
	//
	// example:
	//
	// testwww
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetCloudAssetCriteriaRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCloudAssetCriteriaRequest) GoString() string {
	return s.String()
}

func (s *GetCloudAssetCriteriaRequest) GetCloudAssetTypes() []*GetCloudAssetCriteriaRequestCloudAssetTypes {
	return s.CloudAssetTypes
}

func (s *GetCloudAssetCriteriaRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetCloudAssetCriteriaRequest) GetValue() *string {
	return s.Value
}

func (s *GetCloudAssetCriteriaRequest) SetCloudAssetTypes(v []*GetCloudAssetCriteriaRequestCloudAssetTypes) *GetCloudAssetCriteriaRequest {
	s.CloudAssetTypes = v
	return s
}

func (s *GetCloudAssetCriteriaRequest) SetResourceDirectoryAccountId(v int64) *GetCloudAssetCriteriaRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetCloudAssetCriteriaRequest) SetValue(v string) *GetCloudAssetCriteriaRequest {
	s.Value = &v
	return s
}

func (s *GetCloudAssetCriteriaRequest) Validate() error {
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

type GetCloudAssetCriteriaRequestCloudAssetTypes struct {
	// The subtype of the cloud service. The asset type and subtype. Valid values:
	//
	// - **0**: cloud server ECS
	//
	//     	- **1**: Disk (storage)
	//
	//     	- **2**: Security group
	//
	//     	- **100**: Instance
	//
	// - **1**: Server Load Balancer
	//
	//     	- **0**: Server Load Balancer
	//
	//     	- **1**: Application Load Balancer
	//
	// - **3**: ApsaraDB RDS
	//
	//     	- **0**: Instance
	//
	// - **4**: ApsaraDB for MongoDB
	//
	//     	- **0**: Instance
	//
	// - **5**: Tair (Redis® OSS-Compatible)
	//
	//     	- **0**: Instance
	//
	// - **6**: Container Registry
	//
	//     	- **1**: Enterprise Edition
	//
	//     	- **2**: Personal Edition
	//
	// - **8**: Container Service for Kubernetes (ACK)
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
	// - **14**: Apsara DevOps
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
	// - **19**: PolarDB
	//
	//     	- **0**: Cluster
	//
	// - **20**: ApsaraDB for PostgreSQL
	//
	//     	- **0**: Instance
	//
	// - **21**: Microservices Engine
	//
	//     	- **0**: Cluster
	//
	// - **22**: File Storage NAS
	//
	//     	- **0**: File system
	//
	// - **23**: Data Security Center (DSC)
	//
	//     	- **0**: Instance
	//
	// - **24**: Elastic IP Address (EIP)
	//
	//     	- **0**: Anycast EIP
	//
	// - **25**: Identity as a Service (IDaaS) EIAM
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
	// 2
	AssetSubType *int32 `json:"AssetSubType,omitempty" xml:"AssetSubType,omitempty"`
	// The type of the asset. Valid values:
	//
	// - **0**: cloud server ECS
	//
	// - **1**: Server Load Balancer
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
	// - **12**: Alibaba Cloud CDN
	//
	// - **13**: Certificate Management Service
	//
	// - **14**: Apsara DevOps
	//
	// - **16**: Anti-DDoS
	//
	// - **17**: Web Application Firewall (WAF)
	//
	// - **18**: Object Storage Service (OSS)
	//
	// - **19**: PolarDB
	//
	// - **20**: ApsaraDB for PostgreSQL
	//
	// - **21**: Microservices Engine
	//
	// - **22**: File Storage NAS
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
	// 9
	AssetType *int32 `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
}

func (s GetCloudAssetCriteriaRequestCloudAssetTypes) String() string {
	return dara.Prettify(s)
}

func (s GetCloudAssetCriteriaRequestCloudAssetTypes) GoString() string {
	return s.String()
}

func (s *GetCloudAssetCriteriaRequestCloudAssetTypes) GetAssetSubType() *int32 {
	return s.AssetSubType
}

func (s *GetCloudAssetCriteriaRequestCloudAssetTypes) GetAssetType() *int32 {
	return s.AssetType
}

func (s *GetCloudAssetCriteriaRequestCloudAssetTypes) SetAssetSubType(v int32) *GetCloudAssetCriteriaRequestCloudAssetTypes {
	s.AssetSubType = &v
	return s
}

func (s *GetCloudAssetCriteriaRequestCloudAssetTypes) SetAssetType(v int32) *GetCloudAssetCriteriaRequestCloudAssetTypes {
	s.AssetType = &v
	return s
}

func (s *GetCloudAssetCriteriaRequestCloudAssetTypes) Validate() error {
	return dara.Validate(s)
}
