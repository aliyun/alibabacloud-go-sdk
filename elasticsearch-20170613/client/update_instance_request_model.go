// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientNodeConfiguration(v *ClientNodeConfiguration) *UpdateInstanceRequest
	GetClientNodeConfiguration() *ClientNodeConfiguration
	SetElasticDataNodeConfiguration(v *ElasticDataNodeConfiguration) *UpdateInstanceRequest
	GetElasticDataNodeConfiguration() *ElasticDataNodeConfiguration
	SetIndexNodeConfiguration(v *IndexNodeConfiguration) *UpdateInstanceRequest
	GetIndexNodeConfiguration() *IndexNodeConfiguration
	SetInstanceCategory(v string) *UpdateInstanceRequest
	GetInstanceCategory() *string
	SetKibanaConfiguration(v *KibanaNodeConfiguration) *UpdateInstanceRequest
	GetKibanaConfiguration() *KibanaNodeConfiguration
	SetMasterConfiguration(v *MasterNodeConfiguration) *UpdateInstanceRequest
	GetMasterConfiguration() *MasterNodeConfiguration
	SetNodeAmount(v int32) *UpdateInstanceRequest
	GetNodeAmount() *int32
	SetNodeSpec(v *NodeSpec) *UpdateInstanceRequest
	GetNodeSpec() *NodeSpec
	SetSearchNodeConfiguration(v *SearchNodeConfiguration) *UpdateInstanceRequest
	GetSearchNodeConfiguration() *SearchNodeConfiguration
	SetUpdateType(v string) *UpdateInstanceRequest
	GetUpdateType() *string
	SetWarmNodeConfiguration(v *WarmNodeConfiguration) *UpdateInstanceRequest
	GetWarmNodeConfiguration() *WarmNodeConfiguration
	SetClientToken(v string) *UpdateInstanceRequest
	GetClientToken() *string
	SetForce(v bool) *UpdateInstanceRequest
	GetForce() *bool
	SetOrderActionType(v string) *UpdateInstanceRequest
	GetOrderActionType() *string
}

