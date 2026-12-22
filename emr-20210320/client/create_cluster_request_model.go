// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationConfigs(v []*ApplicationConfig) *CreateClusterRequest
	GetApplicationConfigs() []*ApplicationConfig
	SetApplications(v []*Application) *CreateClusterRequest
	GetApplications() []*Application
	SetBootstrapScripts(v []*Script) *CreateClusterRequest
	GetBootstrapScripts() []*Script
	SetClientToken(v string) *CreateClusterRequest
	GetClientToken() *string
	SetClusterName(v string) *CreateClusterRequest
	GetClusterName() *string
	SetClusterType(v string) *CreateClusterRequest
	GetClusterType() *string
	SetDeletionProtection(v bool) *CreateClusterRequest
	GetDeletionProtection() *bool
	SetDeployMode(v string) *CreateClusterRequest
	GetDeployMode() *string
	SetDescription(v string) *CreateClusterRequest
	GetDescription() *string
	SetNodeAttributes(v *NodeAttributes) *CreateClusterRequest
	GetNodeAttributes() *NodeAttributes
	SetNodeGroups(v []*NodeGroupConfig) *CreateClusterRequest
	GetNodeGroups() []*NodeGroupConfig
	SetPaymentType(v string) *CreateClusterRequest
	GetPaymentType() *string
	SetRegionId(v string) *CreateClusterRequest
	GetRegionId() *string
	SetReleaseVersion(v string) *CreateClusterRequest
	GetReleaseVersion() *string
	SetResourceGroupId(v string) *CreateClusterRequest
	GetResourceGroupId() *string
	SetSecurityMode(v string) *CreateClusterRequest
	GetSecurityMode() *string
	SetSubscriptionConfig(v *SubscriptionConfig) *CreateClusterRequest
	GetSubscriptionConfig() *SubscriptionConfig
	SetTags(v []*Tag) *CreateClusterRequest
	GetTags() []*Tag
}

type CreateClusterRequest struct {
	// The application configurations. Valid values for the number of array elements N: 1 to 1000.
	ApplicationConfigs []*ApplicationConfig `json:"ApplicationConfigs,omitempty" xml:"ApplicationConfigs,omitempty" type:"Repeated"`
	// The application list. Valid values for the number of array elements N: 1 to 100.
	//
	// This parameter is required.
	Applications []*Application `json:"Applications,omitempty" xml:"Applications,omitempty" type:"Repeated"`
	// The bootstrap script array. Valid values for the number of array elements N: 1 to 10.
	BootstrapScripts []*Script `json:"BootstrapScripts,omitempty" xml:"BootstrapScripts,omitempty" type:"Repeated"`
	// The client token for idempotence. Calls with the same client token return the same result. A maximum of one cluster can be created for each client token.
	//
	// example:
	//
	// A7D960FA-6DBA-5E07-8746-A63E3E4D****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The cluster name. The name must be 1 to 128 characters in length. It must start with a letter or a Chinese character and cannot start with http:// or https://. It can contain Chinese characters, letters, digits, colons (:), underscores (_), periods (.), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// emrtest
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The cluster type. Valid values:
	//
	// - DATALAKE: new data lake.
	//
	// - OLAP: data analytics.
	//
	// - DATAFLOW: real-time data streaming.
	//
	// - DATASERVING: data service.
	//
	// - CUSTOM: custom colocation cluster.
	//
	// - HADOOP: legacy data lake. We recommend that you use the new data lake instead.
	//
	// If you create an E-MapReduce (EMR) cluster for the first time after 17:00:00 on December 19, 2022 (UTC+8), you cannot select the HADOOP, DATA_SCIENCE, PRESTO, or ZOOKEEPER cluster type.
	//
	// This parameter is required.
	//
	// example:
	//
	// DATALAKE
	ClusterType *string `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	// Specifies whether to enable deletion protection for the cluster. Valid values:
	//
	// - true: enables deletion protection.
	//
	// - false: disables deletion protection.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DeletionProtection *bool `json:"DeletionProtection,omitempty" xml:"DeletionProtection,omitempty"`
	// The application deployment mode in the cluster. Valid values:
	//
	// - NORMAL: non-high-availability deployment. The cluster has one master node.
	//
	// - HA: high-availability deployment. High-availability deployment requires at least three master nodes.
	//
	// Default value: NORMAL.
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
	// The node attributes. The basic attributes of all Elastic Compute Service (ECS) nodes in the cluster.
	//
	// This parameter is required.
	NodeAttributes *NodeAttributes `json:"NodeAttributes,omitempty" xml:"NodeAttributes,omitempty"`
	// The node group configuration array. Valid values for the number of array elements N: 1 to 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"NodeGroupType":"CORE","NodeGroupName":"core-1","NodeCount":3,"InstanceTypes":["ecs.g7.2xlarge"]}]
	NodeGroups []*NodeGroupConfig `json:"NodeGroups,omitempty" xml:"NodeGroups,omitempty" type:"Repeated"`
	// The billing method. Valid values:
	//
	// - PayAsYouGo: pay-as-you-go.
	//
	// - Subscription: subscription.
	//
	// Default value: PayAsYouGo.
	//
	// example:
	//
	// PayAsYouGo
	PaymentType *string `json:"PaymentType,omitempty" xml:"PaymentType,omitempty"`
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
	// The Kerberos safe mode of the cluster. Valid values:
	//
	// - NORMAL: normal pattern. Kerberos is disabled.
	//
	// - KERBEROS: Kerberos pattern. Kerberos is enabled.
	//
	// Default value: NORMAL.
	//
	// example:
	//
	// NORMAL
	SecurityMode *string `json:"SecurityMode,omitempty" xml:"SecurityMode,omitempty"`
	// The subscription configuration. This parameter is required when PaymentType is set to Subscription.
	SubscriptionConfig *SubscriptionConfig `json:"SubscriptionConfig,omitempty" xml:"SubscriptionConfig,omitempty"`
	// The tags. Valid values of N: 0 to 20.
	//
	// example:
	//
	// [{"Key":"department","Value":"IT"}]
	Tags []*Tag `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s CreateClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequest) GoString() string {
	return s.String()
}

