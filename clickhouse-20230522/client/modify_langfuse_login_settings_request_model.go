// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLangfuseLoginSettingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *ModifyLangfuseLoginSettingsRequest
	GetDBInstanceId() *string
	SetDisableSignup(v bool) *ModifyLangfuseLoginSettingsRequest
	GetDisableSignup() *bool
	SetDisableUsernamePassword(v bool) *ModifyLangfuseLoginSettingsRequest
	GetDisableUsernamePassword() *bool
	SetLoginEndpointType(v string) *ModifyLangfuseLoginSettingsRequest
	GetLoginEndpointType() *string
	SetRegionId(v string) *ModifyLangfuseLoginSettingsRequest
	GetRegionId() *string
}

type ModifyLangfuseLoginSettingsRequest struct {
	// The Langfuse instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// lfs-bp1*****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// Specifies whether to disable registration through the Langfuse UI. Valid values:
	//
	// - true: Registration is disabled.
	//
	// - false: Registration is allowed.
	//
	// This parameter is required.
	DisableSignup *bool `json:"DisableSignup,omitempty" xml:"DisableSignup,omitempty"`
	// Specifies whether to disable username and password logon. Valid values:
	//
	// - true: Username and password logon is disabled.
	//
	// - false: Username and password logon is allowed.
	//
	// If username and password logon is disabled, users can log on only through SSO.
	//
	// This parameter is required.
	DisableUsernamePassword *bool `json:"DisableUsernamePassword,omitempty" xml:"DisableUsernamePassword,omitempty"`
	// The type of the logon endpoint. This parameter determines whether the SSO callback base URL uses a public endpoint or a VPC internal endpoint. Valid values:
	//
	// - public: public network.
	//
	// - vpc: VPC internal network.
	//
	// The value is case-insensitive.
	//
	// This parameter is required.
	//
	// example:
	//
	// public
	LoginEndpointType *string `json:"LoginEndpointType,omitempty" xml:"LoginEndpointType,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyLangfuseLoginSettingsRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyLangfuseLoginSettingsRequest) GoString() string {
	return s.String()
}

func (s *ModifyLangfuseLoginSettingsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifyLangfuseLoginSettingsRequest) GetDisableSignup() *bool {
	return s.DisableSignup
}

func (s *ModifyLangfuseLoginSettingsRequest) GetDisableUsernamePassword() *bool {
	return s.DisableUsernamePassword
}

func (s *ModifyLangfuseLoginSettingsRequest) GetLoginEndpointType() *string {
	return s.LoginEndpointType
}

func (s *ModifyLangfuseLoginSettingsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyLangfuseLoginSettingsRequest) SetDBInstanceId(v string) *ModifyLangfuseLoginSettingsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifyLangfuseLoginSettingsRequest) SetDisableSignup(v bool) *ModifyLangfuseLoginSettingsRequest {
	s.DisableSignup = &v
	return s
}

func (s *ModifyLangfuseLoginSettingsRequest) SetDisableUsernamePassword(v bool) *ModifyLangfuseLoginSettingsRequest {
	s.DisableUsernamePassword = &v
	return s
}

func (s *ModifyLangfuseLoginSettingsRequest) SetLoginEndpointType(v string) *ModifyLangfuseLoginSettingsRequest {
	s.LoginEndpointType = &v
	return s
}

func (s *ModifyLangfuseLoginSettingsRequest) SetRegionId(v string) *ModifyLangfuseLoginSettingsRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyLangfuseLoginSettingsRequest) Validate() error {
	return dara.Validate(s)
}
