// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitTranslationTaskShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAPIKey(v string) *SubmitTranslationTaskShrinkRequest
	GetAPIKey() *string
	SetBaseTaskId(v string) *SubmitTranslationTaskShrinkRequest
	GetBaseTaskId() *string
	SetConfigShrink(v string) *SubmitTranslationTaskShrinkRequest
	GetConfigShrink() *string
	SetCustomTermsShrink(v string) *SubmitTranslationTaskShrinkRequest
	GetCustomTermsShrink() *string
	SetTaskId(v string) *SubmitTranslationTaskShrinkRequest
	GetTaskId() *string
	SetUseNewCommercialFlow(v bool) *SubmitTranslationTaskShrinkRequest
	GetUseNewCommercialFlow() *bool
}

type SubmitTranslationTaskShrinkRequest struct {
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
	ConfigShrink *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The custom terms.
	//
	// 	Notice: Custom terms are for reference only. The actual translation results may vary. The final output shall prevail.</notice>
	//
	// example:
	//
	// [{"SourceTerm":"dog", "TargetTerm":"dog"}]
	CustomTermsShrink *string `json:"CustomTerms,omitempty" xml:"CustomTerms,omitempty"`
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

func (s SubmitTranslationTaskShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitTranslationTaskShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitTranslationTaskShrinkRequest) GetAPIKey() *string {
	return s.APIKey
}

func (s *SubmitTranslationTaskShrinkRequest) GetBaseTaskId() *string {
	return s.BaseTaskId
}

func (s *SubmitTranslationTaskShrinkRequest) GetConfigShrink() *string {
	return s.ConfigShrink
}

func (s *SubmitTranslationTaskShrinkRequest) GetCustomTermsShrink() *string {
	return s.CustomTermsShrink
}

func (s *SubmitTranslationTaskShrinkRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *SubmitTranslationTaskShrinkRequest) GetUseNewCommercialFlow() *bool {
	return s.UseNewCommercialFlow
}

func (s *SubmitTranslationTaskShrinkRequest) SetAPIKey(v string) *SubmitTranslationTaskShrinkRequest {
	s.APIKey = &v
	return s
}

func (s *SubmitTranslationTaskShrinkRequest) SetBaseTaskId(v string) *SubmitTranslationTaskShrinkRequest {
	s.BaseTaskId = &v
	return s
}

func (s *SubmitTranslationTaskShrinkRequest) SetConfigShrink(v string) *SubmitTranslationTaskShrinkRequest {
	s.ConfigShrink = &v
	return s
}

func (s *SubmitTranslationTaskShrinkRequest) SetCustomTermsShrink(v string) *SubmitTranslationTaskShrinkRequest {
	s.CustomTermsShrink = &v
	return s
}

func (s *SubmitTranslationTaskShrinkRequest) SetTaskId(v string) *SubmitTranslationTaskShrinkRequest {
	s.TaskId = &v
	return s
}

func (s *SubmitTranslationTaskShrinkRequest) SetUseNewCommercialFlow(v bool) *SubmitTranslationTaskShrinkRequest {
	s.UseNewCommercialFlow = &v
	return s
}

func (s *SubmitTranslationTaskShrinkRequest) Validate() error {
	return dara.Validate(s)
}
