// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyParameterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyParameterRequest
	GetClientToken() *string
	SetDBInstanceId(v string) *ModifyParameterRequest
	GetDBInstanceId() *string
	SetForcerestart(v bool) *ModifyParameterRequest
	GetForcerestart() *bool
	SetOwnerAccount(v string) *ModifyParameterRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyParameterRequest
	GetOwnerId() *int64
	SetParameterGroupId(v string) *ModifyParameterRequest
	GetParameterGroupId() *string
	SetParameters(v string) *ModifyParameterRequest
	GetParameters() *string
	SetResourceOwnerAccount(v string) *ModifyParameterRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyParameterRequest
	GetResourceOwnerId() *int64
	SetSwitchTime(v string) *ModifyParameterRequest
	GetSwitchTime() *string
	SetSwitchTimeMode(v string) *ModifyParameterRequest
	GetSwitchTimeMode() *string
}

type ModifyParameterRequest struct {
	// The client token that is used to ensure the idempotence of the request and prevent duplicate submissions. You can use the client to generate the value, and you must ensure that the value is unique across different requests. The value can contain a maximum of 64 ASCII characters and cannot contain non-ASCII characters.
	//
	// example:
	//
	// ETnLKlblzczshOTUbOCz****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-uf6wjk5****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// Specifies whether to restart the database after the parameters are modified. Valid values:
	//
	// 	- **true**: forces a restart. If any of the modified parameters require a restart, you must set this parameter to true. Otherwise, the modifications do not take effect.
	//
	// 	- **false**: does not force a restart.
	//
	// Default value: **false**.
	//
	// example:
	//
	// false
	Forcerestart *bool   `json:"Forcerestart,omitempty" xml:"Forcerestart,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the parameter template.
	//
	// > 	- If you specify this parameter, you do not need to specify the **Parameters*	- parameter.
	//
	// > 	- If the instance must be restarted to apply the parameter template, you must specify the **Forcerestart*	- parameter.
	//
	// example:
	//
	// rpg-****
	ParameterGroupId *string `json:"ParameterGroupId,omitempty" xml:"ParameterGroupId,omitempty"`
	// The JSON string of parameters and their values. All parameter values are of the string type. Format: {"ParameterName1":"ParameterValue1","ParameterName2":"ParameterValue2"...}. You can call the DescribeParameterTemplates operation to query parameter names and values.
	//
	// >If you specify this parameter, you do not need to specify the **ParameterGroupId*	- parameter.
	//
	// example:
	//
	// {"delayed_insert_timeout":"600","max_length_for_sort_data":"2048"}
	Parameters           *string `json:"Parameters,omitempty" xml:"Parameters,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The time when the parameter modifications take effect. Specify the time in the <i>yyyy-MM-dd</i>T<i>HH:mm:ss</i>Z format. The time must be in UTC.
	//
	// >The specified time must be later than the current time.
	//
	// example:
	//
	// 2022-05-06T09:24:00Z
	SwitchTime *string `json:"SwitchTime,omitempty" xml:"SwitchTime,omitempty"`
	// The time when the parameter modifications take effect. Valid values:
	//
	// 	- **Immediate**: takes effect immediately. This is the default value.
	//
	// 	- **MaintainTime**: takes effect within the maintenance window of the instance. You can call the ModifyDBInstanceMaintainTime operation to modify the maintenance window.
	//
	// 	- **ScheduleTime**: takes effect at a specified time. If you set this parameter to ScheduleTime, you must also specify the **SwitchTime*	- parameter.
	//
	// example:
	//
	// ScheduleTime
	SwitchTimeMode *string `json:"SwitchTimeMode,omitempty" xml:"SwitchTimeMode,omitempty"`
}

func (s ModifyParameterRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyParameterRequest) GoString() string {
	return s.String()
}

func (s *ModifyParameterRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyParameterRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifyParameterRequest) GetForcerestart() *bool {
	return s.Forcerestart
}

func (s *ModifyParameterRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyParameterRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyParameterRequest) GetParameterGroupId() *string {
	return s.ParameterGroupId
}

func (s *ModifyParameterRequest) GetParameters() *string {
	return s.Parameters
}

func (s *ModifyParameterRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyParameterRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyParameterRequest) GetSwitchTime() *string {
	return s.SwitchTime
}

func (s *ModifyParameterRequest) GetSwitchTimeMode() *string {
	return s.SwitchTimeMode
}

func (s *ModifyParameterRequest) SetClientToken(v string) *ModifyParameterRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyParameterRequest) SetDBInstanceId(v string) *ModifyParameterRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifyParameterRequest) SetForcerestart(v bool) *ModifyParameterRequest {
	s.Forcerestart = &v
	return s
}

func (s *ModifyParameterRequest) SetOwnerAccount(v string) *ModifyParameterRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyParameterRequest) SetOwnerId(v int64) *ModifyParameterRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyParameterRequest) SetParameterGroupId(v string) *ModifyParameterRequest {
	s.ParameterGroupId = &v
	return s
}

func (s *ModifyParameterRequest) SetParameters(v string) *ModifyParameterRequest {
	s.Parameters = &v
	return s
}

func (s *ModifyParameterRequest) SetResourceOwnerAccount(v string) *ModifyParameterRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyParameterRequest) SetResourceOwnerId(v int64) *ModifyParameterRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyParameterRequest) SetSwitchTime(v string) *ModifyParameterRequest {
	s.SwitchTime = &v
	return s
}

func (s *ModifyParameterRequest) SetSwitchTimeMode(v string) *ModifyParameterRequest {
	s.SwitchTimeMode = &v
	return s
}

func (s *ModifyParameterRequest) Validate() error {
	return dara.Validate(s)
}
