// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAddonAlertTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddonVersion(v string) *GetAddonAlertTemplatesRequest
	GetAddonVersion() *string
	SetAliyunLang(v string) *GetAddonAlertTemplatesRequest
	GetAliyunLang() *string
	SetEnvironmentType(v string) *GetAddonAlertTemplatesRequest
	GetEnvironmentType() *string
}

type GetAddonAlertTemplatesRequest struct {
	// The version of the add-on.
	//
	// example:
	//
	// 1.2.29
	AddonVersion *string `json:"addonVersion,omitempty" xml:"addonVersion,omitempty"`
	// The language. Default value: zh. Valid values: zh, en.
	//
	// example:
	//
	// zh
	AliyunLang *string `json:"aliyunLang,omitempty" xml:"aliyunLang,omitempty"`
	// The environment.
	//
	// example:
	//
	// Cloud
	EnvironmentType *string `json:"environmentType,omitempty" xml:"environmentType,omitempty"`
}

func (s GetAddonAlertTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAddonAlertTemplatesRequest) GoString() string {
	return s.String()
}

func (s *GetAddonAlertTemplatesRequest) GetAddonVersion() *string {
	return s.AddonVersion
}

func (s *GetAddonAlertTemplatesRequest) GetAliyunLang() *string {
	return s.AliyunLang
}

func (s *GetAddonAlertTemplatesRequest) GetEnvironmentType() *string {
	return s.EnvironmentType
}

func (s *GetAddonAlertTemplatesRequest) SetAddonVersion(v string) *GetAddonAlertTemplatesRequest {
	s.AddonVersion = &v
	return s
}

func (s *GetAddonAlertTemplatesRequest) SetAliyunLang(v string) *GetAddonAlertTemplatesRequest {
	s.AliyunLang = &v
	return s
}

func (s *GetAddonAlertTemplatesRequest) SetEnvironmentType(v string) *GetAddonAlertTemplatesRequest {
	s.EnvironmentType = &v
	return s
}

func (s *GetAddonAlertTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
