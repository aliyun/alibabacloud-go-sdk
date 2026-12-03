// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyScalingGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActiveScalingConfigurationId(v string) *ModifyScalingGroupRequest
	GetActiveScalingConfigurationId() *string
	SetAllocationStrategy(v string) *ModifyScalingGroupRequest
	GetAllocationStrategy() *string
	SetAutoRebalance(v bool) *ModifyScalingGroupRequest
	GetAutoRebalance() *bool
	SetAzBalance(v bool) *ModifyScalingGroupRequest
	GetAzBalance() *bool
	SetBalanceMode(v string) *ModifyScalingGroupRequest
	GetBalanceMode() *string
	SetCapacityOptions(v *ModifyScalingGroupRequestCapacityOptions) *ModifyScalingGroupRequest
	GetCapacityOptions() *ModifyScalingGroupRequestCapacityOptions
	SetCompensateWithOnDemand(v bool) *ModifyScalingGroupRequest
	GetCompensateWithOnDemand() *bool
	SetCustomPolicyARN(v string) *ModifyScalingGroupRequest
	GetCustomPolicyARN() *string
	SetDefaultCooldown(v int32) *ModifyScalingGroupRequest
	GetDefaultCooldown() *int32
	SetDesiredCapacity(v int32) *ModifyScalingGroupRequest
	GetDesiredCapacity() *int32
	SetDisableDesiredCapacity(v bool) *ModifyScalingGroupRequest
	GetDisableDesiredCapacity() *bool
	SetGroupDeletionProtection(v bool) *ModifyScalingGroupRequest
	GetGroupDeletionProtection() *bool
	SetHealthCheckType(v string) *ModifyScalingGroupRequest
	GetHealthCheckType() *string
	SetHealthCheckTypes(v []*string) *ModifyScalingGroupRequest
	GetHealthCheckTypes() []*string
	SetInstanceStartFailurePolicy(v string) *ModifyScalingGroupRequest
	GetInstanceStartFailurePolicy() *string
	SetLaunchTemplateId(v string) *ModifyScalingGroupRequest
	GetLaunchTemplateId() *string
	SetLaunchTemplateOverrides(v []*ModifyScalingGroupRequestLaunchTemplateOverrides) *ModifyScalingGroupRequest
	GetLaunchTemplateOverrides() []*ModifyScalingGroupRequestLaunchTemplateOverrides
	SetLaunchTemplateVersion(v string) *ModifyScalingGroupRequest
	GetLaunchTemplateVersion() *string
	SetMaxInstanceLifetime(v int32) *ModifyScalingGroupRequest
	GetMaxInstanceLifetime() *int32
	SetMaxSize(v int32) *ModifyScalingGroupRequest
	GetMaxSize() *int32
	SetMinSize(v int32) *ModifyScalingGroupRequest
	GetMinSize() *int32
	SetMultiAZPolicy(v string) *ModifyScalingGroupRequest
	GetMultiAZPolicy() *string
	SetOnDemandBaseCapacity(v int32) *ModifyScalingGroupRequest
	GetOnDemandBaseCapacity() *int32
	SetOnDemandPercentageAboveBaseCapacity(v int32) *ModifyScalingGroupRequest
	GetOnDemandPercentageAboveBaseCapacity() *int32
	SetOwnerAccount(v string) *ModifyScalingGroupRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyScalingGroupRequest
	GetOwnerId() *int64
	SetRemovalPolicies(v []*string) *ModifyScalingGroupRequest
	GetRemovalPolicies() []*string
	SetResourceOwnerAccount(v string) *ModifyScalingGroupRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyScalingGroupRequest
	GetResourceOwnerId() *int64
	SetScalingGroupId(v string) *ModifyScalingGroupRequest
	GetScalingGroupId() *string
	SetScalingGroupName(v string) *ModifyScalingGroupRequest
	GetScalingGroupName() *string
	SetScalingPolicy(v string) *ModifyScalingGroupRequest
	GetScalingPolicy() *string
	SetSpotAllocationStrategy(v string) *ModifyScalingGroupRequest
	GetSpotAllocationStrategy() *string
	SetSpotInstancePools(v int32) *ModifyScalingGroupRequest
	GetSpotInstancePools() *int32
	SetSpotInstanceRemedy(v bool) *ModifyScalingGroupRequest
	GetSpotInstanceRemedy() *bool
	SetStopInstanceTimeout(v int32) *ModifyScalingGroupRequest
	GetStopInstanceTimeout() *int32
	SetVSwitchIds(v []*string) *ModifyScalingGroupRequest
	GetVSwitchIds() []*string
	SetZoneShiftPolicy(v *ModifyScalingGroupRequestZoneShiftPolicy) *ModifyScalingGroupRequest
	GetZoneShiftPolicy() *ModifyScalingGroupRequestZoneShiftPolicy
}

