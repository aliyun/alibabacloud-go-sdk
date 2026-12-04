// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoRenewal(v bool) *CreateResourceRequest
	GetAutoRenewal() *bool
	SetChargeType(v string) *CreateResourceRequest
	GetChargeType() *string
	SetEcsInstanceCount(v int32) *CreateResourceRequest
	GetEcsInstanceCount() *int32
	SetEcsInstanceType(v string) *CreateResourceRequest
	GetEcsInstanceType() *string
	SetLabels(v map[string]*string) *CreateResourceRequest
	GetLabels() map[string]*string
	SetResourceName(v string) *CreateResourceRequest
	GetResourceName() *string
	SetResourceType(v string) *CreateResourceRequest
	GetResourceType() *string
	SetSelfManagedResourceOptions(v *CreateResourceRequestSelfManagedResourceOptions) *CreateResourceRequest
	GetSelfManagedResourceOptions() *CreateResourceRequestSelfManagedResourceOptions
	SetSystemDiskPerformanceLevel(v string) *CreateResourceRequest
	GetSystemDiskPerformanceLevel() *string
	SetSystemDiskSize(v int32) *CreateResourceRequest
	GetSystemDiskSize() *int32
	SetUsageMode(v string) *CreateResourceRequest
	GetUsageMode() *string
	SetZone(v string) *CreateResourceRequest
	GetZone() *string
}

type CreateResourceRequest struct {
	// Specifies whether to enable auto-renewal. Valid values:
	//
	// - false (default): disables auto-renewal.
	//
	// - true: enables auto-renewal.
	//
	// example:
	//
	// false
	AutoRenewal *bool `json:"AutoRenewal,omitempty" xml:"AutoRenewal,omitempty"`
	// The billing method. Valid values:
	//
	// - PrePaid: subscription.
	//
	// - PostPaid: pay-as-you-go.
	//
	// This parameter is required when ResourceType is set to Dedicated.
	//
	// example:
	//
	// PostPaid
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The number of instances. This parameter is required when ResourceType is set to Dedicated.
	//
	// example:
	//
	// 5
	EcsInstanceCount *int32 `json:"EcsInstanceCount,omitempty" xml:"EcsInstanceCount,omitempty"`
	// The instance type, which corresponds to an ECS instance type. This parameter is required when ResourceType is set to Dedicated.
	//
	// example:
	//
	// ecs.c6.8xlarge
	EcsInstanceType *string `json:"EcsInstanceType,omitempty" xml:"EcsInstanceType,omitempty"`
	// The custom labels.
	//
	// example:
	//
	// {"key":"value"}
	Labels map[string]*string `json:"Labels,omitempty" xml:"Labels,omitempty"`
	// The name of the resource group.
	//
	// example:
	//
	// MyResource
	ResourceName *string `json:"ResourceName,omitempty" xml:"ResourceName,omitempty"`
	// The type of the resource group. Valid values:
	//
	// - Dedicated: dedicated resource group.
	//
	// - SelfManaged: self-managed resource group.
	//
	// To use a self-managed resource group, you must apply to be added to the whitelist.
	//
	// example:
	//
	// Dedicated
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The configuration options for the self-managed resource group.
	SelfManagedResourceOptions *CreateResourceRequestSelfManagedResourceOptions `json:"SelfManagedResourceOptions,omitempty" xml:"SelfManagedResourceOptions,omitempty" type:"Struct"`
	// The performance level (PL) of the system cloud disk for the instance.
	//
	// example:
	//
	// PL1
	SystemDiskPerformanceLevel *string `json:"SystemDiskPerformanceLevel,omitempty" xml:"SystemDiskPerformanceLevel,omitempty"`
	// The size of the system cloud disk. Unit: GiB. Valid values: 200 to 2000. Default value: 200.
	//
	// example:
	//
	// 200
	SystemDiskSize *int32 `json:"SystemDiskSize,omitempty" xml:"SystemDiskSize,omitempty"`
	// The usage mode of the resource group. Valid values: inference (inference service resource group) and sandbox (sandbox resource group).
	//
	// example:
	//
	// inference
	UsageMode *string `json:"UsageMode,omitempty" xml:"UsageMode,omitempty"`
	// The zone where the instance resides.
	//
	// example:
	//
	// cn-shanghai-f
	Zone *string `json:"Zone,omitempty" xml:"Zone,omitempty"`
}

