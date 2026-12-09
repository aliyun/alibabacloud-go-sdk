// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientNodeConfiguration(v *ClientNodeConfiguration) *CreateInstanceRequest
	GetClientNodeConfiguration() *ClientNodeConfiguration
	SetDescription(v string) *CreateInstanceRequest
	GetDescription() *string
	SetElasticDataNodeConfiguration(v *ElasticDataNodeConfiguration) *CreateInstanceRequest
	GetElasticDataNodeConfiguration() *ElasticDataNodeConfiguration
	SetEsAdminPassword(v string) *CreateInstanceRequest
	GetEsAdminPassword() *string
	SetEsVersion(v string) *CreateInstanceRequest
	GetEsVersion() *string
	SetIndexNodeConfiguration(v *IndexNodeConfiguration) *CreateInstanceRequest
	GetIndexNodeConfiguration() *IndexNodeConfiguration
	SetInstanceCategory(v string) *CreateInstanceRequest
	GetInstanceCategory() *string
	SetKibanaConfiguration(v *KibanaNodeConfiguration) *CreateInstanceRequest
	GetKibanaConfiguration() *KibanaNodeConfiguration
	SetMasterConfiguration(v *MasterNodeConfiguration) *CreateInstanceRequest
	GetMasterConfiguration() *MasterNodeConfiguration
	SetNetworkConfig(v *NetworkConfig) *CreateInstanceRequest
	GetNetworkConfig() *NetworkConfig
	SetNodeAmount(v int32) *CreateInstanceRequest
	GetNodeAmount() *int32
	SetNodeSpec(v *NodeSpec) *CreateInstanceRequest
	GetNodeSpec() *NodeSpec
	SetPaymentInfo(v *PaymentInfo) *CreateInstanceRequest
	GetPaymentInfo() *PaymentInfo
	SetPaymentType(v string) *CreateInstanceRequest
	GetPaymentType() *string
	SetResourceGroupId(v string) *CreateInstanceRequest
	GetResourceGroupId() *string
	SetSearchNodeConfiguration(v *SearchNodeConfiguration) *CreateInstanceRequest
	GetSearchNodeConfiguration() *SearchNodeConfiguration
	SetTags(v []*CreateInstanceRequestTags) *CreateInstanceRequest
	GetTags() []*CreateInstanceRequestTags
	SetWarmNodeConfiguration(v *WarmNodeConfiguration) *CreateInstanceRequest
	GetWarmNodeConfiguration() *WarmNodeConfiguration
	SetZoneCount(v int32) *CreateInstanceRequest
	GetZoneCount() *int32
	SetClientToken(v string) *CreateInstanceRequest
	GetClientToken() *string
}