type ModifyScalingGroupRequest struct {
	// The ID of the active scaling configuration in the scaling group.
	//
	// example:
	//
	// asc-bp17pelvl720x5ub****
	ActiveScalingConfigurationId *string `json:"ActiveScalingConfigurationId,omitempty" xml:"ActiveScalingConfigurationId,omitempty"`
	// The capacity allocation policy, which determines how the scaling group selects available instance types to meet the capacity requirements. The capacity distribution policy applies to both pay-as-you-go and spot capacities. This parameter takes effect only when the MultiAZPolicy parameter is set to COMPOSABLE. Valid values:
	//
	// - priority: creates instances in the order of the configured instance types.
	//
	// - lowestPrice: creates instances in ascending order of the vCPU unit prices of the instance types.
	//
	// Default value: priority.
	//
	// example:
	//
	// priority
	AllocationStrategy *string `json:"AllocationStrategy,omitempty" xml:"AllocationStrategy,omitempty"`
	// Specifies whether to enable automatic balancing for the scaling group. This parameter takes effect only when BalancedOnly is enabled for the zone-balanced scaling group. Valid values:
	//
	// - false: disables automatic balancing for the scaling group.
	//
	// - true: enables automatic balancing for the scaling group. The scaling group automatically detects the capacity across zones. If the capacity is unbalanced across zones, the scaling group proactively scales the capacity across zones to rebalance the capacity.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	AutoRebalance *bool `json:"AutoRebalance,omitempty" xml:"AutoRebalance,omitempty"`
	// Specifies whether the capacity of the scaling group is evenly distributed across multiple zones. This parameter takes effect only when the MultiAZPolicy parameter is set to COMPOSABLE. Valid values:
	//
	// - true: the capacity of the scaling group is evenly distributed across multiple zones.
	//
	// - false: the capacity of the scaling group is not evenly distributed across multiple zones.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	AzBalance *bool `json:"AzBalance,omitempty" xml:"AzBalance,omitempty"`
	// The zone balancing mode. This parameter takes effect only when the zone balancing mode is enabled. Valid values:
	//
	//
	//
	// - BalancedBestEffort: if resource creation fails in a zone, the system falls back to other zones to ensure best-effort delivery of resources.
	//
	// - BalancedOnly: if resource creation fails in a zone, the system does not fall back to other zones. The scale-out activity partially succeeds to avoid excessive imbalance of resources across different zones.
	//
	// Default value: BalancedBestEffort.
	//
	// example:
	//
	// BalancedBestEffort
	BalanceMode *string `json:"BalanceMode,omitempty" xml:"BalanceMode,omitempty"`
	// The capacity options.
	CapacityOptions *ModifyScalingGroupRequestCapacityOptions `json:"CapacityOptions,omitempty" xml:"CapacityOptions,omitempty" type:"Struct"`
	// Specifies whether to automatically attempt to create pay-as-you-go instances to meet the required number of ECS instances if the required number of spot instances cannot be created due to price or inventory reasons when the MultiAZPolicy parameter of the CreateScalingGroup operation is set to COST_OPTIMIZED. Valid values:
	//
	// - true
	//
	// - false
	//
	// example:
	//
	// true
	CompensateWithOnDemand *bool `json:"CompensateWithOnDemand,omitempty" xml:"CompensateWithOnDemand,omitempty"`
	// The Alibaba Cloud Resource Name (ARN) of the Function Compute function for the custom scale-in policy. This parameter takes effect only when the first removal policy configured in RemovalPolicies is CustomPolicy.
	//
	// example:
	//
	// acs:fc:cn-zhangjiakou:16145688****:services/ess_custom_terminate_policy.LATEST/functions/ess_custom_terminate_policy_name
	CustomPolicyARN *string `json:"CustomPolicyARN,omitempty" xml:"CustomPolicyARN,omitempty"`
	// The default cooldown time of the scaling group. This parameter applies only to simple scaling rules. Valid values: 0 to 86400. Unit: seconds.
	//
	// During the cooldown time, the scaling group does not execute any other scaling activities. This applies only to scaling activities triggered by CloudMonitor event-triggered tasks.
	//
	// example:
	//
	// 600
	DefaultCooldown *int32 `json:"DefaultCooldown,omitempty" xml:"DefaultCooldown,omitempty"`
	// The expected number of ECS instances or ECI instances in the scaling group. The scaling group automatically maintains the number of ECS instances or ECI instances at the expected number. Valid values: MinSize to MaxSize.
	//
	// > After the shutdown of the expected number of instances feature and its subsequent re-enabling, you must reset the DesiredCapacity settings.
	//
	// example:
	//
	// 5
	DesiredCapacity *int32 `json:"DesiredCapacity,omitempty" xml:"DesiredCapacity,omitempty"`
	// Specifies whether to disable the expected number of instances feature for the scaling group. Valid values:
	//
	// - false: enables the expected number of instances feature.
	//
	// - true: disables the expected number of instances feature.
	//
	// > You can set this parameter to true (namely, disable the expected number of instances feature for the scaling group) only when no scaling activity is in progress in the scaling group. When you disable the expected number of instances feature, the current DesiredCapacity property of the scaling group is also cleared, but the current number of instances in the scaling group remains unchanged.
	//
	// example:
	//
	// false
	DisableDesiredCapacity *bool `json:"DisableDesiredCapacity,omitempty" xml:"DisableDesiredCapacity,omitempty"`
	// Specifies whether to enable deletion protection for the scaling group. Valid values:
	//
	// - true: enables deletion protection for the scaling group. In this case, the scaling group cannot be deleted.
	//
	// - false: disables deletion protection for the scaling group.
	//
	// example:
	//
	// true
	GroupDeletionProtection *bool `json:"GroupDeletionProtection,omitempty" xml:"GroupDeletionProtection,omitempty"`
	// The health check mode of the scaling group. Valid values:
	//
	// - NONE: disables health checks.
	//
	// - ECS: performs health checks on the instances in the scaling group. Both ECS and ECI scaling groups use this value to enable instance health checks.
	//
	// - LOAD_BALANCER: determines the health status of instances based on the health check results of load balancing. Classic Load Balancer (CLB) is not supported.
	//
	// Default value: ECS.
	//
	// > To enable both instance health checks and SLB health checks, use the HealthCheckTypes parameter.
	//
	// example:
	//
	// ECS
	HealthCheckType *string `json:"HealthCheckType,omitempty" xml:"HealthCheckType,omitempty"`
	// The health check modes of the scaling group.
	//
	// > You can use this parameter to set multiple values and enable multiple health check options. If the HealthCheckType parameter is configured, this parameter is ignored.
	HealthCheckTypes []*string `json:"HealthCheckTypes,omitempty" xml:"HealthCheckTypes,omitempty" type:"Repeated"`
	// The action to take when an instance fails to start during a scale-out activity in the scaling group. Valid values:
	//
	// - release (default): releases the instance that failed to start.
	//
	// - retain: retains the instance that failed to start in the stopped state in the scaling group. The system will continue to attempt to start it during the next scale-out activity. Note: Instances in the stopped state are counted towards the MaxSize of the scaling group. If the capacity of instances in the stopped state reaches MaxSize, the scale-out activity will not create new instances and will only start instances from the stopped state, which may cause continuous scale-out failures.
	//
	// This parameter takes effect when ScalingPolicy is set to recycle or forcerecycle.
	//
	// example:
	//
	// release
	InstanceStartFailurePolicy *string `json:"InstanceStartFailurePolicy,omitempty" xml:"InstanceStartFailurePolicy,omitempty"`
	// The ID of the instance launch template, which is used to specify that the scaling group obtains the launch configuration information from the instance launch template.
	//
	// example:
	//
	// lt-m5e3ofjr1zn1aw7****
	LaunchTemplateId *string `json:"LaunchTemplateId,omitempty" xml:"LaunchTemplateId,omitempty"`
	// The extended instance type information of the launch template.
	LaunchTemplateOverrides []*ModifyScalingGroupRequestLaunchTemplateOverrides `json:"LaunchTemplateOverrides,omitempty" xml:"LaunchTemplateOverrides,omitempty" type:"Repeated"`
	// The version of the instance launch template. Valid values:
	//
	//
	//
	// - A specific template version number.
	//
	// - Default: always uses the default version of the template.
	//
	// - Latest: always uses the latest version of the template.
	//
	// example:
	//
	// Default
	LaunchTemplateVersion *string `json:"LaunchTemplateVersion,omitempty" xml:"LaunchTemplateVersion,omitempty"`
	// The maximum lifetime of an instance in the scaling group. Unit: seconds.
	//
	// Valid values: 0 or `[86400, Integer.maxValue]`. A value of 0 indicates that the configured value of MaxInstanceLifetime is cleared (namely, MaxInstanceLifetime is not configured).
	//
	// Default value: null.
	//
	// > This parameter cannot be configured for ECI scaling groups or scaling groups that have the No Fees for Stopped Instances feature enabled.
	//
	// example:
	//
	// 86400
	MaxInstanceLifetime *int32 `json:"MaxInstanceLifetime,omitempty" xml:"MaxInstanceLifetime,omitempty"`
	// The maximum number of ECS or ECI instances in the scaling group. If the number of ECS or ECI instances in the scaling group exceeds the value of MaxSize, Auto Scaling automatically removes ECS or ECI instances.
	//
	// <props="china">The valid values of MaxSize depend on your Auto Scaling usage. Go to the [Quota Center](https://quotas.console.aliyun.com/products/ess/quotas) to view the quota value for the **Maximum Number ECS instances in a Single Scaling Group**.
	//
	// <props="intl">The valid values of MaxSize depend on your Auto Scaling usage. Go to the [Quota Center](https://quotas.console.aliyun.com/products/ess/quotas) to view the quota value for the **Maximum Number ECS instances in a Single Scaling Group**.
	//
	// <props="partner">The valid values of MaxSize depend on your Auto Scaling usage. Go to the Quota Center to view the quota value for the **Maximum Number ECS instances in a Single Scaling Group**.
	//
	// For example, if the quota value for the **Maximum Number ECS instances in a Single Scaling Group*	- is 2000, the valid values of MaxSize are 0 to 2000.
	//
	// example:
	//
	// 99
	MaxSize *int32 `json:"MaxSize,omitempty" xml:"MaxSize,omitempty"`
	// The minimum number of ECS instances or ECI instances in the scaling group. If the number of ECS instances or ECI instances in the scaling group is less than the value of MinSize, Auto Scaling performs automatic creation of ECS instances or ECI instances.
	//
	// > The value of MinSize must be less than or equal to the value of MaxSize.
	//
	// example:
	//
	// 1
	MinSize *int32 `json:"MinSize,omitempty" xml:"MinSize,omitempty"`
	// The scaling policy for ECS instances in a multi-zone scaling group. Valid values:
	//
	// - PRIORITY: scales the capacity based on the priorities of vSwitches (VSwitchIds.N). Auto Scaling preferentially attempts to scale the capacity in the zone where the vSwitch with the highest priority resides. If the scaling fails, Auto Scaling automatically attempts to scale the capacity in the zone where the vSwitch with the next highest priority resides.
	//
	// - COST_OPTIMIZED: during a scale-out activity, Auto Scaling attempts to create ECS instances in ascending order of vCPU unit prices. During a scale-in activity, Auto Scaling attempts to remove ECS instances in descending order of vCPU unit prices. When the scaling configuration specifies multiple instance types that use the spot billing method, spot instances are preferentially created. You can use the CompensateWithOnDemand parameter to specify whether Auto Scaling automatically attempts to create pay-as-you-go instances if spot instances cannot be created.
	//
	// > COST_OPTIMIZED takes effect only when the scaling configuration specifies multiple instance types or uses spot instances.
	//
	// - BALANCE: evenly allocates ECS instances across the zones specified in the scaling group. If the instances are unevenly distributed across the zones due to insufficient inventory, you can call the RebalanceInstance operation to balance the resources.
	//
	// - COMPOSABLE: a composite policy that allows you to combine the preceding scaling policies for ECS instances in a multi-zone scaling group based on your needs.
	//
	// example:
	//
	// PRIORITY
	MultiAZPolicy *string `json:"MultiAZPolicy,omitempty" xml:"MultiAZPolicy,omitempty"`
	// The minimum number of pay-as-you-go instances required in the scaling group. Valid values: 0 to 1000. If the number of pay-as-you-go instances is less than this value, pay-as-you-go instances are preferentially created.
	//
	// When the MultiAZPolicy parameter is set to COMPOSABLE, the default value is 0.
	//
	// example:
	//
	// 30
	OnDemandBaseCapacity *int32 `json:"OnDemandBaseCapacity,omitempty" xml:"OnDemandBaseCapacity,omitempty"`
	// The percentage of pay-as-you-go instances among the extra instances that exceed the minimum number of pay-as-you-go instances (OnDemandBaseCapacity) in the scaling group. Valid values: 0 to 100.
	//
	// When the MultiAZPolicy parameter is set to COMPOSABLE, the default value is 100.
	//
	// example:
	//
	// 20
	OnDemandPercentageAboveBaseCapacity *int32  `json:"OnDemandPercentageAboveBaseCapacity,omitempty" xml:"OnDemandPercentageAboveBaseCapacity,omitempty"`
	OwnerAccount                        *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId                             *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The scale-in policy of the scaling group, which specifies the ECS instances to be removed. Valid values:
	//
	// - OldestInstance: removes the ECS instances that were added to the scaling group at the earliest point in time.
	//
	// - NewestInstance: removes the ECS instances that were added to the scaling group at the latest point in time.
	//
	// - OldestScalingConfiguration: removes the ECS instances that were created by using the earliest scaling configuration.
	RemovalPolicies      []*string `json:"RemovalPolicies,omitempty" xml:"RemovalPolicies,omitempty" type:"Repeated"`
	ResourceOwnerAccount *string   `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64    `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The ID of the scaling group to be modified.
	//
	// This parameter is required.
	//
	// example:
	//
	// asg-bp1ffogfdauy0jw0****
	ScalingGroupId *string `json:"ScalingGroupId,omitempty" xml:"ScalingGroupId,omitempty"`
	// The name of the scaling group. The name must be unique within a region. The name must be 2 to 64 characters in length, and can contain digits, underscores (_), hyphens (-), and periods (.). It must start with a digit, a letter, or a Chinese character.
	//
	// example:
	//
	// scalinggroup****
	ScalingGroupName *string `json:"ScalingGroupName,omitempty" xml:"ScalingGroupName,omitempty"`
	// The reclaim mode of the scaling group. Valid values:
	//
	// - recycle: sets the reclaim mode of the scaling group to shutdown and reclaim mode.
	//
	// - release: sets the reclaim mode of the scaling group to release mode.
	//
	// - forcerelease: sets the reclaim mode of the scaling group to forcible release mode.
	//
	//     > If you select forcerelease, the system forcibly releases instances in the Running state during a scale-in activity. Forcibly releasing an instance is equivalent to a power-off operation, which erases temporary data in the memory and storage of the instance. The data cannot be recovered. Proceed with caution.
	//
	// - forcerecycle: sets the reclaim mode of the scaling group to forcible shutdown and reclaim mode.
	//
	//     > If you select forcerecycle, the system forcibly shuts down instances in the Running state during a scale-in activity. Forcibly shutting down an instance is equivalent to a power-off operation, which erases temporary data in the memory and storage of the instance. The data cannot be recovered. Proceed with caution.
	//
	// The ScalingPolicy parameter specifies the reclaim mode of the scaling group, but the specific action when an instance is removed from the scaling group is determined by the RemovePolicy parameter of the RemoveInstances operation. For more information, see [RemoveInstances](https://help.aliyun.com/document_detail/25955.html).
	//
	// example:
	//
	// recycle
	ScalingPolicy *string `json:"ScalingPolicy,omitempty" xml:"ScalingPolicy,omitempty"`
	// The spot capacity distribution policy. You can use this parameter to separately specify the distribution policy for the spot capacity. This parameter takes effect only when the MultiAZPolicy parameter is set to COMPOSABLE. Valid values:
	//
	// - priority: creates instances in the order of the configured instance types.
	//
	// - lowestPrice: creates instances in ascending order of the vCPU unit prices of the instance types.
	//
	// Default value: priority.
	//
	// example:
	//
	// lowestPrice
	SpotAllocationStrategy *string `json:"SpotAllocationStrategy,omitempty" xml:"SpotAllocationStrategy,omitempty"`
	// The number of available instance types. The scaling group evenly creates spot instances based on the most cost-effective instance types. Valid values: 0 to 10.
	//
	// When the MultiAZPolicy parameter is set to COMPOSABLE, the default value is 2.
	//
	// example:
	//
	// 5
	SpotInstancePools *int32 `json:"SpotInstancePools,omitempty" xml:"SpotInstancePools,omitempty"`
	// Specifies whether to enable the spot instance replenishment feature. After this feature is enabled, when the scaling group receives a system message indicating that a spot instance will be reclaimed, the scaling group attempts to create a new instance to replace the spot instance to be reclaimed.
	//
	// example:
	//
	// true
	SpotInstanceRemedy *bool `json:"SpotInstanceRemedy,omitempty" xml:"SpotInstanceRemedy,omitempty"`
	// The timeout period for waiting for an ECS instance to be successfully stopped during a scale-in process. Unit: seconds.
	//
	// Valid values: 30 to 240.
	//
	// > - This parameter takes effect only during a scale-in process when ScalingPolicy is set to release.
	//
	// > - If this parameter is configured, the system waits for a maximum of the StopInstanceTimeout period for the instance to be successfully stopped. After the timeout period elapses, the scale-in process continues regardless of whether the instance is successfully stopped.
	//
	// > - If this parameter is not configured, the system waits for a long time for the instance to be successfully stopped. The scale-in process continues only after the instance is successfully stopped. If the instance fails to be stopped, the scale-in process is rolled back, and the scale-in fails.
	//
	// > - A value of 0 indicates that the configuration of this parameter is canceled.
	//
	// example:
	//
	// 60
	StopInstanceTimeout *int32 `json:"StopInstanceTimeout,omitempty" xml:"StopInstanceTimeout,omitempty"`
	// The IDs of one or more vSwitches.
	//
	// This parameter takes effect only when the network type of the scaling group is VPC. The VPC to which the specified vSwitches belong must be the same as the VPC to which the scaling group belongs.
	//
	// The vSwitches can belong to multiple zones. The priorities of the vSwitches are sorted in ascending order of numbers, where 1 indicates the highest priority. If ECS instances cannot be created in the zone where the vSwitch with the higher priority resides, the vSwitch with the next highest priority is automatically selected to create ECS instances.
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The behavior policy of the scaling group during a zone shift.
	ZoneShiftPolicy *ModifyScalingGroupRequestZoneShiftPolicy `json:"ZoneShiftPolicy,omitempty" xml:"ZoneShiftPolicy,omitempty" type:"Struct"`
}

