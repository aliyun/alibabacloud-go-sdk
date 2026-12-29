// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitTranslationTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAPIKey(v string) *SubmitTranslationTaskRequest
	GetAPIKey() *string
	SetBaseTaskId(v string) *SubmitTranslationTaskRequest
	GetBaseTaskId() *string
	SetConfig(v *SubmitTranslationTaskRequestConfig) *SubmitTranslationTaskRequest
	GetConfig() *SubmitTranslationTaskRequestConfig
	SetCustomTerms(v []*SubmitTranslationTaskRequestCustomTerms) *SubmitTranslationTaskRequest
	GetCustomTerms() []*SubmitTranslationTaskRequestCustomTerms
	SetTaskId(v string) *SubmitTranslationTaskRequest
	GetTaskId() *string
	SetUseNewCommercialFlow(v bool) *SubmitTranslationTaskRequest
	GetUseNewCommercialFlow() *bool
}

type SubmitTranslationTaskRequest struct {
	// The API key that represents the identity of member accounts. You can obtain the API key from the Machine Translation console.
	//
	// example:
	//
	// sk-0123456789ab****0123456789abcdef
	APIKey *string `json:"APIKey,omitempty" xml:"APIKey,omitempty"`
	// The ID of a previously submitted translation task. Pass this parameter when you resubmit a translation task.
	//
	// - You must specify either this parameter or TaskId.
	//
	// example:
	//
	// f9c35b0453b
	BaseTaskId *string `json:"BaseTaskId,omitempty" xml:"BaseTaskId,omitempty"`
	// The translation configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// {
	//
	//         "SourceLanguage": "zh",
	//
	//         "TargetLanguage": "en",
	//
	//         "Style": "minimal",
	//
	//         "Font": "Arial"
	//
	//     }
	Config *SubmitTranslationTaskRequestConfig `json:"Config,omitempty" xml:"Config,omitempty" type:"Struct"`
	// The custom terms.
	//
	// 	Notice: Custom terms are for reference only. The actual translation results may vary. The final output shall prevail.</notice>
	//
	// example:
	//
	// [{"SourceTerm":"dog", "TargetTerm":"dog"}]
	CustomTerms []*SubmitTranslationTaskRequestCustomTerms `json:"CustomTerms,omitempty" xml:"CustomTerms,omitempty" type:"Repeated"`
	// The translation task ID.
	//
	// - The task ID obtained from the UploadTranslationFile operation.
	//
	// - You must specify either this parameter or BaseTaskId.
	//
	// example:
	//
	// f9c35b0453b
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// Specifies whether to use the new commercial billing. If you set this parameter to true, members without bound seats are allowed to submit translations, and billing occurs when the download link for the translated text is obtained for the first time. If you set this parameter to false or do not pass this parameter, the legacy billing method is used.
	UseNewCommercialFlow *bool `json:"UseNewCommercialFlow,omitempty" xml:"UseNewCommercialFlow,omitempty"`
}

func (s SubmitTranslationTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitTranslationTaskRequest) GoString() string {
	return s.String()
}

func (s *SubmitTranslationTaskRequest) GetAPIKey() *string {
	return s.APIKey
}

func (s *SubmitTranslationTaskRequest) GetBaseTaskId() *string {
	return s.BaseTaskId
}

func (s *SubmitTranslationTaskRequest) GetConfig() *SubmitTranslationTaskRequestConfig {
	return s.Config
}

func (s *SubmitTranslationTaskRequest) GetCustomTerms() []*SubmitTranslationTaskRequestCustomTerms {
	return s.CustomTerms
}

func (s *SubmitTranslationTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *SubmitTranslationTaskRequest) GetUseNewCommercialFlow() *bool {
	return s.UseNewCommercialFlow
}

func (s *SubmitTranslationTaskRequest) SetAPIKey(v string) *SubmitTranslationTaskRequest {
	s.APIKey = &v
	return s
}

func (s *SubmitTranslationTaskRequest) SetBaseTaskId(v string) *SubmitTranslationTaskRequest {
	s.BaseTaskId = &v
	return s
}

func (s *SubmitTranslationTaskRequest) SetConfig(v *SubmitTranslationTaskRequestConfig) *SubmitTranslationTaskRequest {
	s.Config = v
	return s
}

func (s *SubmitTranslationTaskRequest) SetCustomTerms(v []*SubmitTranslationTaskRequestCustomTerms) *SubmitTranslationTaskRequest {
	s.CustomTerms = v
	return s
}

