// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyJVSInstanceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentVersion(v string) *ModifyJVSInstanceShrinkRequest
	GetAgentVersion() *string
	SetApplyToAll(v bool) *ModifyJVSInstanceShrinkRequest
	GetApplyToAll() *bool
	SetCreditConfig(v []*ModifyJVSInstanceShrinkRequestCreditConfig) *ModifyJVSInstanceShrinkRequest
	GetCreditConfig() []*ModifyJVSInstanceShrinkRequestCreditConfig
	SetDisplayConfigShrink(v string) *ModifyJVSInstanceShrinkRequest
	GetDisplayConfigShrink() *string
	SetImageId(v string) *ModifyJVSInstanceShrinkRequest
	GetImageId() *string
	SetInstanceIds(v []*string) *ModifyJVSInstanceShrinkRequest
	GetInstanceIds() []*string
	SetInstanceName(v string) *ModifyJVSInstanceShrinkRequest
	GetInstanceName() *string
}

type ModifyJVSInstanceShrinkRequest struct {
	// The target version of AI Engine, such as 2607W1. You can also set this parameter to latest to automatically resolve to the latest available version.
	//
	// example:
	//
	// latest
	AgentVersion *string `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	// Specifies whether to apply the configuration to all instances.
	//
	// example:
	//
	// true
	ApplyToAll *bool `json:"ApplyToAll,omitempty" xml:"ApplyToAll,omitempty"`
	// The Credit limit configuration. If you submit the configuration multiple times, the subsequent configurations overwrite the previous ones.
	CreditConfig []*ModifyJVSInstanceShrinkRequestCreditConfig `json:"CreditConfig,omitempty" xml:"CreditConfig,omitempty" type:"Repeated"`
	// The custom display configuration. This parameter is optional. If you do not specify this parameter, the display configuration remains unchanged. If you specify this parameter, it must contain at least one valid sub-field. Empty objects or null values are not accepted. Unspecified sub-fields retain their saved values for the node. ResolutionWidth and ResolutionHeight must be specified together. If you specify only one of them, the InvalidDisplayConfig error is returned. Valid values for Dpi range from 120 to 600. Dpi is supported only by matrix (CPS) nodes. If the target node contains an instance group (VM), specifying Dpi returns the InvalidDpi error for the entire batch. The effective time varies by node type. Modifications to an instance group (VM) take effect immediately. Modifications to a matrix (CPS) take effect after the next container creation, such as a restart or reset. This operation does not automatically restart the node.
	DisplayConfigShrink *string `json:"DisplayConfig,omitempty" xml:"DisplayConfig,omitempty"`
	// The image ID.
	//
	// example:
	//
	// imgc-075cllfeuazh0****
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The list of instance IDs.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The instance name.
	//
	// example:
	//
	// defaultInstanceName
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
}

func (s ModifyJVSInstanceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyJVSInstanceShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyJVSInstanceShrinkRequest) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *ModifyJVSInstanceShrinkRequest) GetApplyToAll() *bool {
	return s.ApplyToAll
}

func (s *ModifyJVSInstanceShrinkRequest) GetCreditConfig() []*ModifyJVSInstanceShrinkRequestCreditConfig {
	return s.CreditConfig
}

func (s *ModifyJVSInstanceShrinkRequest) GetDisplayConfigShrink() *string {
	return s.DisplayConfigShrink
}

func (s *ModifyJVSInstanceShrinkRequest) GetImageId() *string {
	return s.ImageId
}

func (s *ModifyJVSInstanceShrinkRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *ModifyJVSInstanceShrinkRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ModifyJVSInstanceShrinkRequest) SetAgentVersion(v string) *ModifyJVSInstanceShrinkRequest {
	s.AgentVersion = &v
	return s
}

func (s *ModifyJVSInstanceShrinkRequest) SetApplyToAll(v bool) *ModifyJVSInstanceShrinkRequest {
	s.ApplyToAll = &v
	return s
}

func (s *ModifyJVSInstanceShrinkRequest) SetCreditConfig(v []*ModifyJVSInstanceShrinkRequestCreditConfig) *ModifyJVSInstanceShrinkRequest {
	s.CreditConfig = v
	return s
}

func (s *ModifyJVSInstanceShrinkRequest) SetDisplayConfigShrink(v string) *ModifyJVSInstanceShrinkRequest {
	s.DisplayConfigShrink = &v
	return s
}

func (s *ModifyJVSInstanceShrinkRequest) SetImageId(v string) *ModifyJVSInstanceShrinkRequest {
	s.ImageId = &v
	return s
}

func (s *ModifyJVSInstanceShrinkRequest) SetInstanceIds(v []*string) *ModifyJVSInstanceShrinkRequest {
	s.InstanceIds = v
	return s
}

func (s *ModifyJVSInstanceShrinkRequest) SetInstanceName(v string) *ModifyJVSInstanceShrinkRequest {
	s.InstanceName = &v
	return s
}

func (s *ModifyJVSInstanceShrinkRequest) Validate() error {
	if s.CreditConfig != nil {
		for _, item := range s.CreditConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyJVSInstanceShrinkRequestCreditConfig struct {
	// The credit limit.
	//
	// example:
	//
	// 10
	CreditLimit *int64 `json:"CreditLimit,omitempty" xml:"CreditLimit,omitempty"`
	// The dimension of the current credit.
	//
	// example:
	//
	// day
	LimitPeriod *string `json:"LimitPeriod,omitempty" xml:"LimitPeriod,omitempty"`
}

func (s ModifyJVSInstanceShrinkRequestCreditConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyJVSInstanceShrinkRequestCreditConfig) GoString() string {
	return s.String()
}

func (s *ModifyJVSInstanceShrinkRequestCreditConfig) GetCreditLimit() *int64 {
	return s.CreditLimit
}

func (s *ModifyJVSInstanceShrinkRequestCreditConfig) GetLimitPeriod() *string {
	return s.LimitPeriod
}

func (s *ModifyJVSInstanceShrinkRequestCreditConfig) SetCreditLimit(v int64) *ModifyJVSInstanceShrinkRequestCreditConfig {
	s.CreditLimit = &v
	return s
}

func (s *ModifyJVSInstanceShrinkRequestCreditConfig) SetLimitPeriod(v string) *ModifyJVSInstanceShrinkRequestCreditConfig {
	s.LimitPeriod = &v
	return s
}

func (s *ModifyJVSInstanceShrinkRequestCreditConfig) Validate() error {
	return dara.Validate(s)
}