func (s ModifyScalingGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyScalingGroupRequest) GoString() string {
	return s.String()
}

func (s *ModifyScalingGroupRequest) GetActiveScalingConfigurationId() *string {
	return s.ActiveScalingConfigurationId
}

func (s *ModifyScalingGroupRequest) GetAllocationStrategy() *string {
	return s.AllocationStrategy
}

func (s *ModifyScalingGroupRequest) GetAutoRebalance() *bool {
	return s.AutoRebalance
}

func (s *ModifyScalingGroupRequest) GetAzBalance() *bool {
	return s.AzBalance
}

func (s *ModifyScalingGroupRequest) GetBalanceMode() *string {
	return s.BalanceMode
}

func (s *ModifyScalingGroupRequest) GetCapacityOptions() *ModifyScalingGroupRequestCapacityOptions {
	return s.CapacityOptions
}

func (s *ModifyScalingGroupRequest) GetCompensateWithOnDemand() *bool {
	return s.CompensateWithOnDemand
}

func (s *ModifyScalingGroupRequest) GetCustomPolicyARN() *string {
	return s.CustomPolicyARN
}

func (s *ModifyScalingGroupRequest) GetDefaultCooldown() *int32 {
	return s.DefaultCooldown
}

func (s *ModifyScalingGroupRequest) GetDesiredCapacity() *int32 {
	return s.DesiredCapacity
}