func (s CreateResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateResourceRequest) GoString() string {
	return s.String()
}

func (s *CreateResourceRequest) GetAutoRenewal() *bool {
	return s.AutoRenewal
}

func (s *CreateResourceRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *CreateResourceRequest) GetEcsInstanceCount() *int32 {
	return s.EcsInstanceCount
}

func (s *CreateResourceRequest) GetEcsInstanceType() *string {
	return s.EcsInstanceType
}

func (s *CreateResourceRequest) GetLabels() map[string]*string {
	return s.Labels
}

func (s *CreateResourceRequest) GetResourceName() *string {
	return s.ResourceName
}

func (s *CreateResourceRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *CreateResourceRequest) GetSelfManagedResourceOptions() *CreateResourceRequestSelfManagedResourceOptions {
	return s.SelfManagedResourceOptions
}

func (s *CreateResourceRequest) GetSystemDiskPerformanceLevel() *string {
	return s.SystemDiskPerformanceLevel
}

func (s *CreateResourceRequest) GetSystemDiskSize() *int32 {
	return s.SystemDiskSize
}

func (s *CreateResourceRequest) GetUsageMode() *string {
	return s.UsageMode
}

func (s *CreateResourceRequest) GetZone() *string {
	return s.Zone
}

func (s *CreateResourceRequest) SetAutoRenewal(v bool) *CreateResourceRequest {
	s.AutoRenewal = &v
	return s
}

func (s *CreateResourceRequest) SetChargeType(v string) *CreateResourceRequest {
	s.ChargeType = &v
	return s
}

func (s *CreateResourceRequest) SetEcsInstanceCount(v int32) *CreateResourceRequest {
	s.EcsInstanceCount = &v
	return s
}

func (s *CreateResourceRequest) SetEcsInstanceType(v string) *CreateResourceRequest {
	s.EcsInstanceType = &v
	return s
}

func (s *CreateResourceRequest) SetLabels(v map[string]*string) *CreateResourceRequest {
	s.Labels = v
	return s
}

func (s *CreateResourceRequest) SetResourceName(v string) *CreateResourceRequest {
	s.ResourceName = &v
	return s
}

func (s *CreateResourceRequest) SetResourceType(v string) *CreateResourceRequest {
	s.ResourceType = &v
	return s
}

func (s *CreateResourceRequest) SetSelfManagedResourceOptions(v *CreateResourceRequestSelfManagedResourceOptions) *CreateResourceRequest {
	s.SelfManagedResourceOptions = v
	return s
}

func (s *CreateResourceRequest) SetSystemDiskPerformanceLevel(v string) *CreateResourceRequest {
	s.SystemDiskPerformanceLevel = &v
	return s
}

func (s *CreateResourceRequest) SetSystemDiskSize(v int32) *CreateResourceRequest {
	s.SystemDiskSize = &v
	return s
}

func (s *CreateResourceRequest) SetUsageMode(v string) *CreateResourceRequest {
	s.UsageMode = &v
	return s
}

func (s *CreateResourceRequest) SetZone(v string) *CreateResourceRequest {
	s.Zone = &v
	return s
}

