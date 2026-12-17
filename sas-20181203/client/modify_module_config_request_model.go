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
	// The name of the configuration item. This is a legacy Server Guard parameter. The current implementation does not differentiate configuration items by this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// timescan
	ConfigName *string `json:"ConfigName,omitempty" xml:"ConfigName,omitempty"`
	// The name of the module. This is a legacy Server Guard parameter. The current implementation does not differentiate modules by this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// alihids
	ModuleName *string `json:"ModuleName,omitempty" xml:"ModuleName,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically obtains the value.
	//
	// example:
	//
	// 1.2.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The list of server UUIDs for which you want to enable the configuration. The value is a string in JSON array format. The scheduled webshell scan feature is enabled for the assets in the list and disabled for all other assets within the account. If the format is invalid, the list_102 (Invalid server list) error is returned.
	//
	// example:
	//
	// ["a47e3713-ed22-4015-93a3-d88ebe6****"]
	UuidList *string `json:"UuidList,omitempty" xml:"UuidList,omitempty"`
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
