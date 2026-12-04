// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConcurrency(v int64) *ModifyInstanceRequest
	GetConcurrency() *int64
	SetDescription(v string) *ModifyInstanceRequest
	GetDescription() *string
	SetInstanceId(v string) *ModifyInstanceRequest
	GetInstanceId() *string
	SetName(v string) *ModifyInstanceRequest
	GetName() *string
	SetSharedConcurrencyEnabled(v bool) *ModifyInstanceRequest
	GetSharedConcurrencyEnabled() *bool
	SetSharedHybridConcurrencyEnabled(v bool) *ModifyInstanceRequest
	GetSharedHybridConcurrencyEnabled() *bool
}

type ModifyInstanceRequest struct {
	// The maximum concurrency of the instance.
	//
	// example:
	//
	// 10
	Concurrency *int64 `json:"Concurrency,omitempty" xml:"Concurrency,omitempty"`
	// The description.
	//
	// example:
	//
	// Description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12f407b22cbe4890ac595f09985848d5
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The instance name.
	//
	// example:
	//
	// Sample resource
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether to enable subscription sharing at the current level. This setting is independent of the hybrid sharing setting, and valid script values are controlled by the corresponding setting of the parent instance. If this parameter is not specified, the value remains unchanged. An explicit value of false takes effect.
	SharedConcurrencyEnabled *bool `json:"SharedConcurrencyEnabled,omitempty" xml:"SharedConcurrencyEnabled,omitempty"`
	// Specifies whether to enable hybrid sharing at the current level. This setting takes effect only for HYBRID, and valid script values are controlled by the corresponding setting of the parent instance. If this parameter is not specified, the value remains unchanged. An explicit value of false takes effect.
	SharedHybridConcurrencyEnabled *bool `json:"SharedHybridConcurrencyEnabled,omitempty" xml:"SharedHybridConcurrencyEnabled,omitempty"`
}

func (s ModifyInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstanceRequest) GoString() string {
	return s.String()
}

func (s *ModifyInstanceRequest) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *ModifyInstanceRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyInstanceRequest) GetName() *string {
	return s.Name
}

func (s *ModifyInstanceRequest) GetSharedConcurrencyEnabled() *bool {
	return s.SharedConcurrencyEnabled
}

func (s *ModifyInstanceRequest) GetSharedHybridConcurrencyEnabled() *bool {
	return s.SharedHybridConcurrencyEnabled
}

func (s *ModifyInstanceRequest) SetConcurrency(v int64) *ModifyInstanceRequest {
	s.Concurrency = &v
	return s
}

func (s *ModifyInstanceRequest) SetDescription(v string) *ModifyInstanceRequest {
	s.Description = &v
	return s
}

func (s *ModifyInstanceRequest) SetInstanceId(v string) *ModifyInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyInstanceRequest) SetName(v string) *ModifyInstanceRequest {
	s.Name = &v
	return s
}

func (s *ModifyInstanceRequest) SetSharedConcurrencyEnabled(v bool) *ModifyInstanceRequest {
	s.SharedConcurrencyEnabled = &v
	return s
}

func (s *ModifyInstanceRequest) SetSharedHybridConcurrencyEnabled(v bool) *ModifyInstanceRequest {
	s.SharedHybridConcurrencyEnabled = &v
	return s
}

func (s *ModifyInstanceRequest) Validate() error {
	return dara.Validate(s)
}