func (s *CreateClusterRequest) GetApplicationConfigs() []*ApplicationConfig {
	return s.ApplicationConfigs
}

func (s *CreateClusterRequest) GetApplications() []*Application {
	return s.Applications
}

func (s *CreateClusterRequest) GetBootstrapScripts() []*Script {
	return s.BootstrapScripts
}

func (s *CreateClusterRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateClusterRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *CreateClusterRequest) GetClusterType() *string {
	return s.ClusterType
}

func (s *CreateClusterRequest) GetDeletionProtection() *bool {
	return s.DeletionProtection
}

func (s *CreateClusterRequest) GetDeployMode() *string {
	return s.DeployMode
}

func (s *CreateClusterRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateClusterRequest) GetNodeAttributes() *NodeAttributes {
	return s.NodeAttributes
}

func (s *CreateClusterRequest) GetNodeGroups() []*NodeGroupConfig {
	return s.NodeGroups
}

func (s *CreateClusterRequest) GetPaymentType() *string {
	return s.PaymentType
}

func (s *CreateClusterRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateClusterRequest) GetReleaseVersion() *string {
	return s.ReleaseVersion
}

func (s *CreateClusterRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateClusterRequest) GetSecurityMode() *string {
	return s.SecurityMode
}

func (s *CreateClusterRequest) GetSubscriptionConfig() *SubscriptionConfig {
	return s.SubscriptionConfig
}

func (s *CreateClusterRequest) GetTags() []*Tag {
	return s.Tags
}

func (s *CreateClusterRequest) SetApplicationConfigs(v []*ApplicationConfig) *CreateClusterRequest {
	s.ApplicationConfigs = v
	return s
}

func (s *CreateClusterRequest) SetApplications(v []*Application) *CreateClusterRequest {
	s.Applications = v
	return s
}

func (s *CreateClusterRequest) SetBootstrapScripts(v []*Script) *CreateClusterRequest {
	s.BootstrapScripts = v
	return s
}

func (s *CreateClusterRequest) SetClientToken(v string) *CreateClusterRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateClusterRequest) SetClusterName(v string) *CreateClusterRequest {
	s.ClusterName = &v
	return s
}

func (s *CreateClusterRequest) SetClusterType(v string) *CreateClusterRequest {
	s.ClusterType = &v
	return s
}

func (s *CreateClusterRequest) SetDeletionProtection(v bool) *CreateClusterRequest {
	s.DeletionProtection = &v
	return s
}

func (s *CreateClusterRequest) SetDeployMode(v string) *CreateClusterRequest {
	s.DeployMode = &v
	return s
}

func (s *CreateClusterRequest) SetDescription(v string) *CreateClusterRequest {
	s.Description = &v
	return s
}

func (s *CreateClusterRequest) SetNodeAttributes(v *NodeAttributes) *CreateClusterRequest {
	s.NodeAttributes = v
	return s
}

func (s *CreateClusterRequest) SetNodeGroups(v []*NodeGroupConfig) *CreateClusterRequest {
	s.NodeGroups = v
	return s
}

func (s *CreateClusterRequest) SetPaymentType(v string) *CreateClusterRequest {
	s.PaymentType = &v
	return s
}

func (s *CreateClusterRequest) SetRegionId(v string) *CreateClusterRequest {
	s.RegionId = &v
	return s
}

func (s *CreateClusterRequest) SetReleaseVersion(v string) *CreateClusterRequest {
	s.ReleaseVersion = &v
	return s
}

func (s *CreateClusterRequest) SetResourceGroupId(v string) *CreateClusterRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateClusterRequest) SetSecurityMode(v string) *CreateClusterRequest {
	s.SecurityMode = &v
	return s
}

func (s *CreateClusterRequest) SetSubscriptionConfig(v *SubscriptionConfig) *CreateClusterRequest {
	s.SubscriptionConfig = v
	return s
}

func (s *CreateClusterRequest) SetTags(v []*Tag) *CreateClusterRequest {
	s.Tags = v
	return s
}

func (s *CreateClusterRequest) Validate() error {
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
