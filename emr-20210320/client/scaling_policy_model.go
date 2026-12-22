// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iScalingPolicy interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *ScalingPolicy
	GetClusterId() *string
	SetConstraints(v *ManagedScalingConstraints) *ScalingPolicy
	GetConstraints() *ManagedScalingConstraints
	SetDisabled(v bool) *ScalingPolicy
	GetDisabled() *bool
	SetNodeGroupId(v string) *ScalingPolicy
	GetNodeGroupId() *string
	SetNodeGroupName(v string) *ScalingPolicy
	GetNodeGroupName() *string
	SetScalingPolicyId(v string) *ScalingPolicy
	GetScalingPolicyId() *string
	SetScalingPolicyType(v string) *ScalingPolicy
	GetScalingPolicyType() *string
	SetScalingRules(v []*ScalingRule) *ScalingPolicy
	GetScalingRules() []*ScalingRule
}

type ScalingPolicy struct {
	// The cluster ID.
	//
	// example:
	//
	// c-b933c5aac8fe****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The constraints on the minimum and maximum number of nodes in the node group.
	Constraints *ManagedScalingConstraints `json:"Constraints,omitempty" xml:"Constraints,omitempty"`
	// Specifies whether it is enabled.
	Disabled *bool `json:"Disabled,omitempty" xml:"Disabled,omitempty"`
	// The node group ID.
	//
	// example:
	//
	// ng-869471354ecd****
	NodeGroupId *string `json:"NodeGroupId,omitempty" xml:"NodeGroupId,omitempty"`
	// The node group name.
	//
	// example:
	//
	// core-1
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The elastic scaling policy ID.
	//
	// example:
	//
	// asp-asduwe23znl***
	ScalingPolicyId *string `json:"ScalingPolicyId,omitempty" xml:"ScalingPolicyId,omitempty"`
	// The elastic scaling type.
	//
	// example:
	//
	// AUTO / MANAGED
	ScalingPolicyType *string `json:"ScalingPolicyType,omitempty" xml:"ScalingPolicyType,omitempty"`
	// The elastic scaling rules.
	ScalingRules []*ScalingRule `json:"ScalingRules,omitempty" xml:"ScalingRules,omitempty" type:"Repeated"`
}

func (s ScalingPolicy) String() string {
	return dara.Prettify(s)
}

func (s ScalingPolicy) GoString() string {
	return s.String()
}

func (s *ScalingPolicy) GetClusterId() *string {
	return s.ClusterId
}

func (s *ScalingPolicy) GetConstraints() *ManagedScalingConstraints {
	return s.Constraints
}

func (s *ScalingPolicy) GetDisabled() *bool {
	return s.Disabled
}

func (s *ScalingPolicy) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *ScalingPolicy) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *ScalingPolicy) GetScalingPolicyId() *string {
	return s.ScalingPolicyId
}

func (s *ScalingPolicy) GetScalingPolicyType() *string {
	return s.ScalingPolicyType
}

func (s *ScalingPolicy) GetScalingRules() []*ScalingRule {
	return s.ScalingRules
}

func (s *ScalingPolicy) SetClusterId(v string) *ScalingPolicy {
	s.ClusterId = &v
	return s
}

func (s *ScalingPolicy) SetConstraints(v *ManagedScalingConstraints) *ScalingPolicy {
	s.Constraints = v
	return s
}

func (s *ScalingPolicy) SetDisabled(v bool) *ScalingPolicy {
	s.Disabled = &v
	return s
}

func (s *ScalingPolicy) SetNodeGroupId(v string) *ScalingPolicy {
	s.NodeGroupId = &v
	return s
}

func (s *ScalingPolicy) SetNodeGroupName(v string) *ScalingPolicy {
	s.NodeGroupName = &v
	return s
}

func (s *ScalingPolicy) SetScalingPolicyId(v string) *ScalingPolicy {
	s.ScalingPolicyId = &v
	return s
}

func (s *ScalingPolicy) SetScalingPolicyType(v string) *ScalingPolicy {
	s.ScalingPolicyType = &v
	return s
}

func (s *ScalingPolicy) SetScalingRules(v []*ScalingRule) *ScalingPolicy {
	s.ScalingRules = v
	return s
}

func (s *ScalingPolicy) Validate() error {
	if s.Constraints != nil {
		if err := s.Constraints.Validate(); err != nil {
			return err
		}
	}
	if s.ScalingRules != nil {
		for _, item := range s.ScalingRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