type CreateInstanceRequest struct {
	// The configuration of the client node.
	ClientNodeConfiguration *ClientNodeConfiguration `json:"clientNodeConfiguration,omitempty" xml:"clientNodeConfiguration,omitempty"`
	// The name of the instance.
	//
	// example:
	//
	// es
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The configuration of the elastic node.
	ElasticDataNodeConfiguration *ElasticDataNodeConfiguration `json:"elasticDataNodeConfiguration,omitempty" xml:"elasticDataNodeConfiguration,omitempty"`
	// The access password of the instance. The password must be 8 to 32 characters in length and contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters. Special characters include !@#$%^&*()_+-=.
	//
	// This parameter is required.
	//
	// example:
	//
	// Es_password
	EsAdminPassword *string `json:"esAdminPassword,omitempty" xml:"esAdminPassword,omitempty"`
	// The version of the instance. Valid values:
	//
	// - 8.5.1_with_X-Pack
	//
	// - 7.10_with_X-Pack
	//
	// - 6.7_with_X-Pack
	//
	// - 7.7_with_X-Pack
	//
	// - 6.8_with_X-Pack
	//
	// - 6.3_with_X-Pack
	//
	// - 5.6_with_X-Pack
	//
	// - 5.5.3_with_X-Pack
	//
	// > The preceding versions may not include all versions supported by Elasticsearch instances. To view the actually supported versions, call the [GetRegionConfiguration](https://help.aliyun.com/document_detail/254099.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5.5.3_with_X-Pack
	EsVersion *string `json:"esVersion,omitempty" xml:"esVersion,omitempty"`
	// The configuration of the index node. This parameter is supported only for instances that use the AI engine.
	IndexNodeConfiguration *IndexNodeConfiguration `json:"indexNodeConfiguration,omitempty" xml:"indexNodeConfiguration,omitempty"`
	// The edition type. Valid values:
	//
	// - x-pack: creates a Commercial Edition instance or an Advanced Edition instance with Indexing Service and OpenStore disabled.
	//
	// - IS: creates an Advanced Edition instance with Indexing Service or OpenStore enabled.
	//
	// example:
	//
	// advanced
	InstanceCategory *string `json:"instanceCategory,omitempty" xml:"instanceCategory,omitempty"`
	// The configuration of the Kibana node.
	//
	// > We strongly recommend that you enable the Kibana node.
	KibanaConfiguration *KibanaNodeConfiguration `json:"kibanaConfiguration,omitempty" xml:"kibanaConfiguration,omitempty"`
	// The configuration of the dedicated master node.
	//
	// > In the China (Beijing), China (Shanghai), China (Hangzhou), and China (Shenzhen) regions, when you call the createInstance operation to create an instance with a next-generation cloud disk-based dedicated master node, you must specify the instance family with the `.new` suffix, such as elasticsearch.sn1ne.large.new.
	MasterConfiguration *MasterNodeConfiguration `json:"masterConfiguration,omitempty" xml:"masterConfiguration,omitempty"`
	// The network configuration.
	//
	// > You cannot specify an IP address whitelist when creating an instance.
	//
	// This parameter is required.
	NetworkConfig *NetworkConfig `json:"networkConfig,omitempty" xml:"networkConfig,omitempty"`
	// The number of data nodes. Valid values: 2 to 50.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3
	NodeAmount *int32 `json:"nodeAmount,omitempty" xml:"nodeAmount,omitempty"`
	// The configuration of the data node.
	//
	// > In the China (Beijing), China (Shanghai), China (Hangzhou), and China (Shenzhen) regions, when you call the createInstance operation to create an instance with a next-generation cloud disk-based data node, you must specify the instance family with the `.new` suffix, such as elasticsearch.sn1ne.large.new.
	NodeSpec *NodeSpec `json:"nodeSpec,omitempty" xml:"nodeSpec,omitempty"`
	// The billing details of the subscription instance. This parameter is required when you create a subscription instance.
	PaymentInfo *PaymentInfo `json:"paymentInfo,omitempty" xml:"paymentInfo,omitempty"`
	// The billing method. Valid values:
	//
	// - postpaid: pay-as-you-go billing method
	//
	// - prepaid: subscription
	//
	// example:
	//
	// postpaid
	PaymentType *string `json:"paymentType,omitempty" xml:"paymentType,omitempty"`
	// The ID of the resource group to which the instance belongs.
	//
	// example:
	//
	// rg-aekzu7tsu4n****
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The configuration of the search node. This parameter is supported only for instances that use the AI engine.
	SearchNodeConfiguration *SearchNodeConfiguration `json:"searchNodeConfiguration,omitempty" xml:"searchNodeConfiguration,omitempty"`
	// The instance label group.
	Tags []*CreateInstanceRequestTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The configuration of the warm data node.
	WarmNodeConfiguration *WarmNodeConfiguration `json:"warmNodeConfiguration,omitempty" xml:"warmNodeConfiguration,omitempty"`
	// The number of zones for the instance. Valid values: 1, 2, and 3. Default value: 1.
	//
	// example:
	//
	// 2
	ZoneCount *int32 `json:"zoneCount,omitempty" xml:"zoneCount,omitempty"`
	// Ensures the idempotence of the request. The value is generated by the client and must be unique across different requests. The value can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3FF****
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateInstanceRequest) GoString() string {
	return s.String()
}