func (s *CreateResourceRequest) Validate() error {
	if s.SelfManagedResourceOptions != nil {
		if err := s.SelfManagedResourceOptions.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateResourceRequestSelfManagedResourceOptions struct {
	// The ID of the self-managed cluster.
	//
	// example:
	//
	// cf0386f250f2545689ca7fdd1cd******
	ExternalClusterId *string `json:"ExternalClusterId,omitempty" xml:"ExternalClusterId,omitempty"`
	// The collection of label key-value pairs for nodes.
	NodeMatchLabels map[string]*string `json:"NodeMatchLabels,omitempty" xml:"NodeMatchLabels,omitempty"`
	// The list of tolerations for node taints.
	NodeTolerations []*CreateResourceRequestSelfManagedResourceOptionsNodeTolerations `json:"NodeTolerations,omitempty" xml:"NodeTolerations,omitempty" type:"Repeated"`
	// The name of the RAM role that is granted permissions related to PAI-EAS.
	//
	// example:
	//
	// clusterrole
	RoleName *string `json:"RoleName,omitempty" xml:"RoleName,omitempty"`
}

func (s CreateResourceRequestSelfManagedResourceOptions) String() string {
	return dara.Prettify(s)
}

func (s CreateResourceRequestSelfManagedResourceOptions) GoString() string {
	return s.String()
}

func (s *CreateResourceRequestSelfManagedResourceOptions) GetExternalClusterId() *string {
	return s.ExternalClusterId
}

func (s *CreateResourceRequestSelfManagedResourceOptions) GetNodeMatchLabels() map[string]*string {
	return s.NodeMatchLabels
}

func (s *CreateResourceRequestSelfManagedResourceOptions) GetNodeTolerations() []*CreateResourceRequestSelfManagedResourceOptionsNodeTolerations {
	return s.NodeTolerations
}

func (s *CreateResourceRequestSelfManagedResourceOptions) GetRoleName() *string {
	return s.RoleName
}

func (s *CreateResourceRequestSelfManagedResourceOptions) SetExternalClusterId(v string) *CreateResourceRequestSelfManagedResourceOptions {
	s.ExternalClusterId = &v
	return s
}

func (s *CreateResourceRequestSelfManagedResourceOptions) SetNodeMatchLabels(v map[string]*string) *CreateResourceRequestSelfManagedResourceOptions {
	s.NodeMatchLabels = v
	return s
}

func (s *CreateResourceRequestSelfManagedResourceOptions) SetNodeTolerations(v []*CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) *CreateResourceRequestSelfManagedResourceOptions {
	s.NodeTolerations = v
	return s
}

func (s *CreateResourceRequestSelfManagedResourceOptions) SetRoleName(v string) *CreateResourceRequestSelfManagedResourceOptions {
	s.RoleName = &v
	return s
}

func (s *CreateResourceRequestSelfManagedResourceOptions) Validate() error {
	if s.NodeTolerations != nil {
		for _, item := range s.NodeTolerations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateResourceRequestSelfManagedResourceOptionsNodeTolerations struct {
	// The effect.
	//
	// example:
	//
	// NoSchedule
	Effect *string `json:"effect,omitempty" xml:"effect,omitempty"`
	// The key.
	//
	// example:
	//
	// key1
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The operator that specifies the relationship between the key and the value.
	//
	// example:
	//
	// Equal
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
	// The value.
	//
	// example:
	//
	// value1
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) String() string {
	return dara.Prettify(s)
}

func (s CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) GoString() string {
	return s.String()
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) GetEffect() *string {
	return s.Effect
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) GetKey() *string {
	return s.Key
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) GetOperator() *string {
	return s.Operator
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) GetValue() *string {
	return s.Value
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) SetEffect(v string) *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations {
	s.Effect = &v
	return s
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) SetKey(v string) *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations {
	s.Key = &v
	return s
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) SetOperator(v string) *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations {
	s.Operator = &v
	return s
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) SetValue(v string) *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations {
	s.Value = &v
	return s
}

func (s *CreateResourceRequestSelfManagedResourceOptionsNodeTolerations) Validate() error {
	return dara.Validate(s)
}
