// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardScriptGenerateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAvatarPortrait(v string) *SubmitStoryboardScriptGenerateRequest
	GetAvatarPortrait() *string
	SetDurationTargetSeconds(v string) *SubmitStoryboardScriptGenerateRequest
	GetDurationTargetSeconds() *string
	SetEnableAvatar(v string) *SubmitStoryboardScriptGenerateRequest
	GetEnableAvatar() *string
	SetOverwriteShots(v bool) *SubmitStoryboardScriptGenerateRequest
	GetOverwriteShots() *bool
	SetScriptParams(v string) *SubmitStoryboardScriptGenerateRequest
	GetScriptParams() *string
	SetScriptType(v string) *SubmitStoryboardScriptGenerateRequest
	GetScriptType() *string
	SetStoryboardId(v string) *SubmitStoryboardScriptGenerateRequest
	GetStoryboardId() *string
	SetTextContent(v string) *SubmitStoryboardScriptGenerateRequest
	GetTextContent() *string
	SetTextType(v string) *SubmitStoryboardScriptGenerateRequest
	GetTextType() *string
	SetUserMaterials(v string) *SubmitStoryboardScriptGenerateRequest
	GetUserMaterials() *string
}

type SubmitStoryboardScriptGenerateRequest struct {
	// The virtual avatar.
	//
	// example:
	//
	// 17813820e2f7***301
	AvatarPortrait *string `json:"AvatarPortrait,omitempty" xml:"AvatarPortrait,omitempty"`
	// The duration.
	//
	// example:
	//
	// 30
	DurationTargetSeconds *string `json:"DurationTargetSeconds,omitempty" xml:"DurationTargetSeconds,omitempty"`
	// Specifies whether to enable the avatar.
	//
	// example:
	//
	// true
	EnableAvatar *string `json:"EnableAvatar,omitempty" xml:"EnableAvatar,omitempty"`
	// Specifies whether to completely replace the existing shots. This is a Boolean value. Default value: false. If this parameter is set to false and the existing shots are not empty, the request is rejected. If this parameter is set to true, the generated script completely replaces the shots[] array.
	//
	// example:
	//
	// true
	OverwriteShots *bool `json:"OverwriteShots,omitempty" xml:"OverwriteShots,omitempty"`
	// The script generation parameters in JSON string format. Fields for the default policy include theme, sellingPoints (an array of selling points), shotCount (the expected number of shots), and styleOverride. If not specified, the system uses the storyboard metadata by default. Fields for the broadcast policy include TextType (the system rejects a value of 1. Version 1 only supports the voiceover script semantics, which is 2), TextContent (voiceover script text or an HTTP/HTTPS URL, up to 10,000 characters), SubjectAnchor, VisualComposition, and ShotlistSpec (whitelist: financial and creator-talk).
	//
	// example:
	//
	// {"TextContent":"Welcome to today\"s financial news briefing. xxx, that concludes today\"s financial news briefing. Thank you for watching."}
	ScriptParams *string `json:"ScriptParams,omitempty" xml:"ScriptParams,omitempty"`
	// The routing key for the script generation policy. If not specified, the default policy is used. Valid values: briefing-voiceover (news voiceover) and creator-talk (creator talk). Invalid values are rejected.
	//
	// example:
	//
	// briefing-voiceover
	ScriptType *string `json:"ScriptType,omitempty" xml:"ScriptType,omitempty"`
	// The storyboard ID returned by CreateStoryboard.
	//
	// This parameter is required.
	//
	// example:
	//
	// xxx134xxx
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
	// The text content entered by the user.
	//
	// example:
	//
	// script
	TextContent *string `json:"TextContent,omitempty" xml:"TextContent,omitempty"`
	// The text type.
	//
	// example:
	//
	// query
	TextType *string `json:"TextType,omitempty" xml:"TextType,omitempty"`
	// The user materials.
	//
	// example:
	//
	// 12312312***
	UserMaterials *string `json:"UserMaterials,omitempty" xml:"UserMaterials,omitempty"`
}

func (s SubmitStoryboardScriptGenerateRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardScriptGenerateRequest) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardScriptGenerateRequest) GetAvatarPortrait() *string {
	return s.AvatarPortrait
}

func (s *SubmitStoryboardScriptGenerateRequest) GetDurationTargetSeconds() *string {
	return s.DurationTargetSeconds
}

func (s *SubmitStoryboardScriptGenerateRequest) GetEnableAvatar() *string {
	return s.EnableAvatar
}

func (s *SubmitStoryboardScriptGenerateRequest) GetOverwriteShots() *bool {
	return s.OverwriteShots
}

func (s *SubmitStoryboardScriptGenerateRequest) GetScriptParams() *string {
	return s.ScriptParams
}

func (s *SubmitStoryboardScriptGenerateRequest) GetScriptType() *string {
	return s.ScriptType
}

func (s *SubmitStoryboardScriptGenerateRequest) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *SubmitStoryboardScriptGenerateRequest) GetTextContent() *string {
	return s.TextContent
}

func (s *SubmitStoryboardScriptGenerateRequest) GetTextType() *string {
	return s.TextType
}

func (s *SubmitStoryboardScriptGenerateRequest) GetUserMaterials() *string {
	return s.UserMaterials
}

func (s *SubmitStoryboardScriptGenerateRequest) SetAvatarPortrait(v string) *SubmitStoryboardScriptGenerateRequest {
	s.AvatarPortrait = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetDurationTargetSeconds(v string) *SubmitStoryboardScriptGenerateRequest {
	s.DurationTargetSeconds = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetEnableAvatar(v string) *SubmitStoryboardScriptGenerateRequest {
	s.EnableAvatar = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetOverwriteShots(v bool) *SubmitStoryboardScriptGenerateRequest {
	s.OverwriteShots = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetScriptParams(v string) *SubmitStoryboardScriptGenerateRequest {
	s.ScriptParams = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetScriptType(v string) *SubmitStoryboardScriptGenerateRequest {
	s.ScriptType = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetStoryboardId(v string) *SubmitStoryboardScriptGenerateRequest {
	s.StoryboardId = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetTextContent(v string) *SubmitStoryboardScriptGenerateRequest {
	s.TextContent = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetTextType(v string) *SubmitStoryboardScriptGenerateRequest {
	s.TextType = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) SetUserMaterials(v string) *SubmitStoryboardScriptGenerateRequest {
	s.UserMaterials = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateRequest) Validate() error {
	return dara.Validate(s)
}
