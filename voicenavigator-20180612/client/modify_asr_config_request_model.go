// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAsrConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppKey(v string) *ModifyAsrConfigRequest
	GetAppKey() *string
	SetAsrAcousticModelId(v string) *ModifyAsrConfigRequest
	GetAsrAcousticModelId() *string
	SetAsrClassVocabularyId(v string) *ModifyAsrConfigRequest
	GetAsrClassVocabularyId() *string
	SetAsrContextEnabled(v bool) *ModifyAsrConfigRequest
	GetAsrContextEnabled() *bool
	SetAsrCustomizationId(v string) *ModifyAsrConfigRequest
	GetAsrCustomizationId() *string
	SetAsrOverrides(v string) *ModifyAsrConfigRequest
	GetAsrOverrides() *string
	SetAsrOverridesUuid(v string) *ModifyAsrConfigRequest
	GetAsrOverridesUuid() *string
	SetAsrVocabularyId(v string) *ModifyAsrConfigRequest
	GetAsrVocabularyId() *string
	SetConfigLevel(v int32) *ModifyAsrConfigRequest
	GetConfigLevel() *int32
	SetEngine(v string) *ModifyAsrConfigRequest
	GetEngine() *string
	SetEngineXunfei(v string) *ModifyAsrConfigRequest
	GetEngineXunfei() *string
	SetEntryId(v string) *ModifyAsrConfigRequest
	GetEntryId() *string
	SetNlsServiceType(v string) *ModifyAsrConfigRequest
	GetNlsServiceType() *string
}

type ModifyAsrConfigRequest struct {
	// The AppKey of the engine.
	//
	// example:
	//
	// your_app_key
	AppKey *string `json:"AppKey,omitempty" xml:"AppKey,omitempty"`
	// The ASR acoustic model ID.
	//
	// example:
	//
	// 6cc9f5ca-2cb6-4cc7-a46b-2bbfd3e61b22
	AsrAcousticModelId *string `json:"AsrAcousticModelId,omitempty" xml:"AsrAcousticModelId,omitempty"`
	// The ASR class vocabulary ID.
	//
	// example:
	//
	// 6cc9f5ca-2cb6-4cc7-a46b-2bbfd3e61b22
	AsrClassVocabularyId *string `json:"AsrClassVocabularyId,omitempty" xml:"AsrClassVocabularyId,omitempty"`
	// Specifies whether to enable the ASR context.
	//
	// example:
	//
	// true
	AsrContextEnabled *bool `json:"AsrContextEnabled,omitempty" xml:"AsrContextEnabled,omitempty"`
	// The dataset ID.
	//
	// example:
	//
	// 6cc9f5ca-2cb6-4cc7-a46b-2bbfd3e61b22
	AsrCustomizationId *string `json:"AsrCustomizationId,omitempty" xml:"AsrCustomizationId,omitempty"`
	// The ASR error correction dictionary.
	//
	// example:
	//
	// [{"misrecognizedText":"Hello","correctedText":"Hi"}]
	AsrOverrides *string `json:"AsrOverrides,omitempty" xml:"AsrOverrides,omitempty"`
	// The ID of the ASR error correction dictionary.
	//
	// example:
	//
	// 94001ae8-72fd-4f93-84dc-e58e2b20363b
	AsrOverridesUuid *string `json:"AsrOverridesUuid,omitempty" xml:"AsrOverridesUuid,omitempty"`
	// The hot word ID. You can view the ASR hot word ID on the [ASR Hot Word Management page](https://aiccs.console.aliyun.com/sentence/vocab?spm=a2c4g.11186623.0.0.7f9bf965IKBpsi).
	//
	// example:
	//
	// 6cc9f5ca-2cb6-4cc7-a46b-2bbfd3e61b22
	AsrVocabularyId *string `json:"AsrVocabularyId,omitempty" xml:"AsrVocabularyId,omitempty"`
	// The policy level. Valid values: 0: system, 1: tenant, 2: instance.
	//
	// example:
	//
	// 0
	ConfigLevel *int32 `json:"ConfigLevel,omitempty" xml:"ConfigLevel,omitempty"`
	// The TTS engine.
	//
	// example:
	//
	// ali
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The iFLYTEK ASR configuration parameters.
	//
	// example:
	//
	// {"Uuid":"b06c4ed3-a5e3-4c55-92b7-c2d2a88ca37f"}
	EngineXunfei *string `json:"EngineXunfei,omitempty" xml:"EngineXunfei,omitempty"`
	// The entity ID corresponding to the config level.
	//
	// example:
	//
	// 6cc9f5ca-2cb6-4cc7-a46b-2bbfd3e61b22
	EntryId *string `json:"EntryId,omitempty" xml:"EntryId,omitempty"`
	// NluServiceType
	//
	// example:
	//
	// Speech recognition
	NlsServiceType *string `json:"NlsServiceType,omitempty" xml:"NlsServiceType,omitempty"`
}

