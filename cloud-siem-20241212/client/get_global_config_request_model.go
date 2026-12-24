// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGlobalConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGlobalConfigName(v string) *GetGlobalConfigRequest
	GetGlobalConfigName() *string
	SetLang(v string) *GetGlobalConfigRequest
	GetLang() *string
	SetRegionId(v string) *GetGlobalConfigRequest
	GetRegionId() *string
	SetRoleFor(v string) *GetGlobalConfigRequest
	GetRoleFor() *string
}

type GetGlobalConfigRequest struct {
	// The name of the global configuration item. For example, observability_config indicates the observability configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// observability_config
	GlobalConfigName *string `json:"GlobalConfigName,omitempty" xml:"GlobalConfigName,omitempty"`
	// The language of the returned message. Set this parameter to zh for Chinese or en for English. Explicitly specify this parameter.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region where the data management center of Cloud Threat Detection and Response (CTDR) is located. Set this parameter to cn-hangzhou for the Chinese mainland or ap-southeast-1 for regions outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The UID of the member accounts specified when the administrator switches to the member accounts perspective.
	//
	// example:
	//
	// 113091674488****
	RoleFor *string `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s GetGlobalConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGlobalConfigRequest) GoString() string {
	return s.String()
}

func (s *GetGlobalConfigRequest) GetGlobalConfigName() *string {
	return s.GlobalConfigName
}

func (s *GetGlobalConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *GetGlobalConfigRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetGlobalConfigRequest) GetRoleFor() *string {
	return s.RoleFor
}

func (s *GetGlobalConfigRequest) SetGlobalConfigName(v string) *GetGlobalConfigRequest {
	s.GlobalConfigName = &v
	return s
}

func (s *GetGlobalConfigRequest) SetLang(v string) *GetGlobalConfigRequest {
	s.Lang = &v
	return s
}

func (s *GetGlobalConfigRequest) SetRegionId(v string) *GetGlobalConfigRequest {
	s.RegionId = &v
	return s
}

func (s *GetGlobalConfigRequest) SetRoleFor(v string) *GetGlobalConfigRequest {
	s.RoleFor = &v
	return s
}

func (s *GetGlobalConfigRequest) Validate() error {
	return dara.Validate(s)
}
