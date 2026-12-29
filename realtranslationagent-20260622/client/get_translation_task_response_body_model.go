// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTranslationTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetTranslationTaskResponseBody
	GetCode() *string
	SetData(v *GetTranslationTaskResponseBodyData) *GetTranslationTaskResponseBody
	GetData() *GetTranslationTaskResponseBodyData
	SetMessage(v string) *GetTranslationTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetTranslationTaskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetTranslationTaskResponseBody
	GetSuccess() *bool
}

type GetTranslationTaskResponseBody struct {
	// The response code.
	//
	// example:
	//
	// success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The business data.
	Data *GetTranslationTaskResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EDD51FD8-93E0-5161-BCA6-38A8393F26D9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetTranslationTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTranslationTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetTranslationTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetTranslationTaskResponseBody) GetData() *GetTranslationTaskResponseBodyData {
	return s.Data
}

func (s *GetTranslationTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetTranslationTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTranslationTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetTranslationTaskResponseBody) SetCode(v string) *GetTranslationTaskResponseBody {
	s.Code = &v
	return s
}

func (s *GetTranslationTaskResponseBody) SetData(v *GetTranslationTaskResponseBodyData) *GetTranslationTaskResponseBody {
	s.Data = v
	return s
}

func (s *GetTranslationTaskResponseBody) SetMessage(v string) *GetTranslationTaskResponseBody {
	s.Message = &v
	return s
}

func (s *GetTranslationTaskResponseBody) SetRequestId(v string) *GetTranslationTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTranslationTaskResponseBody) SetSuccess(v bool) *GetTranslationTaskResponseBody {
	s.Success = &v
	return s
}