func (s ModifyAsrConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAsrConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyAsrConfigRequest) GetAppKey() *string {
	return s.AppKey
}

func (s *ModifyAsrConfigRequest) GetAsrAcousticModelId() *string {
	return s.AsrAcousticModelId
}

func (s *ModifyAsrConfigRequest) GetAsrClassVocabularyId() *string {
	return s.AsrClassVocabularyId
}

func (s *ModifyAsrConfigRequest) GetAsrContextEnabled() *bool {
	return s.AsrContextEnabled
}

func (s *ModifyAsrConfigRequest) GetAsrCustomizationId() *string {
	return s.AsrCustomizationId
}

func (s *ModifyAsrConfigRequest) GetAsrOverrides() *string {
	return s.AsrOverrides
}

func (s *ModifyAsrConfigRequest) GetAsrOverridesUuid() *string {
	return s.AsrOverridesUuid
}

func (s *ModifyAsrConfigRequest) GetAsrVocabularyId() *string {
	return s.AsrVocabularyId
}

func (s *ModifyAsrConfigRequest) GetConfigLevel() *int32 {
	return s.ConfigLevel
}

func (s *ModifyAsrConfigRequest) GetEngine() *string {
	return s.Engine
}

func (s *ModifyAsrConfigRequest) GetEngineXunfei() *string {
	return s.EngineXunfei
}

func (s *ModifyAsrConfigRequest) GetEntryId() *string {
	return s.EntryId
}

func (s *ModifyAsrConfigRequest) GetNlsServiceType() *string {
	return s.NlsServiceType
}

func (s *ModifyAsrConfigRequest) SetAppKey(v string) *ModifyAsrConfigRequest {
	s.AppKey = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetAsrAcousticModelId(v string) *ModifyAsrConfigRequest {
	s.AsrAcousticModelId = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetAsrClassVocabularyId(v string) *ModifyAsrConfigRequest {
	s.AsrClassVocabularyId = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetAsrContextEnabled(v bool) *ModifyAsrConfigRequest {
	s.AsrContextEnabled = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetAsrCustomizationId(v string) *ModifyAsrConfigRequest {
	s.AsrCustomizationId = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetAsrOverrides(v string) *ModifyAsrConfigRequest {
	s.AsrOverrides = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetAsrOverridesUuid(v string) *ModifyAsrConfigRequest {
	s.AsrOverridesUuid = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetAsrVocabularyId(v string) *ModifyAsrConfigRequest {
	s.AsrVocabularyId = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetConfigLevel(v int32) *ModifyAsrConfigRequest {
	s.ConfigLevel = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetEngine(v string) *ModifyAsrConfigRequest {
	s.Engine = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetEngineXunfei(v string) *ModifyAsrConfigRequest {
	s.EngineXunfei = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetEntryId(v string) *ModifyAsrConfigRequest {
	s.EntryId = &v
	return s
}

func (s *ModifyAsrConfigRequest) SetNlsServiceType(v string) *ModifyAsrConfigRequest {
	s.NlsServiceType = &v
	return s
}

func (s *ModifyAsrConfigRequest) Validate() error {
	return dara.Validate(s)
}