func (s *CreateInstanceRequest) GetClientNodeConfiguration() *ClientNodeConfiguration {
	return s.ClientNodeConfiguration
}

func (s *CreateInstanceRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateInstanceRequest) GetElasticDataNodeConfiguration() *ElasticDataNodeConfiguration {
	return s.ElasticDataNodeConfiguration
}

func (s *CreateInstanceRequest) GetEsAdminPassword() *string {
	return s.EsAdminPassword
}

func (s *CreateInstanceRequest) GetEsVersion() *string {
	return s.EsVersion
}

func (s *CreateInstanceRequest) GetIndexNodeConfiguration() *IndexNodeConfiguration {
	return s.IndexNodeConfiguration
}

func (s *CreateInstanceRequest) GetInstanceCategory() *string {
	return s.InstanceCategory
}

func (s *CreateInstanceRequest) GetKibanaConfiguration() *KibanaNodeConfiguration {
	return s.KibanaConfiguration
}

func (s *CreateInstanceRequest) GetMasterConfiguration() *MasterNodeConfiguration {
	return s.MasterConfiguration
}

func (s *CreateInstanceRequest) GetNetworkConfig() *NetworkConfig {
	return s.NetworkConfig
}

func (s *CreateInstanceRequest) GetNodeAmount() *int32 {
	return s.NodeAmount
}

func (s *CreateInstanceRequest) GetNodeSpec() *NodeSpec {
	return s.NodeSpec
}

func (s *CreateInstanceRequest) GetPaymentInfo() *PaymentInfo {
	return s.PaymentInfo
}

func (s *CreateInstanceRequest) GetPaymentType() *string {
	return s.PaymentType
}

func (s *CreateInstanceRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateInstanceRequest) GetSearchNodeConfiguration() *SearchNodeConfiguration {
	return s.SearchNodeConfiguration
}

func (s *CreateInstanceRequest) GetTags() []*CreateInstanceRequestTags {
	return s.Tags
}

func (s *CreateInstanceRequest) GetWarmNodeConfiguration() *WarmNodeConfiguration {
	return s.WarmNodeConfiguration
}

func (s *CreateInstanceRequest) GetZoneCount() *int32 {
	return s.ZoneCount
}

func (s *CreateInstanceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateInstanceRequest) SetClientNodeConfiguration(v *ClientNodeConfiguration) *CreateInstanceRequest {
	s.ClientNodeConfiguration = v
	return s
}

func (s *CreateInstanceRequest) SetDescription(v string) *CreateInstanceRequest {
	s.Description = &v
	return s
}

func (s *CreateInstanceRequest) SetElasticDataNodeConfiguration(v *ElasticDataNodeConfiguration) *CreateInstanceRequest {
	s.ElasticDataNodeConfiguration = v
	return s
}

func (s *CreateInstanceRequest) SetEsAdminPassword(v string) *CreateInstanceRequest {
	s.EsAdminPassword = &v
	return s
}

func (s *CreateInstanceRequest) SetEsVersion(v string) *CreateInstanceRequest {
	s.EsVersion = &v
	return s
}

func (s *CreateInstanceRequest) SetIndexNodeConfiguration(v *IndexNodeConfiguration) *CreateInstanceRequest {
	s.IndexNodeConfiguration = v
	return s
}

func (s *CreateInstanceRequest) SetInstanceCategory(v string) *CreateInstanceRequest {
	s.InstanceCategory = &v
	return s
}

func (s *CreateInstanceRequest) SetKibanaConfiguration(v *KibanaNodeConfiguration) *CreateInstanceRequest {
	s.KibanaConfiguration = v
	return s
}

