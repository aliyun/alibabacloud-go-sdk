// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyJVSInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentVersion(v string) *ModifyJVSInstanceRequest
	GetAgentVersion() *string
	SetApplyToAll(v bool) *ModifyJVSInstanceRequest
	GetApplyToAll() *bool
	SetCreditConfig(v []*ModifyJVSInstanceRequestCreditConfig) *ModifyJVSInstanceRequest
	GetCreditConfig() []*ModifyJVSInstanceRequestCreditConfig
	SetDisplayConfig(v *ModifyJVSInstanceRequestDisplayConfig) *ModifyJVSInstanceRequest
	GetDisplayConfig() *ModifyJVSInstanceRequestDisplayConfig
	SetImageId(v string) *ModifyJVSInstanceRequest
	GetImageId() *string
	SetInstanceIds(v []*string) *ModifyJVSInstanceRequest
	GetInstanceIds() []*string
	SetInstanceName(v string) *ModifyJVSInstanceRequest
	GetInstanceName() *string
}

type ModifyJVSInstanceRequest struct {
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
	CreditConfig []*ModifyJVSInstanceRequestCreditConfig `json:"CreditConfig,omitempty" xml:"CreditConfig,omitempty" type:"Repeated"`
	// The custom display configuration. This parameter is optional. If you do not specify this parameter, the display configuration remains unchanged. If you specify this parameter, it must contain at least one valid sub-field. Empty objects or null values are not accepted. Unspecified sub-fields retain their saved values for the node. ResolutionWidth and ResolutionHeight must be specified together. If you specify only one of them, the InvalidDisplayConfig error is returned. Valid values for Dpi range from 120 to 600. Dpi is supported only by matrix (CPS) nodes. If the target node contains an instance group (VM), specifying Dpi returns the InvalidDpi error for the entire batch. The effective time varies by node type. Modifications to an instance group (VM) take effect immediately. Modifications to a matrix (CPS) take effect after the next container creation, such as a restart or reset. This operation does not automatically restart the node.
	DisplayConfig *ModifyJVSInstanceRequestDisplayConfig `json:"DisplayConfig,omitempty" xml:"DisplayConfig,omitempty" type:"Struct"`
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

func (s ModifyJVSInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyJVSInstanceRequest) GoString() string {
	return s.String()
}

func (s *ModifyJVSInstanceRequest) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *ModifyJVSInstanceRequest) GetApplyToAll() *bool {
	return s.ApplyToAll
}

func (s *ModifyJVSInstanceRequest) GetCreditConfig() []*ModifyJVSInstanceRequestCreditConfig {
	return s.CreditConfig
}

func (s *ModifyJVSInstanceRequest) GetDisplayConfig() *ModifyJVSInstanceRequestDisplayConfig {
	return s.DisplayConfig
}

func (s *ModifyJVSInstanceRequest) GetImageId() *string {
	return s.ImageId
}

func (s *ModifyJVSInstanceRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *ModifyJVSInstanceRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ModifyJVSInstanceRequest) SetAgentVersion(v string) *ModifyJVSInstanceRequest {
	s.AgentVersion = &v
	return s
}

func (s *ModifyJVSInstanceRequest) SetApplyToAll(v bool) *ModifyJVSInstanceRequest {
	s.ApplyToAll = &v
	return s
}

func (s *ModifyJVSInstanceRequest) SetCreditConfig(v []*ModifyJVSInstanceRequestCreditConfig) *ModifyJVSInstanceRequest {
	s.CreditConfig = v
	return s
}

func (s *ModifyJVSInstanceRequest) SetDisplayConfig(v *ModifyJVSInstanceRequestDisplayConfig) *ModifyJVSInstanceRequest {
	s.DisplayConfig = v
	return s
}

func (s *ModifyJVSInstanceRequest) SetImageId(v string) *ModifyJVSInstanceRequest {
	s.ImageId = &v
	return s
}

func (s *ModifyJVSInstanceRequest) SetInstanceIds(v []*string) *ModifyJVSInstanceRequest {
	s.InstanceIds = v
	return s
}

func (s *ModifyJVSInstanceRequest) SetInstanceName(v string) *ModifyJVSInstanceRequest {
	s.InstanceName = &v
	return s
}

