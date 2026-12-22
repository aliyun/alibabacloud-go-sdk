// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationConfigs(v []*ApplicationConfig) *RunClusterRequest
	GetApplicationConfigs() []*ApplicationConfig
	SetApplications(v []*Application) *RunClusterRequest
	GetApplications() []*Application
	SetBootstrapScripts(v []*Script) *RunClusterRequest
	GetBootstrapScripts() []*Script
	SetClientToken(v string) *RunClusterRequest
	GetClientToken() *string
	SetClusterName(v string) *RunClusterRequest
	GetClusterName() *string
	SetClusterType(v string) *RunClusterRequest
	GetClusterType() *string
	SetDeletionProtection(v bool) *RunClusterRequest
	GetDeletionProtection() *bool
	SetDeployMode(v string) *RunClusterRequest
	GetDeployMode() *string
	SetDescription(v string) *RunClusterRequest
	GetDescription() *string
	SetNodeAttributes(v *NodeAttributes) *RunClusterRequest
	GetNodeAttributes() *NodeAttributes
	SetNodeGroups(v []*NodeGroupConfig) *RunClusterRequest
	GetNodeGroups() []*NodeGroupConfig
	SetPaymentType(v string) *RunClusterRequest
	GetPaymentType() *string
	SetPromotions(v []*Promotion) *RunClusterRequest
	GetPromotions() []*Promotion
	SetRegionId(v string) *RunClusterRequest
	GetRegionId() *string
	SetReleaseVersion(v string) *RunClusterRequest
	GetReleaseVersion() *string
	SetResourceGroupId(v string) *RunClusterRequest
	GetResourceGroupId() *string
	SetSecurityMode(v string) *RunClusterRequest
	GetSecurityMode() *string
	SetSubscriptionConfig(v *SubscriptionConfig) *RunClusterRequest
	GetSubscriptionConfig() *SubscriptionConfig
	SetTags(v []*Tag) *RunClusterRequest
	GetTags() []*Tag
}

type RunClusterRequest struct {
	// The application configurations. The array element count N ranges from 1 to 1000.
	ApplicationConfigs []*ApplicationConfig `json:"ApplicationConfigs,omitempty" xml:"ApplicationConfigs,omitempty" type:"Repeated"`
	// The list of applications. The array element count N ranges from 1 to 100.
	//
	// This parameter is required.
	Applications []*Application `json:"Applications,omitempty" xml:"Applications,omitempty" type:"Repeated"`
	// The bootstrap script array. The array element count N ranges from 1 to 10.
	BootstrapScripts []*Script `json:"BootstrapScripts,omitempty" xml:"BootstrapScripts,omitempty" type:"Repeated"`
	// The client token for idempotence. Calls with the same client token return the same result, and a maximum of one cluster is created for the same client token.
	//
	// example:
	//
	// A7D960FA-6DBA-5E07-8746-A63E3E4D****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The cluster name. The name must be 1 to 128 characters in length. It must start with a letter or a Chinese character and cannot start with http:// or https://. It can contain Chinese characters, English letters, digits, colons (:), underscores (_), periods (.), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// emrtest
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The cluster type. Valid values:
	//
	// - DATALAKE: new data lake
	//
	// - OLAP: data analytics
	//
	// - DATAFLOW: real-time data streaming
	//
	// - DATASERVING: data serving
	//
	// - CUSTOM: custom colocation cluster
	//
	// - HADOOP: legacy data lake (deprecated, use the new data lake)
	//
	// If you create an EMR cluster for the first time after 17:00 on December 19, 2022 (UTC+8), you cannot select the HADOOP, DATA_SCIENCE, PRESTO, or ZOOKEEPER cluster type.
	//
	// This parameter is required.
	//
	// example:
	//
	// DATALAKE
	ClusterType *string `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	// Specifies whether to enable deletion protection for the cluster. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DeletionProtection *bool `json:"DeletionProtection,omitempty" xml:"DeletionProtection,omitempty"`
	// The application deployment mode in the cluster. Valid values:
	//
	// - NORMAL (default): Non-high-availability deployment. The cluster has one master node.
	//
	// - HA: High-availability deployment. High-availability deployment requires at least three master nodes.
	//
	// example:
	//
	// HA
	DeployMode *string `json:"DeployMode,omitempty" xml:"DeployMode,omitempty"`
	// The cluster description.
	//
	// example:
	//
	// Emr cluster for ETL
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The node attributes. This parameter specifies the basic attributes of all ECS nodes in the cluster.
	NodeAttributes *NodeAttributes `json:"NodeAttributes,omitempty" xml:"NodeAttributes,omitempty"`
	// The node group configuration array. The array element count N ranges from 1 to 100.
	//
	// This parameter is required.
	NodeGroups []*NodeGroupConfig `json:"NodeGroups,omitempty" xml:"NodeGroups,omitempty" type:"Repeated"`
	// The billing method. Valid values:
	//
	// - PayAsYouGo: pay-as-you-go
	//
	// - Subscription: subscription
	//
	// Default value: PayAsYouGo.
	//
	// example:
	//
	// PayAsYouGo
	PaymentType *string `json:"PaymentType,omitempty" xml:"PaymentType,omitempty"`
	// The list of coupons. The array element count N ranges from 1 to 100.
	Promotions []*Promotion `json:"Promotions,omitempty" xml:"Promotions,omitempty" type:"Repeated"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The EMR release version. You can view the EMR release versions on the EMR cluster buy page.
	//
	// This parameter is required.
	//
	// example:
	//
	// EMR-5.16.0
	ReleaseVersion *string `json:"ReleaseVersion,omitempty" xml:"ReleaseVersion,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-acfmzabjyop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The Kerberos security mode of the cluster. Valid values:
	//
	// - NORMAL (default): Normal mode. Safe mode is not enabled.
	//
	// - KERBEROS: Safe mode. Safe mode is enabled.
	//
	// example:
	//
	// NORMAL
	SecurityMode *string `json:"SecurityMode,omitempty" xml:"SecurityMode,omitempty"`
	// The subscription configuration. This parameter is required when PaymentType is set to Subscription.
	SubscriptionConfig *SubscriptionConfig `json:"SubscriptionConfig,omitempty" xml:"SubscriptionConfig,omitempty"`
	// The tags. Valid values of N: 0 to 20.
	Tags []*Tag `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s RunClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s RunClusterRequest) GoString() string {
	return s.String()
}