type UpdateInstanceRequest struct {
	// The client node configuration.
	ClientNodeConfiguration *ClientNodeConfiguration `json:"clientNodeConfiguration,omitempty" xml:"clientNodeConfiguration,omitempty"`
	// The elastic node configuration.
	ElasticDataNodeConfiguration *ElasticDataNodeConfiguration `json:"elasticDataNodeConfiguration,omitempty" xml:"elasticDataNodeConfiguration,omitempty"`
	// The index node configuration. This configuration is supported only by AI engine instances.
	IndexNodeConfiguration *IndexNodeConfiguration `json:"indexNodeConfiguration,omitempty" xml:"indexNodeConfiguration,omitempty"`
	// The edition. Valid values:
	//
	// - x-pack: Commercial Edition.
	//
	// - advanced: Advanced Edition.
	//
	// - IS: Advanced Edition with Indexing Service enabled.
	//
	// - community: Basic Edition.
	//
	// > To create an Advanced Edition instance with OpenStore enabled, you must also enable Indexing Service.
	//
	// example:
	//
	// advanced
	InstanceCategory *string `json:"instanceCategory,omitempty" xml:"instanceCategory,omitempty"`
	// The Kibana node configuration.
	KibanaConfiguration *KibanaNodeConfiguration `json:"kibanaConfiguration,omitempty" xml:"kibanaConfiguration,omitempty"`
	// The dedicated master node configuration.
	MasterConfiguration *MasterNodeConfiguration `json:"masterConfiguration,omitempty" xml:"masterConfiguration,omitempty"`
	// The number of nodes.
	//
	// example:
	//
	// 3
	NodeAmount *int32 `json:"nodeAmount,omitempty" xml:"nodeAmount,omitempty"`
	// The data node configuration.
	NodeSpec *NodeSpec `json:"nodeSpec,omitempty" xml:"nodeSpec,omitempty"`
	// The search node configuration. This configuration is supported only by AI engine instances.
	SearchNodeConfiguration *SearchNodeConfiguration `json:"searchNodeConfiguration,omitempty" xml:"searchNodeConfiguration,omitempty"`
	// The update type. Valid values:
	//
	// - normal: in-place update.
	//
	// - blue_green: blue-green update.
	//
	// example:
	//
	// blue_green
	UpdateType *string `json:"updateType,omitempty" xml:"updateType,omitempty"`
	// The warm data node configuration.
	WarmNodeConfiguration *WarmNodeConfiguration `json:"warmNodeConfiguration,omitempty" xml:"warmNodeConfiguration,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3FF****
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// Specifies whether to forcibly restart the cluster. Valid values:
	//
	// - true: yes.
	//
	// - false: no. Default value.
	//
	// example:
	//
	// false
	Force *bool `json:"force,omitempty" xml:"force,omitempty"`
	// The configuration change type. Valid values:
	//
	// - upgrade: upgrades the configuration. Default value.
	//
	// - downgrade: downgrades the configuration.
	//
	// example:
	//
	// upgrade
	OrderActionType *string `json:"orderActionType,omitempty" xml:"orderActionType,omitempty"`
}

func (s UpdateInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateInstanceRequest) GoString() string {
	return s.String()
}

func (s *UpdateInstanceRequest) GetClientNodeConfiguration() *ClientNodeConfiguration {
	return s.ClientNodeConfiguration
}

func (s *UpdateInstanceRequest) GetElasticDataNodeConfiguration() *ElasticDataNodeConfiguration {
	return s.ElasticDataNodeConfiguration
}

func (s *UpdateInstanceRequest) GetIndexNodeConfiguration() *IndexNodeConfiguration {
	return s.IndexNodeConfiguration
}

func (s *UpdateInstanceRequest) GetInstanceCategory() *string {
	return s.InstanceCategory
}

func (s *UpdateInstanceRequest) GetKibanaConfiguration() *KibanaNodeConfiguration {
	return s.KibanaConfiguration
}

func (s *UpdateInstanceRequest) GetMasterConfiguration() *MasterNodeConfiguration {
	return s.MasterConfiguration
}

func (s *UpdateInstanceRequest) GetNodeAmount() *int32 {
	return s.NodeAmount
}

func (s *UpdateInstanceRequest) GetNodeSpec() *NodeSpec {
	return s.NodeSpec
}

func (s *UpdateInstanceRequest) GetSearchNodeConfiguration() *SearchNodeConfiguration {
	return s.SearchNodeConfiguration
}

func (s *UpdateInstanceRequest) GetUpdateType() *string {
	return s.UpdateType
}

func (s *UpdateInstanceRequest) GetWarmNodeConfiguration() *WarmNodeConfiguration {
	return s.WarmNodeConfiguration
}

func (s *UpdateInstanceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateInstanceRequest) GetForce() *bool {
	return s.Force
}

func (s *UpdateInstanceRequest) GetOrderActionType() *string {
	return s.OrderActionType
}

func (s *UpdateInstanceRequest) SetClientNodeConfiguration(v *ClientNodeConfiguration) *UpdateInstanceRequest {
	s.ClientNodeConfiguration = v
	return s
}

func (s *UpdateInstanceRequest) SetElasticDataNodeConfiguration(v *ElasticDataNodeConfiguration) *UpdateInstanceRequest {
	s.ElasticDataNodeConfiguration = v
	return s
}

func (s *UpdateInstanceRequest) SetIndexNodeConfiguration(v *IndexNodeConfiguration) *UpdateInstanceRequest {
	s.IndexNodeConfiguration = v
	return s
}

func (s *UpdateInstanceRequest) SetInstanceCategory(v string) *UpdateInstanceRequest {
	s.InstanceCategory = &v
	return s
}

func (s *UpdateInstanceRequest) SetKibanaConfiguration(v *KibanaNodeConfiguration) *UpdateInstanceRequest {
	s.KibanaConfiguration = v
	return s
}

func (s *UpdateInstanceRequest) SetMasterConfiguration(v *MasterNodeConfiguration) *UpdateInstanceRequest {
	s.MasterConfiguration = v
	return s
}

func (s *UpdateInstanceRequest) SetNodeAmount(v int32) *UpdateInstanceRequest {
	s.NodeAmount = &v
	return s
}

func (s *UpdateInstanceRequest) SetNodeSpec(v *NodeSpec) *UpdateInstanceRequest {
	s.NodeSpec = v
	return s
}

func (s *UpdateInstanceRequest) SetSearchNodeConfiguration(v *SearchNodeConfiguration) *UpdateInstanceRequest {
	s.SearchNodeConfiguration = v
	return s
}

func (s *UpdateInstanceRequest) SetUpdateType(v string) *UpdateInstanceRequest {
	s.UpdateType = &v
	return s
}

func (s *UpdateInstanceRequest) SetWarmNodeConfiguration(v *WarmNodeConfiguration) *UpdateInstanceRequest {
	s.WarmNodeConfiguration = v
	return s
}

func (s *UpdateInstanceRequest) SetClientToken(v string) *UpdateInstanceRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateInstanceRequest) SetForce(v bool) *UpdateInstanceRequest {
	s.Force = &v
	return s
}

func (s *UpdateInstanceRequest) SetOrderActionType(v string) *UpdateInstanceRequest {
	s.OrderActionType = &v
	return s
}

func (s *UpdateInstanceRequest) Validate() error {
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
	if s.NodeSpec != nil {
		if err := s.NodeSpec.Validate(); err != nil {
			return err
		}
	}
	if s.SearchNodeConfiguration != nil {
		if err := s.SearchNodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.WarmNodeConfiguration != nil {
		if err := s.WarmNodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}
