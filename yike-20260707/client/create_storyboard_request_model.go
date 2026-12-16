// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateStoryboardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAspectRatio(v string) *CreateStoryboardRequest
	GetAspectRatio() *string
	SetCustomParams(v string) *CreateStoryboardRequest
	GetCustomParams() *string
	SetLanguage(v string) *CreateStoryboardRequest
	GetLanguage() *string
	SetName(v string) *CreateStoryboardRequest
	GetName() *string
	SetResolution(v string) *CreateStoryboardRequest
	GetResolution() *string
	SetScriptType(v string) *CreateStoryboardRequest
	GetScriptType() *string
	SetScriptUrl(v string) *CreateStoryboardRequest
	GetScriptUrl() *string
	SetStoryboardType(v string) *CreateStoryboardRequest
	GetStoryboardType() *string
	SetStyle(v string) *CreateStoryboardRequest
	GetStyle() *string
	SetUserData(v string) *CreateStoryboardRequest
	GetUserData() *string
	SetVideoModel(v string) *CreateStoryboardRequest
	GetVideoModel() *string
}

type CreateStoryboardRequest struct {
	// The aspect ratio. Valid values: 16:9, 9:16, 4:3, and 3:4. Other values are rejected. Default value: 9:16.
	//
	// example:
	//
	// 9:16
	AspectRatio *string `json:"AspectRatio,omitempty" xml:"AspectRatio,omitempty"`
	// The optional configuration parameters used when running a custom action.
	//
	// example:
	//
	// [{\"paramKey\":\"bizDate\",\"paramType\":\"STRING\",\"paramValue\":\"20260418\"}]
	CustomParams *string `json:"CustomParams,omitempty" xml:"CustomParams,omitempty"`
	// The language. Default value: zh.
	//
	// Supported languages: ar, de, en, es, fr, hi, id, ja, ko, ms, pt, ru, th, vi, yue, zh, and zh-tw.
	//
	// - ar: Arabic
	//
	// - de: German
	//
	// - en: English
	//
	// - es: Spanish
	//
	// - fr: French
	//
	// - hi: Hindi
	//
	// - id: Indonesian
	//
	// - ja: Japanese
	//
	// - ko: Korean
	//
	// - ms: Malay
	//
	// - pt: Portuguese
	//
	// - ru: Russian
	//
	// - th: Thai
	//
	// - vi: Vietnamese
	//
	// - yue: Cantonese
	//
	// - zh: Chinese
	//
	// - zh-tw: Traditional Chinese
	//
	// example:
	//
	// zh
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The name of the storyboard. The name can be up to 64 characters in length. This parameter is optional and used only for display purposes.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The resolution. Valid values: 720P and 1080P. Default value: 1080P.
	//
	// example:
	//
	// 720P
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
	// The scenario type. This is a scenario semantic declaration at the same level as StoryboardType, which determines the engine type used for delivering shot natural language semantics. This parameter is required when StoryboardType is set to marketing. Valid values: briefing-voiceover (news voiceover broadcasting) and creator-sales-oneshot (influencer sales one-shot). For other StoryboardType values, the default value is the StoryboardType itself. If explicitly specified, the value must match the StoryboardType. Otherwise, the request is rejected.
	//
	// example:
	//
	// briefing-voiceover
	ScriptType *string `json:"ScriptType,omitempty" xml:"ScriptType,omitempty"`
	// The URL used to download the script content.
	//
	// example:
	//
	// http://aiacs.comm/verify***
	ScriptUrl *string `json:"ScriptUrl,omitempty" xml:"ScriptUrl,omitempty"`
	// The storyboard type. Valid values: marketing (marketing scenarios), shortDrama (short drama scenarios), and general (general scenarios).
	//
	// This parameter is required.
	//
	// example:
	//
	// marketing
	StoryboardType *string `json:"StoryboardType,omitempty" xml:"StoryboardType,omitempty"`
	// The description of the visual style. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Minimalist tech style with bright colors
	Style *string `json:"Style,omitempty" xml:"Style,omitempty"`
	// The custom parameters. The value must be a JSON-formatted string.
	//
	// example:
	//
	// {"test": "test123"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// The video model.
	//
	// example:
	//
	// Wonder-Pro
	VideoModel *string `json:"VideoModel,omitempty" xml:"VideoModel,omitempty"`
}

func (s CreateStoryboardRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateStoryboardRequest) GoString() string {
	return s.String()
}

func (s *CreateStoryboardRequest) GetAspectRatio() *string {
	return s.AspectRatio
}

func (s *CreateStoryboardRequest) GetCustomParams() *string {
	return s.CustomParams
}

func (s *CreateStoryboardRequest) GetLanguage() *string {
	return s.Language
}

func (s *CreateStoryboardRequest) GetName() *string {
	return s.Name
}

func (s *CreateStoryboardRequest) GetResolution() *string {
	return s.Resolution
}

func (s *CreateStoryboardRequest) GetScriptType() *string {
	return s.ScriptType
}

func (s *CreateStoryboardRequest) GetScriptUrl() *string {
	return s.ScriptUrl
}

func (s *CreateStoryboardRequest) GetStoryboardType() *string {
	return s.StoryboardType
}

func (s *CreateStoryboardRequest) GetStyle() *string {
	return s.Style
}

func (s *CreateStoryboardRequest) GetUserData() *string {
	return s.UserData
}

func (s *CreateStoryboardRequest) GetVideoModel() *string {
	return s.VideoModel
}

func (s *CreateStoryboardRequest) SetAspectRatio(v string) *CreateStoryboardRequest {
	s.AspectRatio = &v
	return s
}

func (s *CreateStoryboardRequest) SetCustomParams(v string) *CreateStoryboardRequest {
	s.CustomParams = &v
	return s
}

func (s *CreateStoryboardRequest) SetLanguage(v string) *CreateStoryboardRequest {
	s.Language = &v
	return s
}

func (s *CreateStoryboardRequest) SetName(v string) *CreateStoryboardRequest {
	s.Name = &v
	return s
}

func (s *CreateStoryboardRequest) SetResolution(v string) *CreateStoryboardRequest {
	s.Resolution = &v
	return s
}

func (s *CreateStoryboardRequest) SetScriptType(v string) *CreateStoryboardRequest {
	s.ScriptType = &v
	return s
}

func (s *CreateStoryboardRequest) SetScriptUrl(v string) *CreateStoryboardRequest {
	s.ScriptUrl = &v
	return s
}

func (s *CreateStoryboardRequest) SetStoryboardType(v string) *CreateStoryboardRequest {
	s.StoryboardType = &v
	return s
}

func (s *CreateStoryboardRequest) SetStyle(v string) *CreateStoryboardRequest {
	s.Style = &v
	return s
}

func (s *CreateStoryboardRequest) SetUserData(v string) *CreateStoryboardRequest {
	s.UserData = &v
	return s
}

func (s *CreateStoryboardRequest) SetVideoModel(v string) *CreateStoryboardRequest {
	s.VideoModel = &v
	return s
}

func (s *CreateStoryboardRequest) Validate() error {
	return dara.Validate(s)
}