func (s *GetTranslationTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTranslationTaskResponseBodyData struct {
	// The request ID of the agent platform for document body translation. This value is empty if not obtained. It is different from the RequestId of the current query.
	//
	// example:
	//
	// mq-408cc8807278e81cdfab3940af825d03ecc33aa2d9d35d95f57bac406587
	AgentRequestId *string `json:"AgentRequestId,omitempty" xml:"AgentRequestId,omitempty"`
	// The session ID of the agent used for document body translation. This value is empty if not obtained.
	//
	// example:
	//
	// word-62199-1797410206185
	AgentSessionId *string `json:"AgentSessionId,omitempty" xml:"AgentSessionId,omitempty"`
	// The trace ID of the agent platform for document body translation. This value is empty if not obtained.
	//
	// example:
	//
	// cc8e9885-a08c-393a-b9cf-eea9a37a0f74
	AgentTraceId *string `json:"AgentTraceId,omitempty" xml:"AgentTraceId,omitempty"`
	// The ID of the previously submitted translation task. This parameter is passed when a translation task is resubmitted.
	//
	// example:
	//
	// f9c35b0453b
	BaseTaskId *string `json:"BaseTaskId,omitempty" xml:"BaseTaskId,omitempty"`
	// The translation configuration.
	Config *GetTranslationTaskResponseBodyDataConfig `json:"Config,omitempty" xml:"Config,omitempty" type:"Struct"`
	// The number of credits consumed by the current task.
	//
	// example:
	//
	// 2.5510
	CostCredits *float64 `json:"CostCredits,omitempty" xml:"CostCredits,omitempty"`
	// The time consumed in milliseconds.
	//
	// example:
	//
	// 43
	CostTime *int64 `json:"CostTime,omitempty" xml:"CostTime,omitempty"`
	// Specifies whether the credits for the task have been confirmed and deducted.
	CreditsDeducted *bool `json:"CreditsDeducted,omitempty" xml:"CreditsDeducted,omitempty"`
	// The error message when the task fails.
	//
	// example:
	//
	// error
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The estimated number of credits to be consumed.
	//
	// example:
	//
	// 2.5510
	EstimatedCostCredits *float64 `json:"EstimatedCostCredits,omitempty" xml:"EstimatedCostCredits,omitempty"`
	// The estimated translation time in **seconds**.
	//
	// example:
	//
	// 40000
	EstimatedTime *int64 `json:"EstimatedTime,omitempty" xml:"EstimatedTime,omitempty"`
	// The terms used in the current task.
	ExtractedTerms []*GetTranslationTaskResponseBodyDataExtractedTerms `json:"ExtractedTerms,omitempty" xml:"ExtractedTerms,omitempty" type:"Repeated"`
	// The failure code. This parameter has a value only when the task is blocked due to no human voice detected. The value is VIDEO_NO_SPEECH.
	//
	// example:
	//
	// VIDEO_NO_SPEECH
	FailureCode *string `json:"FailureCode,omitempty" xml:"FailureCode,omitempty"`
	// The parsed file format.
	//
	// example:
	//
	// PPTX
	FileFormat *string `json:"FileFormat,omitempty" xml:"FileFormat,omitempty"`
	// The file name.
	//
	// example:
	//
	// translated_a_file.pptx
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The task completion time. The value is a 13-digit timestamp.
	//
	// example:
	//
	// 1774147442
	FinishedAt *string `json:"FinishedAt,omitempty" xml:"FinishedAt,omitempty"`
	// The languages that support font modification and their corresponding font lists. The key of the map indicates the language. Currently supported languages include English, French, Indonesian, and Japanese.
	//
	// example:
	//
	// {
	//
	//     "default": [
	//
	//         "Arial",
	//
	//         "Calibri",
	//
	//         "Times New Roman"
	//
	//     ],
	//
	//     "ja": [
	//
	//         "MS Mincho",
	//
	//         "Yu Mincho",
	//
	//         "Meiryo"
	//
	//     ],
	//
	//     "en": [
	//
	//         "Times New Roman",
	//
	//         "Calibri",
	//
	//         "Arial"
	//
	//     ],
	//
	//     "id": [
	//
	//         "Arial",
	//
	//         "Calibri",
	//
	//         "Times New Roman"
	//
	//     ],
	//
	//     "fr": [
	//
	//         "Calibri",
	//
	//         "Arial",
	//
	//         "Marianne"
	//
	//     ]
	//
	// }
	Fonts map[string][]*string `json:"Fonts,omitempty" xml:"Fonts,omitempty"`
	// Specifies whether a full preview of the translated text is allowed. In scenarios such as free retranslation, a full preview is allowed even if no fees have been deducted.
	FullPreviewAllowed *bool `json:"FullPreviewAllowed,omitempty" xml:"FullPreviewAllowed,omitempty"`
	// The ID of the organization.
	//
	// example:
	//
	// org_e5b74*****9c94209
	OrgId *string `json:"OrgId,omitempty" xml:"OrgId,omitempty"`
	// The source file URL.
	//
	// example:
	//
	// translated_a_file.pptx
	OriginalFileName *string `json:"OriginalFileName,omitempty" xml:"OriginalFileName,omitempty"`
	// The page count of the uploaded file.
	//
	// example:
	//
	// 0
	PageCount *int64 `json:"PageCount,omitempty" xml:"PageCount,omitempty"`
	// The progress percentage.
	//
	// example:
	//
	// 90
	Progress *int32 `json:"Progress,omitempty" xml:"Progress,omitempty"`
	// The task status.
	//
	// example:
	//
	// PROCESSING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the translation task.
	//
	// example:
	//
	// f9c35b0453b
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The task type. Valid values:
	//
	// - DOCUMENT: Document.
	//
	// example:
	//
	// DOCUMENT
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
	// The word count of the uploaded document.
	//
	// example:
	//
	// 1600
	WordCount *int64 `json:"WordCount,omitempty" xml:"WordCount,omitempty"`
	// The ID of the workspace.
	//
	// example:
	//
	// c2b898f******c985c
	WorkSpaceId *string `json:"WorkSpaceId,omitempty" xml:"WorkSpaceId,omitempty"`
}

func (s GetTranslationTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTranslationTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTranslationTaskResponseBodyData) GetAgentRequestId() *string {
	return s.AgentRequestId
}

func (s *GetTranslationTaskResponseBodyData) GetAgentSessionId() *string {
	return s.AgentSessionId
}

func (s *GetTranslationTaskResponseBodyData) GetAgentTraceId() *string {
	return s.AgentTraceId
}

func (s *GetTranslationTaskResponseBodyData) GetBaseTaskId() *string {
	return s.BaseTaskId
}

func (s *GetTranslationTaskResponseBodyData) GetConfig() *GetTranslationTaskResponseBodyDataConfig {
	return s.Config
}

func (s *GetTranslationTaskResponseBodyData) GetCostCredits() *float64 {
	return s.CostCredits
}

func (s *GetTranslationTaskResponseBodyData) GetCostTime() *int64 {
	return s.CostTime
}

func (s *GetTranslationTaskResponseBodyData) GetCreditsDeducted() *bool {
	return s.CreditsDeducted
}

func (s *GetTranslationTaskResponseBodyData) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetTranslationTaskResponseBodyData) GetEstimatedCostCredits() *float64 {
	return s.EstimatedCostCredits
}

