// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iNodeGroupConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAdditionalSecurityGroupIds(v []*string) *NodeGroupConfig
	GetAdditionalSecurityGroupIds() []*string
	SetAutoScalingPolicy(v *AutoScalingPolicy) *NodeGroupConfig
	GetAutoScalingPolicy() *AutoScalingPolicy
	SetCompensateWithOnDemand(v bool) *NodeGroupConfig
	GetCompensateWithOnDemand() *bool
	SetComponentTags(v []*string) *NodeGroupConfig
	GetComponentTags() []*string
	SetCostOptimizedConfig(v *CostOptimizedConfig) *NodeGroupConfig
	GetCostOptimizedConfig() *CostOptimizedConfig
	SetDataDisks(v []*DataDisk) *NodeGroupConfig
	GetDataDisks() []*DataDisk
	SetDeploymentSetStrategy(v string) *NodeGroupConfig
	GetDeploymentSetStrategy() *string
	SetGracefulShutdown(v bool) *NodeGroupConfig
	GetGracefulShutdown() *bool
	SetInstanceTypes(v []*string) *NodeGroupConfig
	GetInstanceTypes() []*string
	SetNodeCount(v int32) *NodeGroupConfig
	GetNodeCount() *int32
	SetNodeGroupName(v string) *NodeGroupConfig
	GetNodeGroupName() *string
	SetNodeGroupType(v string) *NodeGroupConfig
	GetNodeGroupType() *string
	SetNodeResizeStrategy(v string) *NodeGroupConfig
	GetNodeResizeStrategy() *string
	SetPaymentType(v string) *NodeGroupConfig
	GetPaymentType() *string
	SetPrivatePoolOptions(v *PrivatePoolOptions) *NodeGroupConfig
	GetPrivatePoolOptions() *PrivatePoolOptions
	SetSpotBidPrices(v []*SpotBidPrice) *NodeGroupConfig
	GetSpotBidPrices() []*SpotBidPrice
	SetSpotInstanceRemedy(v bool) *NodeGroupConfig
	GetSpotInstanceRemedy() *bool
	SetSpotStrategy(v string) *NodeGroupConfig
	GetSpotStrategy() *string
	SetSubscriptionConfig(v *SubscriptionConfig) *NodeGroupConfig
	GetSubscriptionConfig() *SubscriptionConfig
	SetSystemDisk(v *SystemDisk) *NodeGroupConfig
	GetSystemDisk() *SystemDisk
	SetVSwitchIds(v []*string) *NodeGroupConfig
	GetVSwitchIds() []*string
	SetWithPublicIp(v bool) *NodeGroupConfig
	GetWithPublicIp() *bool
}

