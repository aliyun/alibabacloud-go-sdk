// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDRPlanConfigurationDetail interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationConfigs(v []*ApplicationConfig) *DRPlanConfigurationDetail
	GetApplicationConfigs() []*ApplicationConfig
	SetApplications(v []*Application) *DRPlanConfigurationDetail
	GetApplications() []*Application
	SetBootstrapScripts(v []*Script) *DRPlanConfigurationDetail
	GetBootstrapScripts() []*Script
	SetClusterName(v string) *DRPlanConfigurationDetail
	GetClusterName() *string
	SetClusterType(v string) *DRPlanConfigurationDetail
	GetClusterType() *string
	SetDeletionProtection(v bool) *DRPlanConfigurationDetail
	GetDeletionProtection() *bool
	SetDeployMode(v string) *DRPlanConfigurationDetail
	GetDeployMode() *string
	SetDescription(v string) *DRPlanConfigurationDetail
	GetDescription() *string
	SetLogCollectStrategy(v string) *DRPlanConfigurationDetail
	GetLogCollectStrategy() *string
	SetManagedScalingPolicy(v *DRPlanConfigurationDetailManagedScalingPolicy) *DRPlanConfigurationDetail
	GetManagedScalingPolicy() *DRPlanConfigurationDetailManagedScalingPolicy
	SetMetaStoreType(v string) *DRPlanConfigurationDetail
	GetMetaStoreType() *string
	SetNodeAttributes(v *NodeAttributes) *DRPlanConfigurationDetail
	GetNodeAttributes() *NodeAttributes
	SetNodeGroups(v []*NodeGroupConfig) *DRPlanConfigurationDetail
	GetNodeGroups() []*NodeGroupConfig
	SetPaymentType(v string) *DRPlanConfigurationDetail
	GetPaymentType() *string
	SetRegionId(v string) *DRPlanConfigurationDetail
	GetRegionId() *string
	SetReleaseVersion(v string) *DRPlanConfigurationDetail
	GetReleaseVersion() *string
	SetResourceGroupId(v string) *DRPlanConfigurationDetail
	GetResourceGroupId() *string
	SetScalingPolicies(v []*ScalingPolicy) *DRPlanConfigurationDetail
	GetScalingPolicies() []*ScalingPolicy
	SetScalingTimeZone(v string) *DRPlanConfigurationDetail
	GetScalingTimeZone() *string
	SetSecurityMode(v string) *DRPlanConfigurationDetail
	GetSecurityMode() *string
	SetSubscriptionConfig(v *SubscriptionConfig) *DRPlanConfigurationDetail
	GetSubscriptionConfig() *SubscriptionConfig
	SetTags(v []*Tag) *DRPlanConfigurationDetail
	GetTags() []*Tag
}