func (s *GetTranslationTaskResponseBodyData) GetEstimatedTime() *int64 {
	return s.EstimatedTime
}

func (s *GetTranslationTaskResponseBodyData) GetExtractedTerms() []*GetTranslationTaskResponseBodyDataExtractedTerms {
	return s.ExtractedTerms
}

func (s *GetTranslationTaskResponseBodyData) GetFailureCode() *string {
	return s.FailureCode
}

func (s *GetTranslationTaskResponseBodyData) GetFileFormat() *string {
	return s.FileFormat
}

func (s *GetTranslationTaskResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetTranslationTaskResponseBodyData) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *GetTranslationTaskResponseBodyData) GetFonts() map[string][]*string {
	return s.Fonts
}

func (s *GetTranslationTaskResponseBodyData) GetFullPreviewAllowed() *bool {
	return s.FullPreviewAllowed
}

func (s *GetTranslationTaskResponseBodyData) GetOrgId() *string {
	return s.OrgId
}

func (s *GetTranslationTaskResponseBodyData) GetOriginalFileName() *string {
	return s.OriginalFileName
}

func (s *GetTranslationTaskResponseBodyData) GetPageCount() *int64 {
	return s.PageCount
}

func (s *GetTranslationTaskResponseBodyData) GetProgress() *int32 {
	return s.Progress
}

func (s *GetTranslationTaskResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetTranslationTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *GetTranslationTaskResponseBodyData) GetTaskType() *string {
	return s.TaskType
}

func (s *GetTranslationTaskResponseBodyData) GetWordCount() *int64 {
	return s.WordCount
}

func (s *GetTranslationTaskResponseBodyData) GetWorkSpaceId() *string {
	return s.WorkSpaceId
}