type NodeGroupConfig struct {
	// The additional security groups. These security groups are configured specifically for the node group in addition to the security groups configured for the cluster. Valid values of N: 0 to 2.
	//
	// example:
	//
	// ["sg-hp3abbae8lb6lmb1****"]
	AdditionalSecurityGroupIds []*string `json:"AdditionalSecurityGroupIds,omitempty" xml:"AdditionalSecurityGroupIds,omitempty" type:"Repeated"`
	// The elastic scaling rules.
	AutoScalingPolicy *AutoScalingPolicy `json:"AutoScalingPolicy,omitempty" xml:"AutoScalingPolicy,omitempty"`
	// Specifies whether to allow automatic creation of pay-as-you-go instances to meet the demand when nodeResizeStrategy is set to COST_OPTIMIZED and sufficient spot instances cannot be created due to price, inventory, or other reasons.
	//
	// example:
	//
	// true
	CompensateWithOnDemand *bool `json:"CompensateWithOnDemand,omitempty" xml:"CompensateWithOnDemand,omitempty"`
	// The custom components.
	ComponentTags []*string `json:"ComponentTags,omitempty" xml:"ComponentTags,omitempty" type:"Repeated"`
	// The cost optimization mode configuration.
	CostOptimizedConfig *CostOptimizedConfig `json:"CostOptimizedConfig,omitempty" xml:"CostOptimizedConfig,omitempty"`
	// The data cloud disks. Currently, only one disk type is supported for data cloud disks. Valid values of N: 1.
	DataDisks []*DataDisk `json:"DataDisks,omitempty" xml:"DataDisks,omitempty" type:"Repeated"`
	// The deployment set strategy. Valid values:
	//
	// - NONE: does not use a deployment set.
	//
	// - CLUSTER: uses a cluster-level deployment set.
	//
	// - NODE_GROUP: uses a node group-level deployment set.
	//
	// Default value: NONE.
	//
	// example:
	//
	// NONE
	DeploymentSetStrategy *string `json:"DeploymentSetStrategy,omitempty" xml:"DeploymentSetStrategy,omitempty"`
	// Specifies whether to enable graceful shutdown for the components deployed on the node group. Valid values:
	//
	// - true: enables graceful shutdown.
	//
	// - false: disables graceful shutdown.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	GracefulShutdown *bool `json:"GracefulShutdown,omitempty" xml:"GracefulShutdown,omitempty"`
	// The node instance types. Valid values of N: 1 to 100.
	//
	// example:
	//
	// ["ecs.g6.xlarge"]
	InstanceTypes []*string `json:"InstanceTypes,omitempty" xml:"InstanceTypes,omitempty" type:"Repeated"`
	// The number of nodes. Valid values: 1 to 1000.
	//
	// example:
	//
	// 3
	NodeCount *int32 `json:"NodeCount,omitempty" xml:"NodeCount,omitempty"`
	// The node group name. The name can be up to 128 characters in length and must be unique within the cluster.
	//
	// example:
	//
	// core-1
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The node group type. Valid values:
	//
	// - MASTER: management node group.
	//
	// - CORE: storage node group.
	//
	// - TASK: compute node group.
	//
	// This parameter is required.
	//
	// example:
	//
	// CORE
	NodeGroupType *string `json:"NodeGroupType,omitempty" xml:"NodeGroupType,omitempty"`
	// The node scale-out strategy. Valid values:
	//
	// - COST_OPTIMIZED: cost optimization strategy.
	//
	// - PRIORITY: priority strategy.
	//
	// Default value: PRIORITY.
	//
	// example:
	//
	// PRIORITY
	NodeResizeStrategy *string `json:"NodeResizeStrategy,omitempty" xml:"NodeResizeStrategy,omitempty"`
	// The billing method of the node group. If you do not specify this parameter, the default value is the same as the billing method of the cluster. Valid values:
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
	// The resource pool strategy used when creating instances. This parameter takes effect only when creating pay-as-you-go instances.
	PrivatePoolOptions *PrivatePoolOptions `json:"PrivatePoolOptions,omitempty" xml:"PrivatePoolOptions,omitempty"`
	// The bid prices for spot instances. This parameter takes effect only when SpotStrategy is set to SpotWithPriceLimit. Valid values of N: 0 to 100.
	SpotBidPrices []*SpotBidPrice `json:"SpotBidPrices,omitempty" xml:"SpotBidPrices,omitempty" type:"Repeated"`
	// Specifies whether to enable spot instance replenishment. After this feature is enabled, when a system message indicating that a spot instance will be reclaimed is received, the scaling group attempts to create a new instance to replace the spot instance to be reclaimed. Valid values:
	//
	// - true: enables spot instance replenishment.
	//
	// - false: disables spot instance replenishment.
	//
	// Default value: false.
	//
	// example:
	//
	// true
	SpotInstanceRemedy *bool `json:"SpotInstanceRemedy,omitempty" xml:"SpotInstanceRemedy,omitempty"`
	// The spot instance strategy. Valid values:
	//
	// - NoSpot: regular pay-as-you-go instance.
	//
	// - SpotWithPriceLimit: spot instance with a maximum bid price.
	//
	// - SpotAsPriceGo: spot instance with an automatic bid price up to the pay-as-you-go price.
	//
	// Default value: NoSpot.
	//
	// example:
	//
	// NoSpot
	SpotStrategy *string `json:"SpotStrategy,omitempty" xml:"SpotStrategy,omitempty"`
	// The subscription configuration of the node group. If you do not specify this parameter, the default value is the same as the subscription configuration of the cluster.
	SubscriptionConfig *SubscriptionConfig `json:"SubscriptionConfig,omitempty" xml:"SubscriptionConfig,omitempty"`
	// The system cloud disk.
	SystemDisk *SystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty"`
	// The vSwitch IDs. Valid values of N: 1 to 20.
	//
	// example:
	//
	// ["vsw-hp35g7ya5ymw68mmg****"]
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// Specifies whether to assign public IP addresses. Valid values:
	//
	// - true: assigns public IP addresses.
	//
	// - false: does not assign public IP addresses.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	WithPublicIp *bool `json:"WithPublicIp,omitempty" xml:"WithPublicIp,omitempty"`
}