func (s *ModifyScalingGroupRequest) GetDisableDesiredCapacity() *bool {
	return s.DisableDesiredCapacity
}

func (s *ModifyScalingGroupRequest) GetGroupDeletionProtection() *bool {
	return s.GroupDeletionProtection
}

func (s *ModifyScalingGroupRequest) GetHealthCheckType() *string {
	return s.HealthCheckType
}

func (s *ModifyScalingGroupRequest) GetHealthCheckTypes() []*string {
	return s.HealthCheckTypes
}

func (s *ModifyScalingGroupRequest) GetInstanceStartFailurePolicy() *string {
	return s.InstanceStartFailurePolicy
}

func (s *ModifyScalingGroupRequest) GetLaunchTemplateId() *string {
	return s.LaunchTemplateId
}

func (s *ModifyScalingGroupRequest) GetLaunchTemplateOverrides() []*ModifyScalingGroupRequestLaunchTemplateOverrides {
	return s.LaunchTemplateOverrides
}

func (s *ModifyScalingGroupRequest) GetLaunchTemplateVersion() *string {
	return s.LaunchTemplateVersion
}

func (s *ModifyScalingGroupRequest) GetMaxInstanceLifetime() *int32 {
	return s.MaxInstanceLifetime
}

func (s *ModifyScalingGroupRequest) GetMaxSize() *int32 {
	return s.MaxSize
}

