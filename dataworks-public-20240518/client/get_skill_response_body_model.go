// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSkillResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetSkillResponseBody
	GetRequestId() *string
	SetSkill(v *GetSkillResponseBodySkill) *GetSkillResponseBody
	GetSkill() *GetSkillResponseBodySkill
}

type GetSkillResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 824F80BA-1778-5D8A-BAFF-668A4D9C4CC7
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The skill.
	Skill *GetSkillResponseBodySkill `json:"Skill,omitempty" xml:"Skill,omitempty" type:"Struct"`
}

func (s GetSkillResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSkillResponseBody) GoString() string {
	return s.String()
}

func (s *GetSkillResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSkillResponseBody) GetSkill() *GetSkillResponseBodySkill {
	return s.Skill
}

func (s *GetSkillResponseBody) SetRequestId(v string) *GetSkillResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSkillResponseBody) SetSkill(v *GetSkillResponseBodySkill) *GetSkillResponseBody {
	s.Skill = v
	return s
}

func (s *GetSkillResponseBody) Validate() error {
	if s.Skill != nil {
		if err := s.Skill.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSkillResponseBodySkill struct {
	// **The SKILL.md body.**
	//
	// example:
	//
	// It takes three steps to put an elephant in a refrigerator: open the refrigerator door, put the elephant in, and close the refrigerator door
	Body *string `json:"Body,omitempty" xml:"Body,omitempty"`
	// The download URL for bundle.zip. This is a temporary URL that does not require authentication and expires after a certain period.
	//
	// example:
	//
	// https://your-bucket.oss-cn-hangzhou.aliyuncs.com/xxx.zip?Expires=...&Signature=...
	BundleUrl *string `json:"BundleUrl,omitempty" xml:"BundleUrl,omitempty"`
	// The creator ID.
	//
	// example:
	//
	// 123456
	CreatorId *string `json:"CreatorId,omitempty" xml:"CreatorId,omitempty"`
	// **The skill description.**
	//
	// example:
	//
	// Data analysis skill
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The creation time. The value is a 13-digit millisecond UNIX timestamp returned as a string.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 1780555634000
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The last modification time. The value is a 13-digit millisecond UNIX timestamp returned as a string.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 1780555634000
	GmtModifiedTime *string `json:"GmtModifiedTime,omitempty" xml:"GmtModifiedTime,omitempty"`
	// The last modifier ID.
	//
	// example:
	//
	// 123456
	ModifierId *string `json:"ModifierId,omitempty" xml:"ModifierId,omitempty"`
	// **The skill name.**
	//
	// example:
	//
	// my-skill
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The version number of the currently published skill. This field is empty if the skill has not been published. When you query a historical version, this field contains the version number only if that version is currently published. An empty field can also occur for a version that was published in the past.
	//
	// example:
	//
	// 2
	PublishedVersion *int32 `json:"PublishedVersion,omitempty" xml:"PublishedVersion,omitempty"`
	// The stable resource identifier of the skill.
	//
	// example:
	//
	// skill_mj7a4p2x9k3q
	SkillId *string `json:"SkillId,omitempty" xml:"SkillId,omitempty"`
	// The integer definition version retrieved in this request. If no historical version is specified, this value is used as the ExpectedVersion for the next UpdateSkill call.
	//
	// example:
	//
	// 2
	SkillVersion *int32 `json:"SkillVersion,omitempty" xml:"SkillVersion,omitempty"`
	// The status of the retrieved skill. To determine whether the current draft is consistent with the published version, check both SkillVersion and PublishedVersion.
	//
	// example:
	//
	// PUBLISHED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// **The visibility level.**
	//
	// example:
	//
	// TENANT
	Visibility *string `json:"Visibility,omitempty" xml:"Visibility,omitempty"`
	// **The visibility scope.**
	VisibilityScope *GetSkillResponseBodySkillVisibilityScope `json:"VisibilityScope,omitempty" xml:"VisibilityScope,omitempty" type:"Struct"`
}

func (s GetSkillResponseBodySkill) String() string {
	return dara.Prettify(s)
}

func (s GetSkillResponseBodySkill) GoString() string {
	return s.String()
}

func (s *GetSkillResponseBodySkill) GetBody() *string {
	return s.Body
}

func (s *GetSkillResponseBodySkill) GetBundleUrl() *string {
	return s.BundleUrl
}

func (s *GetSkillResponseBodySkill) GetCreatorId() *string {
	return s.CreatorId
}

func (s *GetSkillResponseBodySkill) GetDescription() *string {
	return s.Description
}

func (s *GetSkillResponseBodySkill) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *GetSkillResponseBodySkill) GetGmtModifiedTime() *string {
	return s.GmtModifiedTime
}

func (s *GetSkillResponseBodySkill) GetModifierId() *string {
	return s.ModifierId
}

func (s *GetSkillResponseBodySkill) GetName() *string {
	return s.Name
}

func (s *GetSkillResponseBodySkill) GetPublishedVersion() *int32 {
	return s.PublishedVersion
}

func (s *GetSkillResponseBodySkill) GetSkillId() *string {
	return s.SkillId
}

func (s *GetSkillResponseBodySkill) GetSkillVersion() *int32 {
	return s.SkillVersion
}

func (s *GetSkillResponseBodySkill) GetStatus() *string {
	return s.Status
}

func (s *GetSkillResponseBodySkill) GetVisibility() *string {
	return s.Visibility
}

func (s *GetSkillResponseBodySkill) GetVisibilityScope() *GetSkillResponseBodySkillVisibilityScope {
	return s.VisibilityScope
}

func (s *GetSkillResponseBodySkill) SetBody(v string) *GetSkillResponseBodySkill {
	s.Body = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetBundleUrl(v string) *GetSkillResponseBodySkill {
	s.BundleUrl = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetCreatorId(v string) *GetSkillResponseBodySkill {
	s.CreatorId = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetDescription(v string) *GetSkillResponseBodySkill {
	s.Description = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetGmtCreateTime(v string) *GetSkillResponseBodySkill {
	s.GmtCreateTime = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetGmtModifiedTime(v string) *GetSkillResponseBodySkill {
	s.GmtModifiedTime = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetModifierId(v string) *GetSkillResponseBodySkill {
	s.ModifierId = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetName(v string) *GetSkillResponseBodySkill {
	s.Name = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetPublishedVersion(v int32) *GetSkillResponseBodySkill {
	s.PublishedVersion = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetSkillId(v string) *GetSkillResponseBodySkill {
	s.SkillId = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetSkillVersion(v int32) *GetSkillResponseBodySkill {
	s.SkillVersion = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetStatus(v string) *GetSkillResponseBodySkill {
	s.Status = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetVisibility(v string) *GetSkillResponseBodySkill {
	s.Visibility = &v
	return s
}

func (s *GetSkillResponseBodySkill) SetVisibilityScope(v *GetSkillResponseBodySkillVisibilityScope) *GetSkillResponseBodySkill {
	s.VisibilityScope = v
	return s
}

func (s *GetSkillResponseBodySkill) Validate() error {
	if s.VisibilityScope != nil {
		if err := s.VisibilityScope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSkillResponseBodySkillVisibilityScope struct {
	// **The list of visible project IDs.**
	ProjectIds []*string `json:"ProjectIds,omitempty" xml:"ProjectIds,omitempty" type:"Repeated"`
	// The list of visible user IDs.
	UserIds []*string `json:"UserIds,omitempty" xml:"UserIds,omitempty" type:"Repeated"`
}

func (s GetSkillResponseBodySkillVisibilityScope) String() string {
	return dara.Prettify(s)
}

func (s GetSkillResponseBodySkillVisibilityScope) GoString() string {
	return s.String()
}

func (s *GetSkillResponseBodySkillVisibilityScope) GetProjectIds() []*string {
	return s.ProjectIds
}

func (s *GetSkillResponseBodySkillVisibilityScope) GetUserIds() []*string {
	return s.UserIds
}

func (s *GetSkillResponseBodySkillVisibilityScope) SetProjectIds(v []*string) *GetSkillResponseBodySkillVisibilityScope {
	s.ProjectIds = v
	return s
}

func (s *GetSkillResponseBodySkillVisibilityScope) SetUserIds(v []*string) *GetSkillResponseBodySkillVisibilityScope {
	s.UserIds = v
	return s
}

func (s *GetSkillResponseBodySkillVisibilityScope) Validate() error {
	return dara.Validate(s)
}