func (s *SubmitTranslationTaskRequest) SetTaskId(v string) *SubmitTranslationTaskRequest {
	s.TaskId = &v
	return s
}

func (s *SubmitTranslationTaskRequest) SetUseNewCommercialFlow(v bool) *SubmitTranslationTaskRequest {
	s.UseNewCommercialFlow = &v
	return s
}

func (s *SubmitTranslationTaskRequest) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	if s.CustomTerms != nil {
		for _, item := range s.CustomTerms {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SubmitTranslationTaskRequestConfig struct {
	// The agent ID explicitly passed to the Agent Console platform.
	//
	// example:
	//
	// app-11111111
	Agent *string `json:"Agent,omitempty" xml:"Agent,omitempty"`
	// The agent ID explicitly passed to the Agent Console platform.
	//
	// example:
	//
	// app-11111111
	AgentId *string `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	// The font.
	//
	// - For a new task, obtain the font from the UploadTranslationFile operation.
	//
	// - For a historical task that is resubmitted for translation, obtain the font from the GetTranslationTask operation.
	//
	// example:
	//
	// Arial
	Font *string `json:"Font,omitempty" xml:"Font,omitempty"`
	// The source language of the file.
	//
	// This parameter is required.
	//
	// example:
	//
	// zh
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// The translation style. This parameter takes effect only when the file to be translated is a PPT file.
	//
	// example:
	//
	// minimal
	Style *string `json:"Style,omitempty" xml:"Style,omitempty"`
	// The target language.
	//
	// This parameter is required.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"TargetLanguage,omitempty" xml:"TargetLanguage,omitempty"`
	// The video subtitle and dubbing options. This parameter takes effect only for video tasks.
	VideoOutput *SubmitTranslationTaskRequestConfigVideoOutput `json:"VideoOutput,omitempty" xml:"VideoOutput,omitempty" type:"Struct"`
}

func (s SubmitTranslationTaskRequestConfig) String() string {
	return dara.Prettify(s)
}

func (s SubmitTranslationTaskRequestConfig) GoString() string {
	return s.String()
}

func (s *SubmitTranslationTaskRequestConfig) GetAgent() *string {
	return s.Agent
}

func (s *SubmitTranslationTaskRequestConfig) GetAgentId() *string {
	return s.AgentId
}

func (s *SubmitTranslationTaskRequestConfig) GetFont() *string {
	return s.Font
}

func (s *SubmitTranslationTaskRequestConfig) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *SubmitTranslationTaskRequestConfig) GetStyle() *string {
	return s.Style
}

func (s *SubmitTranslationTaskRequestConfig) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *SubmitTranslationTaskRequestConfig) GetVideoOutput() *SubmitTranslationTaskRequestConfigVideoOutput {
	return s.VideoOutput
}

func (s *SubmitTranslationTaskRequestConfig) SetAgent(v string) *SubmitTranslationTaskRequestConfig {
	s.Agent = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfig) SetAgentId(v string) *SubmitTranslationTaskRequestConfig {
	s.AgentId = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfig) SetFont(v string) *SubmitTranslationTaskRequestConfig {
	s.Font = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfig) SetSourceLanguage(v string) *SubmitTranslationTaskRequestConfig {
	s.SourceLanguage = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfig) SetStyle(v string) *SubmitTranslationTaskRequestConfig {
	s.Style = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfig) SetTargetLanguage(v string) *SubmitTranslationTaskRequestConfig {
	s.TargetLanguage = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfig) SetVideoOutput(v *SubmitTranslationTaskRequestConfigVideoOutput) *SubmitTranslationTaskRequestConfig {
	s.VideoOutput = v
	return s
}