func (s *ModifyScalingGroupRequest) GetMinSize() *int32 {
	return s.MinSize
}

func (s *ModifyScalingGroupRequest) GetMultiAZPolicy() *string {
	return s.MultiAZPolicy
}

func (s *ModifyScalingGroupRequest) GetOnDemandBaseCapacity() *int32 {
	return s.OnDemandBaseCapacity
}

func (s *ModifyScalingGroupRequest) GetOnDemandPercentageAboveBaseCapacity() *int32 {
	return s.OnDemandPercentageAboveBaseCapacity
}

func (s *ModifyScalingGroupRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyScalingGroupRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyScalingGroupRequest) GetRemovalPolicies() []*string {
	return s.RemovalPolicies
}

func (s *ModifyScalingGroupRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyScalingGroupRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyScalingGroupRequest) GetScalingGroupId() *string {
	return s.ScalingGroupId
}

func (s *ModifyScalingGroupRequest) GetScalingGroupName() *string {
	return s.ScalingGroupName
}

func (s *ModifyScalingGroupRequest) GetScalingPolicy() *string {
	return s.ScalingPolicy
}

func (s *ModifyScalingGroupRequest) GetSpotAllocationStrategy() *string {
	return s.SpotAllocationStrategy
}

func (s *ModifyScalingGroupRequest) GetSpotInstancePools() *int32 {
	return s.SpotInstancePools
}

func (s *ModifyScalingGroupRequest) GetSpotInstanceRemedy() *bool {
	return s.SpotInstanceRemedy
}

func (s *ModifyScalingGroupRequest) GetStopInstanceTimeout() *int32 {
	return s.StopInstanceTimeout
}

func (s *ModifyScalingGroupRequest) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *ModifyScalingGroupRequest) GetZoneShiftPolicy() *ModifyScalingGroupRequestZoneShiftPolicy {
	return s.ZoneShiftPolicy
}

