// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteScalingRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DeleteScalingRuleRequest
	GetInstanceId() *string
	SetNodeGroupId(v string) *DeleteScalingRuleRequest
	GetNodeGroupId() *string
	SetScalingRuleId(v string) *DeleteScalingRuleRequest
	GetScalingRuleId() *string
	SetTriggerType(v string) *DeleteScalingRuleRequest
	GetTriggerType() *string
	SetSchemaVersion(v int32) *DeleteScalingRuleRequest
	GetSchemaVersion() *int32
}

type DeleteScalingRuleRequest struct {
	// The instance ID.
	//
	// example:
	//
	// c-b25e21e24388****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the compute group.
	//
	// This parameter is required.
	//
	// example:
	//
	// ng-3d5ce6454354****
	NodeGroupId *string `json:"NodeGroupId,omitempty" xml:"NodeGroupId,omitempty"`
	// The ID of the scaling rule to be deleted.
	//
	// This parameter is required.
	//
	// example:
	//
	// r-d01a1cac4081s****
	ScalingRuleId *string `json:"ScalingRuleId,omitempty" xml:"ScalingRuleId,omitempty"`
	// The trigger type.
	//
	// This parameter is required.
	//
	// example:
	//
	// TIME_TRIGGER
	TriggerType *string `json:"TriggerType,omitempty" xml:"TriggerType,omitempty"`
	// The protocol version of the scheduled scaling rule.
	//
	// example:
	//
	// 4
	SchemaVersion *int32 `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
}

func (s DeleteScalingRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteScalingRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteScalingRuleRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DeleteScalingRuleRequest) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *DeleteScalingRuleRequest) GetScalingRuleId() *string {
	return s.ScalingRuleId
}

func (s *DeleteScalingRuleRequest) GetTriggerType() *string {
	return s.TriggerType
}

func (s *DeleteScalingRuleRequest) GetSchemaVersion() *int32 {
	return s.SchemaVersion
}

func (s *DeleteScalingRuleRequest) SetInstanceId(v string) *DeleteScalingRuleRequest {
	s.InstanceId = &v
	return s
}

func (s *DeleteScalingRuleRequest) SetNodeGroupId(v string) *DeleteScalingRuleRequest {
	s.NodeGroupId = &v
	return s
}

func (s *DeleteScalingRuleRequest) SetScalingRuleId(v string) *DeleteScalingRuleRequest {
	s.ScalingRuleId = &v
	return s
}

func (s *DeleteScalingRuleRequest) SetTriggerType(v string) *DeleteScalingRuleRequest {
	s.TriggerType = &v
	return s
}

func (s *DeleteScalingRuleRequest) SetSchemaVersion(v int32) *DeleteScalingRuleRequest {
	s.SchemaVersion = &v
	return s
}

func (s *DeleteScalingRuleRequest) Validate() error {
	return dara.Validate(s)
}