func (s NodeGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s NodeGroupConfig) GoString() string {
	return s.String()
}

func (s *NodeGroupConfig) GetAdditionalSecurityGroupIds() []*string {
	return s.AdditionalSecurityGroupIds
}

func (s *NodeGroupConfig) GetAutoScalingPolicy() *AutoScalingPolicy {
	return s.AutoScalingPolicy
}

func (s *NodeGroupConfig) GetCompensateWithOnDemand() *bool {
	return s.CompensateWithOnDemand
}

func (s *NodeGroupConfig) GetComponentTags() []*string {
	return s.ComponentTags
}

func (s *NodeGroupConfig) GetCostOptimizedConfig() *CostOptimizedConfig {
	return s.CostOptimizedConfig
}

func (s *NodeGroupConfig) GetDataDisks() []*DataDisk {
	return s.DataDisks
}

func (s *NodeGroupConfig) GetDeploymentSetStrategy() *string {
	return s.DeploymentSetStrategy
}

func (s *NodeGroupConfig) GetGracefulShutdown() *bool {
	return s.GracefulShutdown
}

func (s *NodeGroupConfig) GetInstanceTypes() []*string {
	return s.InstanceTypes
}

func (s *NodeGroupConfig) GetNodeCount() *int32 {
	return s.NodeCount
}

func (s *NodeGroupConfig) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *NodeGroupConfig) GetNodeGroupType() *string {
	return s.NodeGroupType
}

func (s *NodeGroupConfig) GetNodeResizeStrategy() *string {
	return s.NodeResizeStrategy
}

func (s *NodeGroupConfig) GetPaymentType() *string {
	return s.PaymentType
}

func (s *NodeGroupConfig) GetPrivatePoolOptions() *PrivatePoolOptions {
	return s.PrivatePoolOptions
}

func (s *NodeGroupConfig) GetSpotBidPrices() []*SpotBidPrice {
	return s.SpotBidPrices
}

func (s *NodeGroupConfig) GetSpotInstanceRemedy() *bool {
	return s.SpotInstanceRemedy
}

func (s *NodeGroupConfig) GetSpotStrategy() *string {
	return s.SpotStrategy
}

func (s *NodeGroupConfig) GetSubscriptionConfig() *SubscriptionConfig {
	return s.SubscriptionConfig
}

func (s *NodeGroupConfig) GetSystemDisk() *SystemDisk {
	return s.SystemDisk
}

func (s *NodeGroupConfig) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *NodeGroupConfig) GetWithPublicIp() *bool {
	return s.WithPublicIp
}

func (s *NodeGroupConfig) SetAdditionalSecurityGroupIds(v []*string) *NodeGroupConfig {
	s.AdditionalSecurityGroupIds = v
	return s
}