type DRPlanConfigurationDetail struct {
	// The application configurations.
	ApplicationConfigs []*ApplicationConfig `json:"ApplicationConfigs,omitempty" xml:"ApplicationConfigs,omitempty" type:"Repeated"`
	// The list of cluster applications.
	Applications []*Application `json:"Applications,omitempty" xml:"Applications,omitempty" type:"Repeated"`
	// The list of bootstrap scripts.
	BootstrapScripts []*Script `json:"BootstrapScripts,omitempty" xml:"BootstrapScripts,omitempty" type:"Repeated"`
	// The disaster recovery cluster name.
	//
	// example:
	//
	// dr-cluster-1
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The cluster type.
	//
	// This parameter is required.
	//
	// example:
	//
	// DATALAKE
	ClusterType *string `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	// Specifies whether to enable deletion protection for the cluster.
	DeletionProtection *bool `json:"DeletionProtection,omitempty" xml:"DeletionProtection,omitempty"`
	// The deployment mode.
	//
	// This parameter is required.
	//
	// example:
	//
	// NORMAL
	DeployMode *string `json:"DeployMode,omitempty" xml:"DeployMode,omitempty"`
	// The cluster description.
	//
	// example:
	//
	// Big data ETL cluster
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The log collection switch policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"open":["all"],"close":[]}
	LogCollectStrategy *string `json:"LogCollectStrategy,omitempty" xml:"LogCollectStrategy,omitempty"`
	// The managed auto scaling policy configuration.
	ManagedScalingPolicy *DRPlanConfigurationDetailManagedScalingPolicy `json:"ManagedScalingPolicy,omitempty" xml:"ManagedScalingPolicy,omitempty" type:"Struct"`
	// The metastore type.
	//
	// This parameter is required.
	//
	// example:
	//
	// USER_RDS
	MetaStoreType *string `json:"MetaStoreType,omitempty" xml:"MetaStoreType,omitempty"`
	// The node attributes.
	//
	// This parameter is required.
	NodeAttributes *NodeAttributes `json:"NodeAttributes,omitempty" xml:"NodeAttributes,omitempty"`
	// The node group configurations.
	NodeGroups []*NodeGroupConfig `json:"NodeGroups,omitempty" xml:"NodeGroups,omitempty" type:"Repeated"`
	// The billing method.
	//
	// This parameter is required.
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
	// The EMR release version.
	//
	// This parameter is required.
	//
	// example:
	//
	// EMR-5.19.0
	ReleaseVersion *string `json:"ReleaseVersion,omitempty" xml:"ReleaseVersion,omitempty"`
	// The ID of the enterprise resource group to which the cluster belongs.
	//
	// example:
	//
	// rg-acfmzabjyop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The list of auto scaling policies.
	ScalingPolicies []*ScalingPolicy `json:"ScalingPolicies,omitempty" xml:"ScalingPolicies,omitempty" type:"Repeated"`
	// The cluster time zone, which uses an IANA time zone identifier. This setting affects time-related features such as auto scaling. If not specified, the default value is Asia/Shanghai.
	//
	// example:
	//
	// Asia/Shanghai
	ScalingTimeZone *string `json:"ScalingTimeZone,omitempty" xml:"ScalingTimeZone,omitempty"`
	// The Kerberos safe pattern.
	//
	// This parameter is required.
	//
	// example:
	//
	// NORMAL
	SecurityMode *string `json:"SecurityMode,omitempty" xml:"SecurityMode,omitempty"`
	// The subscription configuration, which takes effect when PaymentType is set to Subscription.
	SubscriptionConfig *SubscriptionConfig `json:"SubscriptionConfig,omitempty" xml:"SubscriptionConfig,omitempty"`
	// The list of tags.
	Tags []*Tag `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s DRPlanConfigurationDetail) String() string {
	return dara.Prettify(s)
}

func (s DRPlanConfigurationDetail) GoString() string {
	return s.String()
}

func (s *DRPlanConfigurationDetail) GetApplicationConfigs() []*ApplicationConfig {
	return s.ApplicationConfigs
}

func (s *DRPlanConfigurationDetail) GetApplications() []*Application {
	return s.Applications
}

func (s *DRPlanConfigurationDetail) GetBootstrapScripts() []*Script {
	return s.BootstrapScripts
}

func (s *DRPlanConfigurationDetail) GetClusterName() *string {
	return s.ClusterName
}

func (s *DRPlanConfigurationDetail) GetClusterType() *string {
	return s.ClusterType
}

func (s *DRPlanConfigurationDetail) GetDeletionProtection() *bool {
	return s.DeletionProtection
}

func (s *DRPlanConfigurationDetail) GetDeployMode() *string {
	return s.DeployMode
}

func (s *DRPlanConfigurationDetail) GetDescription() *string {
	return s.Description
}

func (s *DRPlanConfigurationDetail) GetLogCollectStrategy() *string {
	return s.LogCollectStrategy
}

func (s *DRPlanConfigurationDetail) GetManagedScalingPolicy() *DRPlanConfigurationDetailManagedScalingPolicy {
	return s.ManagedScalingPolicy
}

func (s *DRPlanConfigurationDetail) GetMetaStoreType() *string {
	return s.MetaStoreType
}

func (s *DRPlanConfigurationDetail) GetNodeAttributes() *NodeAttributes {
	return s.NodeAttributes
}

func (s *DRPlanConfigurationDetail) GetNodeGroups() []*NodeGroupConfig {
	return s.NodeGroups
}

func (s *DRPlanConfigurationDetail) GetPaymentType() *string {
	return s.PaymentType
}

func (s *DRPlanConfigurationDetail) GetRegionId() *string {
	return s.RegionId
}

func (s *DRPlanConfigurationDetail) GetReleaseVersion() *string {
	return s.ReleaseVersion
}

func (s *DRPlanConfigurationDetail) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DRPlanConfigurationDetail) GetScalingPolicies() []*ScalingPolicy {
	return s.ScalingPolicies
}

func (s *DRPlanConfigurationDetail) GetScalingTimeZone() *string {
	return s.ScalingTimeZone
}

func (s *DRPlanConfigurationDetail) GetSecurityMode() *string {
	return s.SecurityMode
}

func (s *DRPlanConfigurationDetail) GetSubscriptionConfig() *SubscriptionConfig {
	return s.SubscriptionConfig
}

