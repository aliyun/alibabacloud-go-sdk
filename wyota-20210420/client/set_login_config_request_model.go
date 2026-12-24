// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLoginConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHideOrgIdPage(v bool) *SetLoginConfigRequest
	GetHideOrgIdPage() *bool
	SetMainBizType(v string) *SetLoginConfigRequest
	GetMainBizType() *string
	SetOfficeSiteId(v string) *SetLoginConfigRequest
	GetOfficeSiteId() *string
	SetTerminalGroupId(v string) *SetLoginConfigRequest
	GetTerminalGroupId() *string
}

type SetLoginConfigRequest struct {
	// 控制纳管软终端在登录流程中是否隐藏组织 ID 页面。取值：true（隐藏）、false（不隐藏，默认）。不传时保留分组原有配置。
	//
	// example:
	//
	// true
	HideOrgIdPage *bool `json:"HideOrgIdPage,omitempty" xml:"HideOrgIdPage,omitempty"`
	// The main business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
	// The ID of the office network used to configure passwordless logon.
	//
	// example:
	//
	// cn-hangzhou+dir-363353****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The ID of the terminal group for which to configure passwordless logon.
	//
	// example:
	//
	// tg-example
	TerminalGroupId *string `json:"TerminalGroupId,omitempty" xml:"TerminalGroupId,omitempty"`
}

func (s SetLoginConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s SetLoginConfigRequest) GoString() string {
	return s.String()
}

func (s *SetLoginConfigRequest) GetHideOrgIdPage() *bool {
	return s.HideOrgIdPage
}

func (s *SetLoginConfigRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *SetLoginConfigRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *SetLoginConfigRequest) GetTerminalGroupId() *string {
	return s.TerminalGroupId
}

func (s *SetLoginConfigRequest) SetHideOrgIdPage(v bool) *SetLoginConfigRequest {
	s.HideOrgIdPage = &v
	return s
}

func (s *SetLoginConfigRequest) SetMainBizType(v string) *SetLoginConfigRequest {
	s.MainBizType = &v
	return s
}

func (s *SetLoginConfigRequest) SetOfficeSiteId(v string) *SetLoginConfigRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *SetLoginConfigRequest) SetTerminalGroupId(v string) *SetLoginConfigRequest {
	s.TerminalGroupId = &v
	return s
}

func (s *SetLoginConfigRequest) Validate() error {
	return dara.Validate(s)
}