func (s *ModifyJVSInstanceRequest) Validate() error {
	if s.CreditConfig != nil {
		for _, item := range s.CreditConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DisplayConfig != nil {
		if err := s.DisplayConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModifyJVSInstanceRequestCreditConfig struct {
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

func (s ModifyJVSInstanceRequestCreditConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyJVSInstanceRequestCreditConfig) GoString() string {
	return s.String()
}

func (s *ModifyJVSInstanceRequestCreditConfig) GetCreditLimit() *int64 {
	return s.CreditLimit
}

func (s *ModifyJVSInstanceRequestCreditConfig) GetLimitPeriod() *string {
	return s.LimitPeriod
}

func (s *ModifyJVSInstanceRequestCreditConfig) SetCreditLimit(v int64) *ModifyJVSInstanceRequestCreditConfig {
	s.CreditLimit = &v
	return s
}

func (s *ModifyJVSInstanceRequestCreditConfig) SetLimitPeriod(v string) *ModifyJVSInstanceRequestCreditConfig {
	s.LimitPeriod = &v
	return s
}

func (s *ModifyJVSInstanceRequestCreditConfig) Validate() error {
	return dara.Validate(s)
}

type ModifyJVSInstanceRequestDisplayConfig struct {
	// The display density in DPI. Valid values: 120 to 600. The value must be an integer. This parameter is supported only by the matrix (CPS) form. The instance group (VM) form does not support display density. If you specify this parameter for an instance group, InvalidDpi is returned for the entire batch. The display density for the instance group form is derived from the resolution. If you do not specify this parameter, the saved value of the node is retained.
	//
	// example:
	//
	// 480
	Dpi *int32 `json:"Dpi,omitempty" xml:"Dpi,omitempty"`
	// The resolution height in pixels. The value must be an even number. The valid values vary by instance form: 300 to 3000 for an instance group (VM), and 480 to 2640 for a matrix (CPS). This parameter must be specified together with ResolutionWidth. If you do not specify this parameter, the saved height of the node is retained. The width and height are validated separately, and there are no restrictions on the aspect ratio or the size relationship between width and height.
	//
	// example:
	//
	// 1920
	ResolutionHeight *int32 `json:"ResolutionHeight,omitempty" xml:"ResolutionHeight,omitempty"`
	// The resolution width in pixels. The value must be an even number. The valid values vary by instance form: 300 to 3000 for an instance group (VM), and 480 to 2640 for a matrix (CPS). This parameter must be specified together with ResolutionHeight. If you do not specify this parameter, the saved width of the node is retained. If the value exceeds the valid range for the corresponding form, InvalidResolution is returned. The valid range for the matrix form is determined by the server configuration.
	//
	// example:
	//
	// 1080
	ResolutionWidth *int32 `json:"ResolutionWidth,omitempty" xml:"ResolutionWidth,omitempty"`
}

func (s ModifyJVSInstanceRequestDisplayConfig) String() string {
	return dara.Prettify(s)
}

func (s ModifyJVSInstanceRequestDisplayConfig) GoString() string {
	return s.String()
}

func (s *ModifyJVSInstanceRequestDisplayConfig) GetDpi() *int32 {
	return s.Dpi
}

func (s *ModifyJVSInstanceRequestDisplayConfig) GetResolutionHeight() *int32 {
	return s.ResolutionHeight
}

func (s *ModifyJVSInstanceRequestDisplayConfig) GetResolutionWidth() *int32 {
	return s.ResolutionWidth
}

func (s *ModifyJVSInstanceRequestDisplayConfig) SetDpi(v int32) *ModifyJVSInstanceRequestDisplayConfig {
	s.Dpi = &v
	return s
}

func (s *ModifyJVSInstanceRequestDisplayConfig) SetResolutionHeight(v int32) *ModifyJVSInstanceRequestDisplayConfig {
	s.ResolutionHeight = &v
	return s
}

func (s *ModifyJVSInstanceRequestDisplayConfig) SetResolutionWidth(v int32) *ModifyJVSInstanceRequestDisplayConfig {
	s.ResolutionWidth = &v
	return s
}

func (s *ModifyJVSInstanceRequestDisplayConfig) Validate() error {
	return dara.Validate(s)
}