func (s *GetTranslationTaskResponseBodyData) SetAgentRequestId(v string) *GetTranslationTaskResponseBodyData {
	s.AgentRequestId = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetAgentSessionId(v string) *GetTranslationTaskResponseBodyData {
	s.AgentSessionId = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetAgentTraceId(v string) *GetTranslationTaskResponseBodyData {
	s.AgentTraceId = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetBaseTaskId(v string) *GetTranslationTaskResponseBodyData {
	s.BaseTaskId = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetConfig(v *GetTranslationTaskResponseBodyDataConfig) *GetTranslationTaskResponseBodyData {
	s.Config = v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetCostCredits(v float64) *GetTranslationTaskResponseBodyData {
	s.CostCredits = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetCostTime(v int64) *GetTranslationTaskResponseBodyData {
	s.CostTime = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetCreditsDeducted(v bool) *GetTranslationTaskResponseBodyData {
	s.CreditsDeducted = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetErrorMessage(v string) *GetTranslationTaskResponseBodyData {
	s.ErrorMessage = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetEstimatedCostCredits(v float64) *GetTranslationTaskResponseBodyData {
	s.EstimatedCostCredits = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetEstimatedTime(v int64) *GetTranslationTaskResponseBodyData {
	s.EstimatedTime = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetExtractedTerms(v []*GetTranslationTaskResponseBodyDataExtractedTerms) *GetTranslationTaskResponseBodyData {
	s.ExtractedTerms = v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetFailureCode(v string) *GetTranslationTaskResponseBodyData {
	s.FailureCode = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetFileFormat(v string) *GetTranslationTaskResponseBodyData {
	s.FileFormat = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetFileName(v string) *GetTranslationTaskResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetFinishedAt(v string) *GetTranslationTaskResponseBodyData {
	s.FinishedAt = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetFonts(v map[string][]*string) *GetTranslationTaskResponseBodyData {
	s.Fonts = v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetFullPreviewAllowed(v bool) *GetTranslationTaskResponseBodyData {
	s.FullPreviewAllowed = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetOrgId(v string) *GetTranslationTaskResponseBodyData {
	s.OrgId = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetOriginalFileName(v string) *GetTranslationTaskResponseBodyData {
	s.OriginalFileName = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetPageCount(v int64) *GetTranslationTaskResponseBodyData {
	s.PageCount = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetProgress(v int32) *GetTranslationTaskResponseBodyData {
	s.Progress = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetStatus(v string) *GetTranslationTaskResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetTaskId(v string) *GetTranslationTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetTaskType(v string) *GetTranslationTaskResponseBodyData {
	s.TaskType = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetWordCount(v int64) *GetTranslationTaskResponseBodyData {
	s.WordCount = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) SetWorkSpaceId(v string) *GetTranslationTaskResponseBodyData {
	s.WorkSpaceId = &v
	return s
}

func (s *GetTranslationTaskResponseBodyData) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	if s.ExtractedTerms != nil {
		for _, item := range s.ExtractedTerms {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetTranslationTaskResponseBodyDataConfig struct {
	// The confidentiality level. Valid values:
	//
	// - public: Standard confidentiality.
	//
	// example:
	//
	// public
	SecurityLevel *string `json:"SecurityLevel,omitempty" xml:"SecurityLevel,omitempty"`
	// The source language of the file.
	//
	// example:
	//
	// zh
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// The translation style. This parameter takes effect only when the translated file is a PPT file. Valid values:
	//
	// - normal: Standard. The original information is fully preserved.
	//
	// - minimal: Concise. The information is more concise and the layout is more visually appealing.
	//
	// example:
	//
	// minimal
	Style *string `json:"Style,omitempty" xml:"Style,omitempty"`
	// The target language.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"TargetLanguage,omitempty" xml:"TargetLanguage,omitempty"`
	// The translation template. Valid values:
	//
	// - common: General.
	//
	// example:
	//
	// common
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The video subtitle and dubbing options. This parameter takes effect only for video tasks.
	VideoOutput *GetTranslationTaskResponseBodyDataConfigVideoOutput `json:"VideoOutput,omitempty" xml:"VideoOutput,omitempty" type:"Struct"`
}

func (s GetTranslationTaskResponseBodyDataConfig) String() string {
	return dara.Prettify(s)
}

func (s GetTranslationTaskResponseBodyDataConfig) GoString() string {
	return s.String()
}

func (s *GetTranslationTaskResponseBodyDataConfig) GetSecurityLevel() *string {
	return s.SecurityLevel
}

func (s *GetTranslationTaskResponseBodyDataConfig) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *GetTranslationTaskResponseBodyDataConfig) GetStyle() *string {
	return s.Style
}

func (s *GetTranslationTaskResponseBodyDataConfig) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *GetTranslationTaskResponseBodyDataConfig) GetTemplate() *string {
	return s.Template
}

func (s *GetTranslationTaskResponseBodyDataConfig) GetVideoOutput() *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	return s.VideoOutput
}

func (s *GetTranslationTaskResponseBodyDataConfig) SetSecurityLevel(v string) *GetTranslationTaskResponseBodyDataConfig {
	s.SecurityLevel = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfig) SetSourceLanguage(v string) *GetTranslationTaskResponseBodyDataConfig {
	s.SourceLanguage = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfig) SetStyle(v string) *GetTranslationTaskResponseBodyDataConfig {
	s.Style = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfig) SetTargetLanguage(v string) *GetTranslationTaskResponseBodyDataConfig {
	s.TargetLanguage = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfig) SetTemplate(v string) *GetTranslationTaskResponseBodyDataConfig {
	s.Template = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfig) SetVideoOutput(v *GetTranslationTaskResponseBodyDataConfigVideoOutput) *GetTranslationTaskResponseBodyDataConfig {
	s.VideoOutput = v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfig) Validate() error {
	if s.VideoOutput != nil {
		if err := s.VideoOutput.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTranslationTaskResponseBodyDataConfigVideoOutput struct {
	// The number of custom subtitle cues. This parameter is returned only when custom subtitles are enabled.
	//
	// example:
	//
	// 20
	CustomSubtitleCueCount *int32 `json:"CustomSubtitleCueCount,omitempty" xml:"CustomSubtitleCueCount,omitempty"`
	// Specifies whether custom subtitles are used.
	CustomSubtitleEnabled *bool `json:"CustomSubtitleEnabled,omitempty" xml:"CustomSubtitleEnabled,omitempty"`
	// Specifies whether to generate dubbing in the target language.
	DubbingEnabled *bool `json:"DubbingEnabled,omitempty" xml:"DubbingEnabled,omitempty"`
	// Specifies whether lip sync is enabled for the current task.
	LipSyncEnabled *bool `json:"LipSyncEnabled,omitempty" xml:"LipSyncEnabled,omitempty"`
	// Specifies whether to erase the original subtitles in the video.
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

func (s GetTranslationTaskResponseBodyDataConfigVideoOutput) String() string {
	return dara.Prettify(s)
}

func (s GetTranslationTaskResponseBodyDataConfigVideoOutput) GoString() string {
	return s.String()
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetCustomSubtitleCueCount() *int32 {
	return s.CustomSubtitleCueCount
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetCustomSubtitleEnabled() *bool {
	return s.CustomSubtitleEnabled
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetDubbingEnabled() *bool {
	return s.DubbingEnabled
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetLipSyncEnabled() *bool {
	return s.LipSyncEnabled
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetSourceSubtitleErased() *bool {
	return s.SourceSubtitleErased
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetSubtitleContent() *string {
	return s.SubtitleContent
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetSubtitleEnabled() *bool {
	return s.SubtitleEnabled
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetSubtitleFileEnabled() *bool {
	return s.SubtitleFileEnabled
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) GetSubtitlePosition() *string {
	return s.SubtitlePosition
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetCustomSubtitleCueCount(v int32) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.CustomSubtitleCueCount = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetCustomSubtitleEnabled(v bool) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.CustomSubtitleEnabled = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetDubbingEnabled(v bool) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.DubbingEnabled = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetLipSyncEnabled(v bool) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.LipSyncEnabled = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetSourceSubtitleErased(v bool) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.SourceSubtitleErased = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetSubtitleContent(v string) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.SubtitleContent = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetSubtitleEnabled(v bool) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.SubtitleEnabled = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetSubtitleFileEnabled(v bool) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.SubtitleFileEnabled = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) SetSubtitlePosition(v string) *GetTranslationTaskResponseBodyDataConfigVideoOutput {
	s.SubtitlePosition = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataConfigVideoOutput) Validate() error {
	return dara.Validate(s)
}

type GetTranslationTaskResponseBodyDataExtractedTerms struct {
	// The source term.
	//
	// example:
	//
	// Puppy
	SourceTerm *string `json:"SourceTerm,omitempty" xml:"SourceTerm,omitempty"`
	// The target term.
	//
	// example:
	//
	// dog
	TargetTerm *string `json:"TargetTerm,omitempty" xml:"TargetTerm,omitempty"`
}

func (s GetTranslationTaskResponseBodyDataExtractedTerms) String() string {
	return dara.Prettify(s)
}

func (s GetTranslationTaskResponseBodyDataExtractedTerms) GoString() string {
	return s.String()
}

func (s *GetTranslationTaskResponseBodyDataExtractedTerms) GetSourceTerm() *string {
	return s.SourceTerm
}

func (s *GetTranslationTaskResponseBodyDataExtractedTerms) GetTargetTerm() *string {
	return s.TargetTerm
}

func (s *GetTranslationTaskResponseBodyDataExtractedTerms) SetSourceTerm(v string) *GetTranslationTaskResponseBodyDataExtractedTerms {
	s.SourceTerm = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataExtractedTerms) SetTargetTerm(v string) *GetTranslationTaskResponseBodyDataExtractedTerms {
	s.TargetTerm = &v
	return s
}

func (s *GetTranslationTaskResponseBodyDataExtractedTerms) Validate() error {
	return dara.Validate(s)
}
