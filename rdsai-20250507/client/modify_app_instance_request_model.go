// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAppInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBranchName(v string) *ModifyAppInstanceRequest
	GetBranchName() *string
	SetClientToken(v string) *ModifyAppInstanceRequest
	GetClientToken() *string
	SetComponents(v []*ModifyAppInstanceRequestComponents) *ModifyAppInstanceRequest
	GetComponents() []*ModifyAppInstanceRequestComponents
	SetDBInstanceName(v string) *ModifyAppInstanceRequest
	GetDBInstanceName() *string
	SetInstanceClass(v string) *ModifyAppInstanceRequest
	GetInstanceClass() *string
	SetInstanceName(v string) *ModifyAppInstanceRequest
	GetInstanceName() *string
	SetMigrationMode(v string) *ModifyAppInstanceRequest
	GetMigrationMode() *string
	SetRegionId(v string) *ModifyAppInstanceRequest
	GetRegionId() *string
	SetVSwitchId(v string) *ModifyAppInstanceRequest
	GetVSwitchId() *string
}

type ModifyAppInstanceRequest struct {
	// The reserved parameter.
	//
	// example:
	//
	// Reserved parameter
	BranchName *string `json:"BranchName,omitempty" xml:"BranchName,omitempty"`
	// The idempotency parameter.
	//
	// example:
	//
	// ETnLKlblzczshOTUbOCz****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The list of modules.
	Components []*ModifyAppInstanceRequestComponents `json:"Components,omitempty" xml:"Components,omitempty" type:"Repeated"`
	// The instance ID of the ApsaraDB RDS for PostgreSQL database connected to the AI application.
	//
	// <notice>Only **newly purchased empty ApsaraDB RDS for PostgreSQL instances*	- are supported. The major engine version must be **17**, and the minor engine version must be **20250630 or later**.</notice>
	//
	// example:
	//
	// pgm-2ze49qv594vi****
	DBInstanceName *string `json:"DBInstanceName,omitempty" xml:"DBInstanceName,omitempty"`
	// The instance type. Currently, only **rdsai.supabase.basic*	- is supported.
	//
	// example:
	//
	// rdsai.supabase.basic
	InstanceClass *string `json:"InstanceClass,omitempty" xml:"InstanceClass,omitempty"`
	// The instance ID of the AI application.
	//
	// example:
	//
	// ra-8moov5lxba****
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The reserved parameter.
	//
	// example:
	//
	// Reserved parameter
	MigrationMode *string `json:"MigrationMode,omitempty" xml:"MigrationMode,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The reserved parameter.
	//
	// example:
	//
	// Reserved parameter
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
}

func (s ModifyAppInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAppInstanceRequest) GoString() string {
	return s.String()
}

func (s *ModifyAppInstanceRequest) GetBranchName() *string {
	return s.BranchName
}

func (s *ModifyAppInstanceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyAppInstanceRequest) GetComponents() []*ModifyAppInstanceRequestComponents {
	return s.Components
}

func (s *ModifyAppInstanceRequest) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *ModifyAppInstanceRequest) GetInstanceClass() *string {
	return s.InstanceClass
}

func (s *ModifyAppInstanceRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ModifyAppInstanceRequest) GetMigrationMode() *string {
	return s.MigrationMode
}

func (s *ModifyAppInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyAppInstanceRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *ModifyAppInstanceRequest) SetBranchName(v string) *ModifyAppInstanceRequest {
	s.BranchName = &v
	return s
}

func (s *ModifyAppInstanceRequest) SetClientToken(v string) *ModifyAppInstanceRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyAppInstanceRequest) SetComponents(v []*ModifyAppInstanceRequestComponents) *ModifyAppInstanceRequest {
	s.Components = v
	return s
}

func (s *ModifyAppInstanceRequest) SetDBInstanceName(v string) *ModifyAppInstanceRequest {
	s.DBInstanceName = &v
	return s
}

func (s *ModifyAppInstanceRequest) SetInstanceClass(v string) *ModifyAppInstanceRequest {
	s.InstanceClass = &v
	return s
}

func (s *ModifyAppInstanceRequest) SetInstanceName(v string) *ModifyAppInstanceRequest {
	s.InstanceName = &v
	return s
}

func (s *ModifyAppInstanceRequest) SetMigrationMode(v string) *ModifyAppInstanceRequest {
	s.MigrationMode = &v
	return s
}

func (s *ModifyAppInstanceRequest) SetRegionId(v string) *ModifyAppInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyAppInstanceRequest) SetVSwitchId(v string) *ModifyAppInstanceRequest {
	s.VSwitchId = &v
	return s
}

func (s *ModifyAppInstanceRequest) Validate() error {
	if s.Components != nil {
		for _, item := range s.Components {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyAppInstanceRequestComponents struct {
	// The module status.
	//
	// example:
	//
	// enable
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The module type.
	//
	// example:
	//
	// supabase
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifyAppInstanceRequestComponents) String() string {
	return dara.Prettify(s)
}

func (s ModifyAppInstanceRequestComponents) GoString() string {
	return s.String()
}

func (s *ModifyAppInstanceRequestComponents) GetStatus() *string {
	return s.Status
}

func (s *ModifyAppInstanceRequestComponents) GetType() *string {
	return s.Type
}

func (s *ModifyAppInstanceRequestComponents) SetStatus(v string) *ModifyAppInstanceRequestComponents {
	s.Status = &v
	return s
}

func (s *ModifyAppInstanceRequestComponents) SetType(v string) *ModifyAppInstanceRequestComponents {
	s.Type = &v
	return s
}

func (s *ModifyAppInstanceRequestComponents) Validate() error {
	return dara.Validate(s)
}