func (s *CreateInstanceRequest) SetMasterConfiguration(v *MasterNodeConfiguration) *CreateInstanceRequest {
	s.MasterConfiguration = v
	return s
}

func (s *CreateInstanceRequest) SetNetworkConfig(v *NetworkConfig) *CreateInstanceRequest {
	s.NetworkConfig = v
	return s
}

func (s *CreateInstanceRequest) SetNodeAmount(v int32) *CreateInstanceRequest {
	s.NodeAmount = &v
	return s
}

func (s *CreateInstanceRequest) SetNodeSpec(v *NodeSpec) *CreateInstanceRequest {
	s.NodeSpec = v
	return s
}

func (s *CreateInstanceRequest) SetPaymentInfo(v *PaymentInfo) *CreateInstanceRequest {
	s.PaymentInfo = v
	return s
}

func (s *CreateInstanceRequest) SetPaymentType(v string) *CreateInstanceRequest {
	s.PaymentType = &v
	return s
}

func (s *CreateInstanceRequest) SetResourceGroupId(v string) *CreateInstanceRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateInstanceRequest) SetSearchNodeConfiguration(v *SearchNodeConfiguration) *CreateInstanceRequest {
	s.SearchNodeConfiguration = v
	return s
}

func (s *CreateInstanceRequest) SetTags(v []*CreateInstanceRequestTags) *CreateInstanceRequest {
	s.Tags = v
	return s
}

func (s *CreateInstanceRequest) SetWarmNodeConfiguration(v *WarmNodeConfiguration) *CreateInstanceRequest {
	s.WarmNodeConfiguration = v
	return s
}

func (s *CreateInstanceRequest) SetZoneCount(v int32) *CreateInstanceRequest {
	s.ZoneCount = &v
	return s
}

func (s *CreateInstanceRequest) SetClientToken(v string) *CreateInstanceRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateInstanceRequest) Validate() error {
	if s.ClientNodeConfiguration != nil {
		if err := s.ClientNodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.ElasticDataNodeConfiguration != nil {
		if err := s.ElasticDataNodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.IndexNodeConfiguration != nil {
		if err := s.IndexNodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.KibanaConfiguration != nil {
		if err := s.KibanaConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.MasterConfiguration != nil {
		if err := s.MasterConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.NetworkConfig != nil {
		if err := s.NetworkConfig.Validate(); err != nil {
			return err
		}
	}
	if s.NodeSpec != nil {
		if err := s.NodeSpec.Validate(); err != nil {
			return err
		}
	}
	if s.PaymentInfo != nil {
		if err := s.PaymentInfo.Validate(); err != nil {
			return err
		}
	}
	if s.SearchNodeConfiguration != nil {
		if err := s.SearchNodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.WarmNodeConfiguration != nil {
		if err := s.WarmNodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateInstanceRequestTags struct {
	// The key of the tag.
	//
	// example:
	//
	// KeyTest
	TagKey *string `json:"tagKey,omitempty" xml:"tagKey,omitempty"`
	// The value of the tag.
	//
	// example:
	//
	// KeyValue
	TagValue *string `json:"tagValue,omitempty" xml:"tagValue,omitempty"`
}

func (s CreateInstanceRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateInstanceRequestTags) GoString() string {
	return s.String()
}

func (s *CreateInstanceRequestTags) GetTagKey() *string {
	return s.TagKey
}

func (s *CreateInstanceRequestTags) GetTagValue() *string {
	return s.TagValue
}

func (s *CreateInstanceRequestTags) SetTagKey(v string) *CreateInstanceRequestTags {
	s.TagKey = &v
	return s
}

func (s *CreateInstanceRequestTags) SetTagValue(v string) *CreateInstanceRequestTags {
	s.TagValue = &v
	return s
}

func (s *CreateInstanceRequestTags) Validate() error {
	return dara.Validate(s)
}