func (s *RunClusterRequest) GetApplicationConfigs() []*ApplicationConfig {
	return s.ApplicationConfigs
}

func (s *RunClusterRequest) GetApplications() []*Application {
	return s.Applications
}

func (s *RunClusterRequest) GetBootstrapScripts() []*Script {
	return s.BootstrapScripts
}

func (s *RunClusterRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RunClusterRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *RunClusterRequest) GetClusterType() *string {
	return s.ClusterType
}

func (s *RunClusterRequest) GetDeletionProtection() *bool {
	return s.DeletionProtection
}

func (s *RunClusterRequest) GetDeployMode() *string {
	return s.DeployMode
}

func (s *RunClusterRequest) GetDescription() *string {
	return s.Description
}

func (s *RunClusterRequest) GetNodeAttributes() *NodeAttributes {
	return s.NodeAttributes
}

func (s *RunClusterRequest) GetNodeGroups() []*NodeGroupConfig {
	return s.NodeGroups
}

func (s *RunClusterRequest) GetPaymentType() *string {
	return s.PaymentType
}

func (s *RunClusterRequest) GetPromotions() []*Promotion {
	return s.Promotions
}

func (s *RunClusterRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RunClusterRequest) GetReleaseVersion() *string {
	return s.ReleaseVersion
}

func (s *RunClusterRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *RunClusterRequest) GetSecurityMode() *string {
	return s.SecurityMode
}

func (s *RunClusterRequest) GetSubscriptionConfig() *SubscriptionConfig {
	return s.SubscriptionConfig
}

func (s *RunClusterRequest) GetTags() []*Tag {
	return s.Tags
}

func (s *RunClusterRequest) SetApplicationConfigs(v []*ApplicationConfig) *RunClusterRequest {
	s.ApplicationConfigs = v
	return s
}

func (s *RunClusterRequest) SetApplications(v []*Application) *RunClusterRequest {
	s.Applications = v
	return s
}

func (s *RunClusterRequest) SetBootstrapScripts(v []*Script) *RunClusterRequest {
	s.BootstrapScripts = v
	return s
}

func (s *RunClusterRequest) SetClientToken(v string) *RunClusterRequest {
	s.ClientToken = &v
	return s
}

func (s *RunClusterRequest) SetClusterName(v string) *RunClusterRequest {
	s.ClusterName = &v
	return s
}

func (s *RunClusterRequest) SetClusterType(v string) *RunClusterRequest {
	s.ClusterType = &v
	return s
}

func (s *RunClusterRequest) SetDeletionProtection(v bool) *RunClusterRequest {
	s.DeletionProtection = &v
	return s
}

func (s *RunClusterRequest) SetDeployMode(v string) *RunClusterRequest {
	s.DeployMode = &v
	return s
}

func (s *RunClusterRequest) SetDescription(v string) *RunClusterRequest {
	s.Description = &v
	return s
}

func (s *RunClusterRequest) SetNodeAttributes(v *NodeAttributes) *RunClusterRequest {
	s.NodeAttributes = v
	return s
}

func (s *RunClusterRequest) SetNodeGroups(v []*NodeGroupConfig) *RunClusterRequest {
	s.NodeGroups = v
	return s
}

func (s *RunClusterRequest) SetPaymentType(v string) *RunClusterRequest {
	s.PaymentType = &v
	return s
}

func (s *RunClusterRequest) SetPromotions(v []*Promotion) *RunClusterRequest {
	s.Promotions = v
	return s
}

func (s *RunClusterRequest) SetRegionId(v string) *RunClusterRequest {
	s.RegionId = &v
	return s
}

func (s *RunClusterRequest) SetReleaseVersion(v string) *RunClusterRequest {
	s.ReleaseVersion = &v
	return s
}

func (s *RunClusterRequest) SetResourceGroupId(v string) *RunClusterRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *RunClusterRequest) SetSecurityMode(v string) *RunClusterRequest {
	s.SecurityMode = &v
	return s
}

func (s *RunClusterRequest) SetSubscriptionConfig(v *SubscriptionConfig) *RunClusterRequest {
	s.SubscriptionConfig = v
	return s
}

func (s *RunClusterRequest) SetTags(v []*Tag) *RunClusterRequest {
	s.Tags = v
	return s
}

func (s *RunClusterRequest) Validate() error {
	if s.ApplicationConfigs != nil {
		for _, item := range s.ApplicationConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Applications != nil {
		for _, item := range s.Applications {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.BootstrapScripts != nil {
		for _, item := range s.BootstrapScripts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.NodeAttributes != nil {
		if err := s.NodeAttributes.Validate(); err != nil {
			return err
		}
	}
	if s.NodeGroups != nil {
		for _, item := range s.NodeGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Promotions != nil {
		for _, item := range s.Promotions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SubscriptionConfig != nil {
		if err := s.SubscriptionConfig.Validate(); err != nil {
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
	return nil
}
