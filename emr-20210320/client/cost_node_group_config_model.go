// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCostNodeGroupConfig interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceTypes(v []*CostInstanceType) *CostNodeGroupConfig
	GetInstanceTypes() []*CostInstanceType
	SetMaximalNodeCount(v int32) *CostNodeGroupConfig
	GetMaximalNodeCount() *int32
	SetMinimalNodeCount(v int32) *CostNodeGroupConfig
	GetMinimalNodeCount() *int32
	SetNodeCount(v int32) *CostNodeGroupConfig
	GetNodeCount() *int32
	SetNodeGroupName(v string) *CostNodeGroupConfig
	GetNodeGroupName() *string
	SetNodeGroupType(v string) *CostNodeGroupConfig
	GetNodeGroupType() *string
	SetPaymentType(v string) *CostNodeGroupConfig
	GetPaymentType() *string
}

type CostNodeGroupConfig struct {
	// The list of instance types.
	InstanceTypes []*CostInstanceType `json:"InstanceTypes,omitempty" xml:"InstanceTypes,omitempty" type:"Repeated"`
	// The maximum number of nodes allowed.
	//
	// example:
	//
	// 100
	MaximalNodeCount *int32 `json:"MaximalNodeCount,omitempty" xml:"MaximalNodeCount,omitempty"`
	// The minimum number of nodes allowed.
	//
	// example:
	//
	// 0
	MinimalNodeCount *int32 `json:"MinimalNodeCount,omitempty" xml:"MinimalNodeCount,omitempty"`
	// The number of nodes.
	//
	// example:
	//
	// 1
	NodeCount *int32 `json:"NodeCount,omitempty" xml:"NodeCount,omitempty"`
	// The name of the node group.
	//
	// example:
	//
	// master-1-1
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The node group type. Valid values:
	//
	// - MASTER: management node group.
	//
	// - CORE: storage node group.
	//
	// - TASK: compute node group.
	//
	// example:
	//
	// CORE
	NodeGroupType *string `json:"NodeGroupType,omitempty" xml:"NodeGroupType,omitempty"`
	// The billing method.
	//
	// example:
	//
	// PayAsYouGo
	PaymentType *string `json:"PaymentType,omitempty" xml:"PaymentType,omitempty"`
}

func (s CostNodeGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s CostNodeGroupConfig) GoString() string {
	return s.String()
}

func (s *CostNodeGroupConfig) GetInstanceTypes() []*CostInstanceType {
	return s.InstanceTypes
}

func (s *CostNodeGroupConfig) GetMaximalNodeCount() *int32 {
	return s.MaximalNodeCount
}

func (s *CostNodeGroupConfig) GetMinimalNodeCount() *int32 {
	return s.MinimalNodeCount
}

func (s *CostNodeGroupConfig) GetNodeCount() *int32 {
	return s.NodeCount
}

func (s *CostNodeGroupConfig) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *CostNodeGroupConfig) GetNodeGroupType() *string {
	return s.NodeGroupType
}

func (s *CostNodeGroupConfig) GetPaymentType() *string {
	return s.PaymentType
}

func (s *CostNodeGroupConfig) SetInstanceTypes(v []*CostInstanceType) *CostNodeGroupConfig {
	s.InstanceTypes = v
	return s
}

func (s *CostNodeGroupConfig) SetMaximalNodeCount(v int32) *CostNodeGroupConfig {
	s.MaximalNodeCount = &v
	return s
}

func (s *CostNodeGroupConfig) SetMinimalNodeCount(v int32) *CostNodeGroupConfig {
	s.MinimalNodeCount = &v
	return s
}

func (s *CostNodeGroupConfig) SetNodeCount(v int32) *CostNodeGroupConfig {
	s.NodeCount = &v
	return s
}

func (s *CostNodeGroupConfig) SetNodeGroupName(v string) *CostNodeGroupConfig {
	s.NodeGroupName = &v
	return s
}

func (s *CostNodeGroupConfig) SetNodeGroupType(v string) *CostNodeGroupConfig {
	s.NodeGroupType = &v
	return s
}

func (s *CostNodeGroupConfig) SetPaymentType(v string) *CostNodeGroupConfig {
	s.PaymentType = &v
	return s
}

func (s *CostNodeGroupConfig) Validate() error {
	if s.InstanceTypes != nil {
		for _, item := range s.InstanceTypes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