func (s *NodeGroupConfig) SetAutoScalingPolicy(v *AutoScalingPolicy) *NodeGroupConfig {
	s.AutoScalingPolicy = v
	return s
}

func (s *NodeGroupConfig) SetCompensateWithOnDemand(v bool) *NodeGroupConfig {
	s.CompensateWithOnDemand = &v
	return s
}

func (s *NodeGroupConfig) SetComponentTags(v []*string) *NodeGroupConfig {
	s.ComponentTags = v
	return s
}

func (s *NodeGroupConfig) SetCostOptimizedConfig(v *CostOptimizedConfig) *NodeGroupConfig {
	s.CostOptimizedConfig = v
	return s
}

func (s *NodeGroupConfig) SetDataDisks(v []*DataDisk) *NodeGroupConfig {
	s.DataDisks = v
	return s
}

func (s *NodeGroupConfig) SetDeploymentSetStrategy(v string) *NodeGroupConfig {
	s.DeploymentSetStrategy = &v
	return s
}

func (s *NodeGroupConfig) SetGracefulShutdown(v bool) *NodeGroupConfig {
	s.GracefulShutdown = &v
	return s
}

func (s *NodeGroupConfig) SetInstanceTypes(v []*string) *NodeGroupConfig {
	s.InstanceTypes = v
	return s
}

func (s *NodeGroupConfig) SetNodeCount(v int32) *NodeGroupConfig {
	s.NodeCount = &v
	return s
}

func (s *NodeGroupConfig) SetNodeGroupName(v string) *NodeGroupConfig {
	s.NodeGroupName = &v
	return s
}

func (s *NodeGroupConfig) SetNodeGroupType(v string) *NodeGroupConfig {
	s.NodeGroupType = &v
	return s
}

func (s *NodeGroupConfig) SetNodeResizeStrategy(v string) *NodeGroupConfig {
	s.NodeResizeStrategy = &v
	return s
}

func (s *NodeGroupConfig) SetPaymentType(v string) *NodeGroupConfig {
	s.PaymentType = &v
	return s
}

func (s *NodeGroupConfig) SetPrivatePoolOptions(v *PrivatePoolOptions) *NodeGroupConfig {
	s.PrivatePoolOptions = v
	return s
}

func (s *NodeGroupConfig) SetSpotBidPrices(v []*SpotBidPrice) *NodeGroupConfig {
	s.SpotBidPrices = v
	return s
}

func (s *NodeGroupConfig) SetSpotInstanceRemedy(v bool) *NodeGroupConfig {
	s.SpotInstanceRemedy = &v
	return s
}

func (s *NodeGroupConfig) SetSpotStrategy(v string) *NodeGroupConfig {
	s.SpotStrategy = &v
	return s
}

func (s *NodeGroupConfig) SetSubscriptionConfig(v *SubscriptionConfig) *NodeGroupConfig {
	s.SubscriptionConfig = v
	return s
}

func (s *NodeGroupConfig) SetSystemDisk(v *SystemDisk) *NodeGroupConfig {
	s.SystemDisk = v
	return s
}

func (s *NodeGroupConfig) SetVSwitchIds(v []*string) *NodeGroupConfig {
	s.VSwitchIds = v
	return s
}

func (s *NodeGroupConfig) SetWithPublicIp(v bool) *NodeGroupConfig {
	s.WithPublicIp = &v
	return s
}

func (s *NodeGroupConfig) Validate() error {
	if s.AutoScalingPolicy != nil {
		if err := s.AutoScalingPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.CostOptimizedConfig != nil {
		if err := s.CostOptimizedConfig.Validate(); err != nil {
			return err
		}
	}
	if s.DataDisks != nil {
		for _, item := range s.DataDisks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PrivatePoolOptions != nil {
		if err := s.PrivatePoolOptions.Validate(); err != nil {
			return err
		}
	}
	if s.SpotBidPrices != nil {
		for _, item := range s.SpotBidPrices {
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
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
			return err
		}
	}
	return nil
}
