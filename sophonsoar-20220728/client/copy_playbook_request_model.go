// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCopyPlaybookRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CopyPlaybookRequest
	GetDescription() *string
	SetDisplayName(v string) *CopyPlaybookRequest
	GetDisplayName() *string
	SetLang(v string) *CopyPlaybookRequest
	GetLang() *string
	SetReleaseVersion(v string) *CopyPlaybookRequest
	GetReleaseVersion() *string
	SetRoleFor(v int64) *CopyPlaybookRequest
	GetRoleFor() *int64
	SetRoleType(v string) *CopyPlaybookRequest
	GetRoleType() *string
	SetSourcePlaybookUuid(v string) *CopyPlaybookRequest
	GetSourcePlaybookUuid() *string
}

type CopyPlaybookRequest struct {
	// The description of the playbook.
	//
	// example:
	//
	// playbook description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The display name of the playbook.
	//
	// This parameter is required.
	//
	// example:
	//
	// playbook_xxx
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The language type for the request and response messages. Valid values:
	//
	// - **zh*	- (default): Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The release version of the playbook to copy. Default value: 0. Valid values:
	//
	// - -1: the version currently being edited.
	//
	// - 0: the latest published version of the playbook.
	//
	// When SourcePlaybookUuid points to a preset-type playbook (which you can verify by checking the OwnType field returned by DescribePlaybooks), use ReleaseVersion=0. Preset playbooks do not have editable draft versions. Setting ReleaseVersion=-1 causes the request to fail.
	//
	// example:
	//
	// 0
	ReleaseVersion *string `json:"ReleaseVersion,omitempty" xml:"ReleaseVersion,omitempty"`
	// The user ID of the member to which the administrator switches the view.
	//
	// example:
	//
	// 137602*****718726
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// The view type. Valid values:
	//
	// - **0*	- (default): the current account view.
	//
	// - **1**: the global account view.
	//
	// example:
	//
	// 0
	RoleType *string `json:"RoleType,omitempty" xml:"RoleType,omitempty"`
	// The UUID of the playbook to copy.
	//
	// >You can call the [DescribePlaybooks](https://help.aliyun.com/document_detail/3000306.html) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 94bc318c-****-4cba-****-801ccb0d739f
	SourcePlaybookUuid *string `json:"SourcePlaybookUuid,omitempty" xml:"SourcePlaybookUuid,omitempty"`
}

func (s CopyPlaybookRequest) String() string {
	return dara.Prettify(s)
}

func (s CopyPlaybookRequest) GoString() string {
	return s.String()
}

func (s *CopyPlaybookRequest) GetDescription() *string {
	return s.Description
}

func (s *CopyPlaybookRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CopyPlaybookRequest) GetLang() *string {
	return s.Lang
}

func (s *CopyPlaybookRequest) GetReleaseVersion() *string {
	return s.ReleaseVersion
}

func (s *CopyPlaybookRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *CopyPlaybookRequest) GetRoleType() *string {
	return s.RoleType
}

func (s *CopyPlaybookRequest) GetSourcePlaybookUuid() *string {
	return s.SourcePlaybookUuid
}

func (s *CopyPlaybookRequest) SetDescription(v string) *CopyPlaybookRequest {
	s.Description = &v
	return s
}

func (s *CopyPlaybookRequest) SetDisplayName(v string) *CopyPlaybookRequest {
	s.DisplayName = &v
	return s
}

func (s *CopyPlaybookRequest) SetLang(v string) *CopyPlaybookRequest {
	s.Lang = &v
	return s
}

func (s *CopyPlaybookRequest) SetReleaseVersion(v string) *CopyPlaybookRequest {
	s.ReleaseVersion = &v
	return s
}

func (s *CopyPlaybookRequest) SetRoleFor(v int64) *CopyPlaybookRequest {
	s.RoleFor = &v
	return s
}

func (s *CopyPlaybookRequest) SetRoleType(v string) *CopyPlaybookRequest {
	s.RoleType = &v
	return s
}

func (s *CopyPlaybookRequest) SetSourcePlaybookUuid(v string) *CopyPlaybookRequest {
	s.SourcePlaybookUuid = &v
	return s
}

func (s *CopyPlaybookRequest) Validate() error {
	return dara.Validate(s)
}
