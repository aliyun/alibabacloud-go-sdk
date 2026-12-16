// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSkillShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBundleUrl(v string) *CreateSkillShrinkRequest
	GetBundleUrl() *string
	SetDescription(v string) *CreateSkillShrinkRequest
	GetDescription() *string
	SetExtraShrink(v string) *CreateSkillShrinkRequest
	GetExtraShrink() *string
	SetName(v string) *CreateSkillShrinkRequest
	GetName() *string
	SetPublishImmediately(v bool) *CreateSkillShrinkRequest
	GetPublishImmediately() *bool
	SetSkillMdOverride(v string) *CreateSkillShrinkRequest
	GetSkillMdOverride() *string
	SetVersionNote(v string) *CreateSkillShrinkRequest
	GetVersionNote() *string
	SetVisibility(v string) *CreateSkillShrinkRequest
	GetVisibility() *string
	SetVisibilityScopeShrink(v string) *CreateSkillShrinkRequest
	GetVisibilityScopeShrink() *string
}

type CreateSkillShrinkRequest struct {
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
	ExtraShrink *string `json:"Extra,omitempty" xml:"Extra,omitempty"`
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
	VisibilityScopeShrink *string `json:"VisibilityScope,omitempty" xml:"VisibilityScope,omitempty"`
}

func (s CreateSkillShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSkillShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateSkillShrinkRequest) GetBundleUrl() *string {
	return s.BundleUrl
}

func (s *CreateSkillShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateSkillShrinkRequest) GetExtraShrink() *string {
	return s.ExtraShrink
}

func (s *CreateSkillShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateSkillShrinkRequest) GetPublishImmediately() *bool {
	return s.PublishImmediately
}

func (s *CreateSkillShrinkRequest) GetSkillMdOverride() *string {
	return s.SkillMdOverride
}

func (s *CreateSkillShrinkRequest) GetVersionNote() *string {
	return s.VersionNote
}

func (s *CreateSkillShrinkRequest) GetVisibility() *string {
	return s.Visibility
}

func (s *CreateSkillShrinkRequest) GetVisibilityScopeShrink() *string {
	return s.VisibilityScopeShrink
}

func (s *CreateSkillShrinkRequest) SetBundleUrl(v string) *CreateSkillShrinkRequest {
	s.BundleUrl = &v
	return s
}

func (s *CreateSkillShrinkRequest) SetDescription(v string) *CreateSkillShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateSkillShrinkRequest) SetExtraShrink(v string) *CreateSkillShrinkRequest {
	s.ExtraShrink = &v
	return s
}

func (s *CreateSkillShrinkRequest) SetName(v string) *CreateSkillShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateSkillShrinkRequest) SetPublishImmediately(v bool) *CreateSkillShrinkRequest {
	s.PublishImmediately = &v
	return s
}

func (s *CreateSkillShrinkRequest) SetSkillMdOverride(v string) *CreateSkillShrinkRequest {
	s.SkillMdOverride = &v
	return s
}

func (s *CreateSkillShrinkRequest) SetVersionNote(v string) *CreateSkillShrinkRequest {
	s.VersionNote = &v
	return s
}

func (s *CreateSkillShrinkRequest) SetVisibility(v string) *CreateSkillShrinkRequest {
	s.Visibility = &v
	return s
}

func (s *CreateSkillShrinkRequest) SetVisibilityScopeShrink(v string) *CreateSkillShrinkRequest {
	s.VisibilityScopeShrink = &v
	return s
}

func (s *CreateSkillShrinkRequest) Validate() error {
	return dara.Validate(s)
}
