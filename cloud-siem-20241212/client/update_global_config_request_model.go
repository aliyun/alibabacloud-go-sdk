// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGlobalConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGlobalConfigName(v string) *UpdateGlobalConfigRequest
	GetGlobalConfigName() *string
	SetGlobalConfigValue(v string) *UpdateGlobalConfigRequest
	GetGlobalConfigValue() *string
	SetLang(v string) *UpdateGlobalConfigRequest
	GetLang() *string
	SetRegionId(v string) *UpdateGlobalConfigRequest
	GetRegionId() *string
	SetRoleFor(v string) *UpdateGlobalConfigRequest
	GetRoleFor() *string
}

type UpdateGlobalConfigRequest struct {
	// The name of the global configuration item. For example, observability_config indicates the observability configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// observability_config
	GlobalConfigName *string `json:"GlobalConfigName,omitempty" xml:"GlobalConfigName,omitempty"`
	// The configuration value corresponding to the configuration item. When you update observability_config, pass a complete JSON object string that includes the global switch observabilityEnabled, the health observability switch healthObservabilityEnabled, the metering observability switch meteringObservabilityEnabled, the retention period observabilityTtl, and the storage region observabilityRegionId. The retention period must be at least 7 days. You can use observabilityLang to specify the data language.
	//
	// example:
	//
	// {"observabilityEnabled":true,"healthObservabilityEnabled":true,"meteringObservabilityEnabled":false,"observabilityTtl":30,"observabilityLang":"zh","observabilityRegionId":"cn-hangzhou"}
	GlobalConfigValue *string `json:"GlobalConfigValue,omitempty" xml:"GlobalConfigValue,omitempty"`
	// The language of the returned messages. Set the value to zh for Chinese or en for English. Explicitly specifying this parameter is recommended.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region where the data management center of Cloud Threat Detection and Response is located. Set the value to cn-hangzhou for the Chinese mainland or ap-southeast-1 for regions outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The UID of the member accounts specified when the administrator switches to the member accounts view.
	//
	// example:
	//
	// 113091674488****
	RoleFor *string `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s UpdateGlobalConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateGlobalConfigRequest) GoString() string {
	return s.String()
}

func (s *UpdateGlobalConfigRequest) GetGlobalConfigName() *string {
	return s.GlobalConfigName
}

func (s *UpdateGlobalConfigRequest) GetGlobalConfigValue() *string {
	return s.GlobalConfigValue
}

func (s *UpdateGlobalConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateGlobalConfigRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateGlobalConfigRequest) GetRoleFor() *string {
	return s.RoleFor
}

func (s *UpdateGlobalConfigRequest) SetGlobalConfigName(v string) *UpdateGlobalConfigRequest {
	s.GlobalConfigName = &v
	return s
}

func (s *UpdateGlobalConfigRequest) SetGlobalConfigValue(v string) *UpdateGlobalConfigRequest {
	s.GlobalConfigValue = &v
	return s
}

func (s *UpdateGlobalConfigRequest) SetLang(v string) *UpdateGlobalConfigRequest {
	s.Lang = &v
	return s
}

func (s *UpdateGlobalConfigRequest) SetRegionId(v string) *UpdateGlobalConfigRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateGlobalConfigRequest) SetRoleFor(v string) *UpdateGlobalConfigRequest {
	s.RoleFor = &v
	return s
}

func (s *UpdateGlobalConfigRequest) Validate() error {
	return dara.Validate(s)
}