func (s *ModifyScalingGroupRequest) SetActiveScalingConfigurationId(v string) *ModifyScalingGroupRequest {
	s.ActiveScalingConfigurationId = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetAllocationStrategy(v string) *ModifyScalingGroupRequest {
	s.AllocationStrategy = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetAutoRebalance(v bool) *ModifyScalingGroupRequest {
	s.AutoRebalance = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetAzBalance(v bool) *ModifyScalingGroupRequest {
	s.AzBalance = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetBalanceMode(v string) *ModifyScalingGroupRequest {
	s.BalanceMode = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetCapacityOptions(v *ModifyScalingGroupRequestCapacityOptions) *ModifyScalingGroupRequest {
	s.CapacityOptions = v
	return s
}

func (s *ModifyScalingGroupRequest) SetCompensateWithOnDemand(v bool) *ModifyScalingGroupRequest {
	s.CompensateWithOnDemand = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetCustomPolicyARN(v string) *ModifyScalingGroupRequest {
	s.CustomPolicyARN = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetDefaultCooldown(v int32) *ModifyScalingGroupRequest {
	s.DefaultCooldown = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetDesiredCapacity(v int32) *ModifyScalingGroupRequest {
	s.DesiredCapacity = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetDisableDesiredCapacity(v bool) *ModifyScalingGroupRequest {
	s.DisableDesiredCapacity = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetGroupDeletionProtection(v bool) *ModifyScalingGroupRequest {
	s.GroupDeletionProtection = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetHealthCheckType(v string) *ModifyScalingGroupRequest {
	s.HealthCheckType = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetHealthCheckTypes(v []*string) *ModifyScalingGroupRequest {
	s.HealthCheckTypes = v
	return s
}

func (s *ModifyScalingGroupRequest) SetInstanceStartFailurePolicy(v string) *ModifyScalingGroupRequest {
	s.InstanceStartFailurePolicy = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetLaunchTemplateId(v string) *ModifyScalingGroupRequest {
	s.LaunchTemplateId = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetLaunchTemplateOverrides(v []*ModifyScalingGroupRequestLaunchTemplateOverrides) *ModifyScalingGroupRequest {
	s.LaunchTemplateOverrides = v
	return s
}

func (s *ModifyScalingGroupRequest) SetLaunchTemplateVersion(v string) *ModifyScalingGroupRequest {
	s.LaunchTemplateVersion = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetMaxInstanceLifetime(v int32) *ModifyScalingGroupRequest {
	s.MaxInstanceLifetime = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetMaxSize(v int32) *ModifyScalingGroupRequest {
	s.MaxSize = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetMinSize(v int32) *ModifyScalingGroupRequest {
	s.MinSize = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetMultiAZPolicy(v string) *ModifyScalingGroupRequest {
	s.MultiAZPolicy = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetOnDemandBaseCapacity(v int32) *ModifyScalingGroupRequest {
	s.OnDemandBaseCapacity = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetOnDemandPercentageAboveBaseCapacity(v int32) *ModifyScalingGroupRequest {
	s.OnDemandPercentageAboveBaseCapacity = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetOwnerAccount(v string) *ModifyScalingGroupRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetOwnerId(v int64) *ModifyScalingGroupRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetRemovalPolicies(v []*string) *ModifyScalingGroupRequest {
	s.RemovalPolicies = v
	return s
}

func (s *ModifyScalingGroupRequest) SetResourceOwnerAccount(v string) *ModifyScalingGroupRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetResourceOwnerId(v int64) *ModifyScalingGroupRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetScalingGroupId(v string) *ModifyScalingGroupRequest {
	s.ScalingGroupId = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetScalingGroupName(v string) *ModifyScalingGroupRequest {
	s.ScalingGroupName = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetScalingPolicy(v string) *ModifyScalingGroupRequest {
	s.ScalingPolicy = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetSpotAllocationStrategy(v string) *ModifyScalingGroupRequest {
	s.SpotAllocationStrategy = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetSpotInstancePools(v int32) *ModifyScalingGroupRequest {
	s.SpotInstancePools = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetSpotInstanceRemedy(v bool) *ModifyScalingGroupRequest {
	s.SpotInstanceRemedy = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetStopInstanceTimeout(v int32) *ModifyScalingGroupRequest {
	s.StopInstanceTimeout = &v
	return s
}

func (s *ModifyScalingGroupRequest) SetVSwitchIds(v []*string) *ModifyScalingGroupRequest {
	s.VSwitchIds = v
	return s
}

func (s *ModifyScalingGroupRequest) SetZoneShiftPolicy(v *ModifyScalingGroupRequestZoneShiftPolicy) *ModifyScalingGroupRequest {
	s.ZoneShiftPolicy = v
	return s
}

func (s *ModifyScalingGroupRequest) Validate() error {
	if s.CapacityOptions != nil {
		if err := s.CapacityOptions.Validate(); err != nil {
			return err
		}
	}
	if s.LaunchTemplateOverrides != nil {
		for _, item := range s.LaunchTemplateOverrides {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ZoneShiftPolicy != nil {
		if err := s.ZoneShiftPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModifyScalingGroupRequestCapacityOptions struct {
	// Specifies whether to automatically attempt to create pay-as-you-go instances to meet the required number of ECS instances if the required number of spot instances cannot be created due to price or inventory reasons when the MultiAZPolicy parameter of the CreateScalingGroup operation is set to COST_OPTIMIZED. Valid values:
	//
	// - true
	//
	// - false
	//
	// example:
	//
	// true
	CompensateWithOnDemand *bool `json:"CompensateWithOnDemand,omitempty" xml:"CompensateWithOnDemand,omitempty"`
	// The minimum number of pay-as-you-go instances required in the scaling group. If the number of pay-as-you-go instances in the scaling group is less than this value, the system preferentially creates pay-as-you-go instances. Valid values: 0 to 1000.
	//
	// When the MultiAZPolicy parameter is set to COMPOSABLE, the default value is 0.
	//
	// example:
	//
	// 30
	OnDemandBaseCapacity *int32 `json:"OnDemandBaseCapacity,omitempty" xml:"OnDemandBaseCapacity,omitempty"`
	// The percentage of pay-as-you-go instances among the extra instances that exceed the minimum number of pay-as-you-go instances (OnDemandBaseCapacity) in the scaling group. Valid values: 0 to 100.
	//
	// When the MultiAZPolicy parameter is set to COMPOSABLE, the default value is 100.
	//
	// example:
	//
	// 20
	OnDemandPercentageAboveBaseCapacity *int32 `json:"OnDemandPercentageAboveBaseCapacity,omitempty" xml:"OnDemandPercentageAboveBaseCapacity,omitempty"`
	// The price comparison mode for the cost optimization policy of the scaling group. Valid values:
	//
	// - PricePerUnit: compares prices based on the price per unit of capacity.
	//
	//   The capacity of an instance in the scaling group is equal to the weight configured for the instance type. The default weight is 1, which means one ECS instance occupies a capacity of 1.
	//
	// - PricePerVCpu: compares prices based on the price per vCPU.
	//
	// Default value: PricePerUnit.
	//
	// example:
	//
	// PricePerUnit
	PriceComparisonMode *string `json:"PriceComparisonMode,omitempty" xml:"PriceComparisonMode,omitempty"`
	// Specifies whether to attempt to use spot instances to replace pay-as-you-go capacity when the percentage of pay-as-you-go instances exceeds the OnDemandPercentageAboveBaseCapacity value after CompensateWithOnDemand is enabled. In a common scenario where CompensateWithOnDemand downgrades spot instances to pay-as-you-go instances due to spot inventory or price reasons, this feature attempts to use spot instances to replace the excess pay-as-you-go capacity to avoid long-term retention of pay-as-you-go instances. Valid values:
	//
	// - true
	//
	// - false
	//
	// Default value: false.
	//
	// example:
	//
	// true
	SpotAutoReplaceOnDemand *bool `json:"SpotAutoReplaceOnDemand,omitempty" xml:"SpotAutoReplaceOnDemand,omitempty"`
}

func (s ModifyScalingGroupRequestCapacityOptions) String() string {
	return dara.Prettify(s)
}

func (s ModifyScalingGroupRequestCapacityOptions) GoString() string {
	return s.String()
}

func (s *ModifyScalingGroupRequestCapacityOptions) GetCompensateWithOnDemand() *bool {
	return s.CompensateWithOnDemand
}

func (s *ModifyScalingGroupRequestCapacityOptions) GetOnDemandBaseCapacity() *int32 {
	return s.OnDemandBaseCapacity
}

func (s *ModifyScalingGroupRequestCapacityOptions) GetOnDemandPercentageAboveBaseCapacity() *int32 {
	return s.OnDemandPercentageAboveBaseCapacity
}

func (s *ModifyScalingGroupRequestCapacityOptions) GetPriceComparisonMode() *string {
	return s.PriceComparisonMode
}

func (s *ModifyScalingGroupRequestCapacityOptions) GetSpotAutoReplaceOnDemand() *bool {
	return s.SpotAutoReplaceOnDemand
}

func (s *ModifyScalingGroupRequestCapacityOptions) SetCompensateWithOnDemand(v bool) *ModifyScalingGroupRequestCapacityOptions {
	s.CompensateWithOnDemand = &v
	return s
}

func (s *ModifyScalingGroupRequestCapacityOptions) SetOnDemandBaseCapacity(v int32) *ModifyScalingGroupRequestCapacityOptions {
	s.OnDemandBaseCapacity = &v
	return s
}

func (s *ModifyScalingGroupRequestCapacityOptions) SetOnDemandPercentageAboveBaseCapacity(v int32) *ModifyScalingGroupRequestCapacityOptions {
	s.OnDemandPercentageAboveBaseCapacity = &v
	return s
}

func (s *ModifyScalingGroupRequestCapacityOptions) SetPriceComparisonMode(v string) *ModifyScalingGroupRequestCapacityOptions {
	s.PriceComparisonMode = &v
	return s
}

func (s *ModifyScalingGroupRequestCapacityOptions) SetSpotAutoReplaceOnDemand(v bool) *ModifyScalingGroupRequestCapacityOptions {
	s.SpotAutoReplaceOnDemand = &v
	return s
}

func (s *ModifyScalingGroupRequestCapacityOptions) Validate() error {
	return dara.Validate(s)
}

type ModifyScalingGroupRequestLaunchTemplateOverrides struct {
	// When you need the scaling group to scale based on the capacity of the instance type, specify both this parameter and LaunchTemplateOverrides.WeightedCapacity.
	//
	// This parameter is used to specify the instance type, which overrides the instance type in the launch template.
	//
	// > This parameter takes effect only when the LaunchTemplateId parameter is specified.
	//
	// Valid values of InstanceType: available ECS instance types.
	//
	// example:
	//
	// ecs.c5.xlarge
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// This parameter is used to specify the maximum hourly price for the instance type that overrides the launch template (namely, LaunchTemplateOverride.N.InstanceType). You can specify N values for this parameter to extend the launch template to support N instance types. Valid values of N: 1 to 20.
	//
	// > This parameter takes effect only when the LaunchTemplateId parameter is specified.
	//
	// example:
	//
	// 0.025
	SpotPriceLimit *float32 `json:"SpotPriceLimit,omitempty" xml:"SpotPriceLimit,omitempty"`
	// When you need the scaling group to scale based on the capacity of the instance type, specify this parameter after you specify LaunchTemplateOverrides.InstanceType. The two parameters correspond to each other.
	//
	// This parameter is used to specify the weight of the instance type, which indicates the capacity that a single instance of the instance type represents in the scaling group.
	//
	// A greater weight indicates that fewer instances of this instance type are required to meet the expected capacity.
	//
	// Because performance metrics such as the number of vCPUs and memory size vary among instance types, you can configure different weights for different instance types based on your needs.
	//
	// Example:
	//
	// - Current capacity: 0.
	//
	// - Expected capacity: 6.
	//
	// - Capacity of the ecs.c5.xlarge instance type: 4.
	//
	// To meet the expected capacity, the scaling group scales out two ecs.c5.xlarge instances.
	//
	// > During a scale-out activity, the capacity of the scaling group cannot exceed the sum of the maximum capacity (MaxSize) and the maximum weight of the instance type.
	//
	// Valid values of WeightedCapacity: 1 to 500.
	//
	// example:
	//
	// 4
	WeightedCapacity *int32 `json:"WeightedCapacity,omitempty" xml:"WeightedCapacity,omitempty"`
}

func (s ModifyScalingGroupRequestLaunchTemplateOverrides) String() string {
	return dara.Prettify(s)
}

func (s ModifyScalingGroupRequestLaunchTemplateOverrides) GoString() string {
	return s.String()
}

func (s *ModifyScalingGroupRequestLaunchTemplateOverrides) GetInstanceType() *string {
	return s.InstanceType
}

func (s *ModifyScalingGroupRequestLaunchTemplateOverrides) GetSpotPriceLimit() *float32 {
	return s.SpotPriceLimit
}

func (s *ModifyScalingGroupRequestLaunchTemplateOverrides) GetWeightedCapacity() *int32 {
	return s.WeightedCapacity
}

func (s *ModifyScalingGroupRequestLaunchTemplateOverrides) SetInstanceType(v string) *ModifyScalingGroupRequestLaunchTemplateOverrides {
	s.InstanceType = &v
	return s
}

func (s *ModifyScalingGroupRequestLaunchTemplateOverrides) SetSpotPriceLimit(v float32) *ModifyScalingGroupRequestLaunchTemplateOverrides {
	s.SpotPriceLimit = &v
	return s
}

func (s *ModifyScalingGroupRequestLaunchTemplateOverrides) SetWeightedCapacity(v int32) *ModifyScalingGroupRequestLaunchTemplateOverrides {
	s.WeightedCapacity = &v
	return s
}

func (s *ModifyScalingGroupRequestLaunchTemplateOverrides) Validate() error {
	return dara.Validate(s)
}

type ModifyScalingGroupRequestZoneShiftPolicy struct {
	// The health check behavior for impaired zones. Valid values:
	//
	// - ReplaceUnhealthy: normally replaces unhealthy instances in all zones.
	//
	// - IgnoreUnhealthy: does not replace unhealthy instances in impaired zones, while healthy zones are not affected.
	//
	// example:
	//
	// ReplaceUnhealthy
	ImpairedZoneHealthCheckBehavior *string `json:"ImpairedZoneHealthCheckBehavior,omitempty" xml:"ImpairedZoneHealthCheckBehavior,omitempty"`
	// Blocks scale-in activities triggered by specified types of scaling rules (the blocking scope covers all zones under the scaling group, not just impaired zones) to prevent false scale-in activities caused by falsely improved monitoring metrics due to unreachable instances in impaired zones. Valid values:
	//
	// - StepScalingRule: blocks scale-in activities triggered by step scaling rules.
	//
	// - TargetTrackingScalingRule: blocks scale-in activities triggered by target tracking scaling rules.
	//
	// - None: does not block.
	ScaleInBlockedRuleTypes []*string `json:"ScaleInBlockedRuleTypes,omitempty" xml:"ScaleInBlockedRuleTypes,omitempty" type:"Repeated"`
	// Specifies whether scale-out activities create instances only in healthy zones during a zone shift. Valid values:
	//
	// - true: scale-out activities create instances only in healthy zones (impaired zones are skipped).
	//
	// - false: zones are not restricted, and scale-out activities can create instances in any zone under the scaling group.
	//
	// example:
	//
	// true
	ScaleOutInHealthyZonesOnly *bool `json:"ScaleOutInHealthyZonesOnly,omitempty" xml:"ScaleOutInHealthyZonesOnly,omitempty"`
}

func (s ModifyScalingGroupRequestZoneShiftPolicy) String() string {
	return dara.Prettify(s)
}

func (s ModifyScalingGroupRequestZoneShiftPolicy) GoString() string {
	return s.String()
}

func (s *ModifyScalingGroupRequestZoneShiftPolicy) GetImpairedZoneHealthCheckBehavior() *string {
	return s.ImpairedZoneHealthCheckBehavior
}

func (s *ModifyScalingGroupRequestZoneShiftPolicy) GetScaleInBlockedRuleTypes() []*string {
	return s.ScaleInBlockedRuleTypes
}

func (s *ModifyScalingGroupRequestZoneShiftPolicy) GetScaleOutInHealthyZonesOnly() *bool {
	return s.ScaleOutInHealthyZonesOnly
}

func (s *ModifyScalingGroupRequestZoneShiftPolicy) SetImpairedZoneHealthCheckBehavior(v string) *ModifyScalingGroupRequestZoneShiftPolicy {
	s.ImpairedZoneHealthCheckBehavior = &v
	return s
}

func (s *ModifyScalingGroupRequestZoneShiftPolicy) SetScaleInBlockedRuleTypes(v []*string) *ModifyScalingGroupRequestZoneShiftPolicy {
	s.ScaleInBlockedRuleTypes = v
	return s
}

func (s *ModifyScalingGroupRequestZoneShiftPolicy) SetScaleOutInHealthyZonesOnly(v bool) *ModifyScalingGroupRequestZoneShiftPolicy {
	s.ScaleOutInHealthyZonesOnly = &v
	return s
}

func (s *ModifyScalingGroupRequestZoneShiftPolicy) Validate() error {
	return dara.Validate(s)
}