func (s *SubmitTranslationTaskRequestConfig) Validate() error {
	if s.VideoOutput != nil {
		if err := s.VideoOutput.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitTranslationTaskRequestConfigVideoOutput struct {
	// Specifies whether to use custom subtitles.
	CustomSubtitleEnabled *bool `json:"CustomSubtitleEnabled,omitempty" xml:"CustomSubtitleEnabled,omitempty"`
	// Specifies whether to generate dubbing for the translated text.
	DubbingEnabled *bool `json:"DubbingEnabled,omitempty" xml:"DubbingEnabled,omitempty"`
	// Specifies whether to enable lip sync.
	LipSyncEnabled *bool `json:"LipSyncEnabled,omitempty" xml:"LipSyncEnabled,omitempty"`
	// Specifies whether to erase the subtitles in the original video.
	SourceSubtitleErased *bool `json:"SourceSubtitleErased,omitempty" xml:"SourceSubtitleErased,omitempty"`
	// Specifies whether to display only the translated text or bilingual subtitles.
	//
	// example:
	//
	// TARGET
	SubtitleContent *string `json:"SubtitleContent,omitempty" xml:"SubtitleContent,omitempty"`
	// Specifies whether to display subtitles on the screen.
	SubtitleEnabled *bool `json:"SubtitleEnabled,omitempty" xml:"SubtitleEnabled,omitempty"`
	// Specifies whether to deliver additional SRT and ASS subtitle files.
	SubtitleFileEnabled *bool `json:"SubtitleFileEnabled,omitempty" xml:"SubtitleFileEnabled,omitempty"`
	// The position of the subtitles.
	//
	// example:
	//
	// BOTTOM
	SubtitlePosition *string `json:"SubtitlePosition,omitempty" xml:"SubtitlePosition,omitempty"`
}

func (s SubmitTranslationTaskRequestConfigVideoOutput) String() string {
	return dara.Prettify(s)
}

func (s SubmitTranslationTaskRequestConfigVideoOutput) GoString() string {
	return s.String()
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) GetCustomSubtitleEnabled() *bool {
	return s.CustomSubtitleEnabled
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) GetDubbingEnabled() *bool {
	return s.DubbingEnabled
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) GetLipSyncEnabled() *bool {
	return s.LipSyncEnabled
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) GetSourceSubtitleErased() *bool {
	return s.SourceSubtitleErased
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) GetSubtitleContent() *string {
	return s.SubtitleContent
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) GetSubtitleEnabled() *bool {
	return s.SubtitleEnabled
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) GetSubtitleFileEnabled() *bool {
	return s.SubtitleFileEnabled
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) GetSubtitlePosition() *string {
	return s.SubtitlePosition
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) SetCustomSubtitleEnabled(v bool) *SubmitTranslationTaskRequestConfigVideoOutput {
	s.CustomSubtitleEnabled = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) SetDubbingEnabled(v bool) *SubmitTranslationTaskRequestConfigVideoOutput {
	s.DubbingEnabled = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) SetLipSyncEnabled(v bool) *SubmitTranslationTaskRequestConfigVideoOutput {
	s.LipSyncEnabled = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) SetSourceSubtitleErased(v bool) *SubmitTranslationTaskRequestConfigVideoOutput {
	s.SourceSubtitleErased = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) SetSubtitleContent(v string) *SubmitTranslationTaskRequestConfigVideoOutput {
	s.SubtitleContent = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) SetSubtitleEnabled(v bool) *SubmitTranslationTaskRequestConfigVideoOutput {
	s.SubtitleEnabled = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) SetSubtitleFileEnabled(v bool) *SubmitTranslationTaskRequestConfigVideoOutput {
	s.SubtitleFileEnabled = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) SetSubtitlePosition(v string) *SubmitTranslationTaskRequestConfigVideoOutput {
	s.SubtitlePosition = &v
	return s
}

func (s *SubmitTranslationTaskRequestConfigVideoOutput) Validate() error {
	return dara.Validate(s)
}

type SubmitTranslationTaskRequestCustomTerms struct {
	// The source term.
	//
	// example:
	//
	// dog
	SourceTerm *string `json:"SourceTerm,omitempty" xml:"SourceTerm,omitempty"`
	// The target term.
	//
	// example:
	//
	// dog
	TargetTerm *string `json:"TargetTerm,omitempty" xml:"TargetTerm,omitempty"`
}

func (s SubmitTranslationTaskRequestCustomTerms) String() string {
	return dara.Prettify(s)
}

func (s SubmitTranslationTaskRequestCustomTerms) GoString() string {
	return s.String()
}

func (s *SubmitTranslationTaskRequestCustomTerms) GetSourceTerm() *string {
	return s.SourceTerm
}

func (s *SubmitTranslationTaskRequestCustomTerms) GetTargetTerm() *string {
	return s.TargetTerm
}

func (s *SubmitTranslationTaskRequestCustomTerms) SetSourceTerm(v string) *SubmitTranslationTaskRequestCustomTerms {
	s.SourceTerm = &v
	return s
}

func (s *SubmitTranslationTaskRequestCustomTerms) SetTargetTerm(v string) *SubmitTranslationTaskRequestCustomTerms {
	s.TargetTerm = &v
	return s
}

func (s *SubmitTranslationTaskRequestCustomTerms) Validate() error {
	return dara.Validate(s)
}
