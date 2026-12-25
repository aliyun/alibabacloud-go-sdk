// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSkillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBundleUrl(v string) *CreateSkillRequest
	GetBundleUrl() *string
	SetDescription(v string) *CreateSkillRequest
	GetDescription() *string
	SetExtra(v map[string]interface{}) *CreateSkillRequest
	GetExtra() map[string]interface{}
	SetName(v string) *CreateSkillRequest
	GetName() *string
	SetPublishImmediately(v bool) *CreateSkillRequest
	GetPublishImmediately() *bool
	SetSkillMdOverride(v string) *CreateSkillRequest
	GetSkillMdOverride() *string
	SetVersionNote(v string) *CreateSkillRequest
	GetVersionNote() *string
	SetVisibility(v string) *CreateSkillRequest
	GetVisibility() *string
	SetVisibilityScope(v *CreateSkillRequestVisibilityScope) *CreateSkillRequest
	GetVisibilityScope() *CreateSkillRequestVisibilityScope
}

type CreateSkillRequest struct {
	// The **download URL of bundle.zip*	- (HTTP or HTTPS). This parameter and SkillMdOverride are mutually exclusive.
	//
	// example:
	//
	// https://example.com/skill.zip
	BundleUrl *string `json:"BundleUrl,omitempty" xml:"BundleUrl,omitempty"`
	// The **skill description**.
	//
	// example:
	//
	// Data analytics skill
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The extended metadata in key-value pairs.
	//
	// example:
	//
	// {"appId":"APP_CWJMV36CT9SAFW1QEHX7"}
	Extra map[string]interface{} `json:"Extra,omitempty" xml:"Extra,omitempty"`
	// The **skill name**, which must be unique within the current account.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-skill
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether to publish the current skill version immediately after saving. If this parameter is omitted, set to null, or set to false, only a draft is saved. If this parameter is set to true, the existing publish validation is reused to publish the exact saved version. If the publication fails, the saved draft is retained and the original error is returned. Call GetSkill to read the data back before retrying.
	//
	// example:
	//
	// false
	PublishImmediately *bool `json:"PublishImmediately,omitempty" xml:"PublishImmediately,omitempty"`
	// The body of SKILL.md. This parameter and BundleUrl are mutually exclusive. If you do not provide a bundle, use this field to create a lightweight skill that contains only SKILL.md.
	//
	// example:
	//
	// ---
	//
	// name: example-skill
	//
	// description: Sample skill.
	//
	// ---
	//
	// # Sample skill
	//
	// Summarize the text provided by the user
	SkillMdOverride *string `json:"SkillMdOverride,omitempty" xml:"SkillMdOverride,omitempty"`
	// The **version note**.
	//
	// example:
	//
	// Initial version
	VersionNote *string `json:"VersionNote,omitempty" xml:"VersionNote,omitempty"`
	// The **visibility level**. TENANT: visible to the tenant. PROJECT: visible to specified projects. USER: visible to specified users.
	//
	// example:
	//
	// TENANT
	Visibility *string `json:"Visibility,omitempty" xml:"Visibility,omitempty"`
	// The visibility scope. The corresponding field is used based on the value of Visibility.
	VisibilityScope *CreateSkillRequestVisibilityScope `json:"VisibilityScope,omitempty" xml:"VisibilityScope,omitempty" type:"Struct"`
}

func (s CreateSkillRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSkillRequest) GoString() string {
	return s.String()
}

func (s *CreateSkillRequest) GetBundleUrl() *string {
	return s.BundleUrl
}

func (s *CreateSkillRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateSkillRequest) GetExtra() map[string]interface{} {
	return s.Extra
}

func (s *CreateSkillRequest) GetName() *string {
	return s.Name
}

func (s *CreateSkillRequest) GetPublishImmediately() *bool {
	return s.PublishImmediately
}

func (s *CreateSkillRequest) GetSkillMdOverride() *string {
	return s.SkillMdOverride
}

func (s *CreateSkillRequest) GetVersionNote() *string {
	return s.VersionNote
}

func (s *CreateSkillRequest) GetVisibility() *string {
	return s.Visibility
}

func (s *CreateSkillRequest) GetVisibilityScope() *CreateSkillRequestVisibilityScope {
	return s.VisibilityScope
}

func (s *CreateSkillRequest) SetBundleUrl(v string) *CreateSkillRequest {
	s.BundleUrl = &v
	return s
}

func (s *CreateSkillRequest) SetDescription(v string) *CreateSkillRequest {
	s.Description = &v
	return s
}

func (s *CreateSkillRequest) SetExtra(v map[string]interface{}) *CreateSkillRequest {
	s.Extra = v
	return s
}

func (s *CreateSkillRequest) SetName(v string) *CreateSkillRequest {
	s.Name = &v
	return s
}

func (s *CreateSkillRequest) SetPublishImmediately(v bool) *CreateSkillRequest {
	s.PublishImmediately = &v
	return s
}

func (s *CreateSkillRequest) SetSkillMdOverride(v string) *CreateSkillRequest {
	s.SkillMdOverride = &v
	return s
}

func (s *CreateSkillRequest) SetVersionNote(v string) *CreateSkillRequest {
	s.VersionNote = &v
	return s
}

func (s *CreateSkillRequest) SetVisibility(v string) *CreateSkillRequest {
	s.Visibility = &v
	return s
}

func (s *CreateSkillRequest) SetVisibilityScope(v *CreateSkillRequestVisibilityScope) *CreateSkillRequest {
	s.VisibilityScope = v
	return s
}

func (s *CreateSkillRequest) Validate() error {
	if s.VisibilityScope != nil {
		if err := s.VisibilityScope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSkillRequestVisibilityScope struct {
	// Deprecated
	//
	// The list of visible project IDs. This parameter takes effect when Visibility is set to PROJECT.
	ProjectIds []*string `json:"ProjectIds,omitempty" xml:"ProjectIds,omitempty" type:"Repeated"`
	// The list of visible user IDs. This parameter takes effect when Visibility is set to USER.
	UserIds []*string `json:"UserIds,omitempty" xml:"UserIds,omitempty" type:"Repeated"`
}

func (s CreateSkillRequestVisibilityScope) String() string {
	return dara.Prettify(s)
}

func (s CreateSkillRequestVisibilityScope) GoString() string {
	return s.String()
}

func (s *CreateSkillRequestVisibilityScope) GetProjectIds() []*string {
	return s.ProjectIds
}

func (s *CreateSkillRequestVisibilityScope) GetUserIds() []*string {
	return s.UserIds
}

func (s *CreateSkillRequestVisibilityScope) SetProjectIds(v []*string) *CreateSkillRequestVisibilityScope {
	s.ProjectIds = v
	return s
}

func (s *CreateSkillRequestVisibilityScope) SetUserIds(v []*string) *CreateSkillRequestVisibilityScope {
	s.UserIds = v
	return s
}

func (s *CreateSkillRequestVisibilityScope) Validate() error {
	return dara.Validate(s)
}