func (s *DRPlanConfigurationDetail) GetTags() []*Tag {
	return s.Tags
}

func (s *DRPlanConfigurationDetail) SetApplicationConfigs(v []*ApplicationConfig) *DRPlanConfigurationDetail {
	s.ApplicationConfigs = v
	return s
}

func (s *DRPlanConfigurationDetail) SetApplications(v []*Application) *DRPlanConfigurationDetail {
	s.Applications = v
	return s
}

func (s *DRPlanConfigurationDetail) SetBootstrapScripts(v []*Script) *DRPlanConfigurationDetail {
	s.BootstrapScripts = v
	return s
}

func (s *DRPlanConfigurationDetail) SetClusterName(v string) *DRPlanConfigurationDetail {
	s.ClusterName = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetClusterType(v string) *DRPlanConfigurationDetail {
	s.ClusterType = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetDeletionProtection(v bool) *DRPlanConfigurationDetail {
	s.DeletionProtection = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetDeployMode(v string) *DRPlanConfigurationDetail {
	s.DeployMode = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetDescription(v string) *DRPlanConfigurationDetail {
	s.Description = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetLogCollectStrategy(v string) *DRPlanConfigurationDetail {
	s.LogCollectStrategy = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetManagedScalingPolicy(v *DRPlanConfigurationDetailManagedScalingPolicy) *DRPlanConfigurationDetail {
	s.ManagedScalingPolicy = v
	return s
}

func (s *DRPlanConfigurationDetail) SetMetaStoreType(v string) *DRPlanConfigurationDetail {
	s.MetaStoreType = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetNodeAttributes(v *NodeAttributes) *DRPlanConfigurationDetail {
	s.NodeAttributes = v
	return s
}

func (s *DRPlanConfigurationDetail) SetNodeGroups(v []*NodeGroupConfig) *DRPlanConfigurationDetail {
	s.NodeGroups = v
	return s
}

func (s *DRPlanConfigurationDetail) SetPaymentType(v string) *DRPlanConfigurationDetail {
	s.PaymentType = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetRegionId(v string) *DRPlanConfigurationDetail {
	s.RegionId = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetReleaseVersion(v string) *DRPlanConfigurationDetail {
	s.ReleaseVersion = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetResourceGroupId(v string) *DRPlanConfigurationDetail {
	s.ResourceGroupId = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetScalingPolicies(v []*ScalingPolicy) *DRPlanConfigurationDetail {
	s.ScalingPolicies = v
	return s
}

func (s *DRPlanConfigurationDetail) SetScalingTimeZone(v string) *DRPlanConfigurationDetail {
	s.ScalingTimeZone = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetSecurityMode(v string) *DRPlanConfigurationDetail {
	s.SecurityMode = &v
	return s
}

func (s *DRPlanConfigurationDetail) SetSubscriptionConfig(v *SubscriptionConfig) *DRPlanConfigurationDetail {
	s.SubscriptionConfig = v
	return s
}

func (s *DRPlanConfigurationDetail) SetTags(v []*Tag) *DRPlanConfigurationDetail {
	s.Tags = v
	return s
}

func (s *DRPlanConfigurationDetail) Validate() error {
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
	if s.ManagedScalingPolicy != nil {
		if err := s.ManagedScalingPolicy.Validate(); err != nil {
			return err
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
	if s.ScalingPolicies != nil {
		for _, item := range s.ScalingPolicies {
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

type DRPlanConfigurationDetailManagedScalingPolicy struct {
	// The minimum and maximum node count constraints for the managed auto scaling policy.
	Constraints *ManagedScalingConstraints `json:"Constraints,omitempty" xml:"Constraints,omitempty"`
}

func (s DRPlanConfigurationDetailManagedScalingPolicy) String() string {
	return dara.Prettify(s)
}

func (s DRPlanConfigurationDetailManagedScalingPolicy) GoString() string {
	return s.String()
}

func (s *DRPlanConfigurationDetailManagedScalingPolicy) GetConstraints() *ManagedScalingConstraints {
	return s.Constraints
}

func (s *DRPlanConfigurationDetailManagedScalingPolicy) SetConstraints(v *ManagedScalingConstraints) *DRPlanConfigurationDetailManagedScalingPolicy {
	s.Constraints = v
	return s
}

func (s *DRPlanConfigurationDetailManagedScalingPolicy) Validate() error {
	if s.Constraints != nil {
		if err := s.Constraints.Validate(); err != nil {
			return err
		}
	}
	return nil
}
