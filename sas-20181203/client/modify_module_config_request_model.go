// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyModuleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigName(v string) *ModifyModuleConfigRequest
	GetConfigName() *string
	SetModuleName(v string) *ModifyModuleConfigRequest
	GetModuleName() *string
	SetSourceIp(v string) *ModifyModuleConfigRequest
	GetSourceIp() *string
	SetUuidList(v string) *ModifyModuleConfigRequest
	GetUuidList() *string
}

type ModifyModuleConfigRequest struct {
	// This parameter is required.
	ConfigName *string `json:"ConfigName,omitempty" xml:"ConfigName,omitempty"`
	// This parameter is required.
	ModuleName *string `json:"ModuleName,omitempty" xml:"ModuleName,omitempty"`
	SourceIp   *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	UuidList   *string `json:"UuidList,omitempty" xml:"UuidList,omitempty"`
}

func (s ModifyModuleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyModuleConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyModuleConfigRequest) GetConfigName() *string {
	return s.ConfigName
}

func (s *ModifyModuleConfigRequest) GetModuleName() *string {
	return s.ModuleName
}

func (s *ModifyModuleConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ModifyModuleConfigRequest) GetUuidList() *string {
	return s.UuidList
}

func (s *ModifyModuleConfigRequest) SetConfigName(v string) *ModifyModuleConfigRequest {
	s.ConfigName = &v
	return s
}

func (s *ModifyModuleConfigRequest) SetModuleName(v string) *ModifyModuleConfigRequest {
	s.ModuleName = &v
	return s
}

func (s *ModifyModuleConfigRequest) SetSourceIp(v string) *ModifyModuleConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *ModifyModuleConfigRequest) SetUuidList(v string) *ModifyModuleConfigRequest {
	s.UuidList = &v
	return s
}

func (s *ModifyModuleConfigRequest) Validate() error {
	return dara.Validate(s)
}
