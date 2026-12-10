// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAiVoiceAgentDetailNewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryAiVoiceAgentDetailNewResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryAiVoiceAgentDetailNewResponseBody
	GetCode() *string
	SetData(v *QueryAiVoiceAgentDetailNewResponseBodyData) *QueryAiVoiceAgentDetailNewResponseBody
	GetData() *QueryAiVoiceAgentDetailNewResponseBodyData
	SetMessage(v string) *QueryAiVoiceAgentDetailNewResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryAiVoiceAgentDetailNewResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryAiVoiceAgentDetailNewResponseBody
	GetSuccess() *bool
}

type QueryAiVoiceAgentDetailNewResponseBody struct {
	// The detailed reason for access denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The agent details data.
	Data *QueryAiVoiceAgentDetailNewResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The status code description.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 742C9243-2870-B8D6-0C68-C12345AABBCC0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the API call is successful. Valid values:
	//
	// - **true**: Successful.
	//
	// - **false**: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBody) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) GetData() *QueryAiVoiceAgentDetailNewResponseBodyData {
	return s.Data
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) SetAccessDeniedDetail(v string) *QueryAiVoiceAgentDetailNewResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) SetCode(v string) *QueryAiVoiceAgentDetailNewResponseBody {
	s.Code = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) SetData(v *QueryAiVoiceAgentDetailNewResponseBodyData) *QueryAiVoiceAgentDetailNewResponseBody {
	s.Data = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) SetMessage(v string) *QueryAiVoiceAgentDetailNewResponseBody {
	s.Message = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) SetRequestId(v string) *QueryAiVoiceAgentDetailNewResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) SetSuccess(v bool) *QueryAiVoiceAgentDetailNewResponseBody {
	s.Success = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyData struct {
	// The voice configuration for intelligent outbound calls.
	AgentCallConfig *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig `json:"AgentCallConfig,omitempty" xml:"AgentCallConfig,omitempty" type:"Struct"`
	// The agent business requirement configuration.
	AgentDemandConfig *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig `json:"AgentDemandConfig,omitempty" xml:"AgentDemandConfig,omitempty" type:"Struct"`
	// The description of the agent.
	//
	// example:
	//
	// Used for daily testing
	AgentDesc *string `json:"AgentDesc,omitempty" xml:"AgentDesc,omitempty"`
	// The agent ID.
	//
	// example:
	//
	// 3021893791
	AgentId *int64 `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	// The build mode. Valid values:
	//
	// - 0: Prompt mode.
	//
	// - 1: Dialog flow mode.
	//
	// example:
	//
	// 1
	AgentMode *int64 `json:"AgentMode,omitempty" xml:"AgentMode,omitempty"`
	// The name of the agent.
	//
	// example:
	//
	// Test agent
	AgentName *string `json:"AgentName,omitempty" xml:"AgentName,omitempty"`
	// The deployment status. Valid values:
	//
	// - 0: Not in effect (NOT_EFFECT).
	//
	// - 1: In effect (EFFECT).
	//
	// example:
	//
	// 1
	BranchDeployStatus *int64 `json:"BranchDeployStatus,omitempty" xml:"BranchDeployStatus,omitempty"`
	// The branch description.
	//
	// example:
	//
	// Default branch
	BranchDesc *string `json:"BranchDesc,omitempty" xml:"BranchDesc,omitempty"`
	// The branch ID.
	//
	// example:
	//
	// 18
	BranchId *int64 `json:"BranchId,omitempty" xml:"BranchId,omitempty"`
	// The branch name.
	//
	// example:
	//
	// Default version
	BranchName *string `json:"BranchName,omitempty" xml:"BranchName,omitempty"`
	// The knowledge base configuration.
	KnowledgeConfig *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig `json:"KnowledgeConfig,omitempty" xml:"KnowledgeConfig,omitempty" type:"Struct"`
	// The call variable configuration.
	PhoneTagConfig []*QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig `json:"PhoneTagConfig,omitempty" xml:"PhoneTagConfig,omitempty" type:"Repeated"`
	// The scenario.
	//
	// example:
	//
	// Individual customer lead conversion
	Scene *string `json:"Scene,omitempty" xml:"Scene,omitempty"`
	// The service direction.
	//
	// example:
	//
	// Sample value sample value
	ServiceDirection *string `json:"ServiceDirection,omitempty" xml:"ServiceDirection,omitempty"`
	// The call summary configuration.
	SummaryConfig *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig `json:"SummaryConfig,omitempty" xml:"SummaryConfig,omitempty" type:"Struct"`
	// The version description.
	//
	// example:
	//
	// Test the first version
	VersionDesc *string `json:"VersionDesc,omitempty" xml:"VersionDesc,omitempty"`
	// The version ID.
	//
	// example:
	//
	// 89
	VersionId *int64 `json:"VersionId,omitempty" xml:"VersionId,omitempty"`
	// The version name.
	//
	// example:
	//
	// Test version 1
	VersionName *string `json:"VersionName,omitempty" xml:"VersionName,omitempty"`
	// The publish status of the version. Valid values: 0: unpublished, 1: published, 2: draft.
	//
	// example:
	//
	// 1
	VersionPublishStatus *int64 `json:"VersionPublishStatus,omitempty" xml:"VersionPublishStatus,omitempty"`
	// The last publish time of the version. Format: YYYY-MM-DD HH:mm:ss.
	//
	// example:
	//
	// 2024-01-15 10:30:00
	VersionPublishTime *string `json:"VersionPublishTime,omitempty" xml:"VersionPublishTime,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetAgentCallConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	return s.AgentCallConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetAgentDemandConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig {
	return s.AgentDemandConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetAgentDesc() *string {
	return s.AgentDesc
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetAgentId() *int64 {
	return s.AgentId
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetAgentMode() *int64 {
	return s.AgentMode
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetAgentName() *string {
	return s.AgentName
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetBranchDeployStatus() *int64 {
	return s.BranchDeployStatus
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetBranchDesc() *string {
	return s.BranchDesc
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetBranchId() *int64 {
	return s.BranchId
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetBranchName() *string {
	return s.BranchName
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetKnowledgeConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig {
	return s.KnowledgeConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetPhoneTagConfig() []*QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig {
	return s.PhoneTagConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetScene() *string {
	return s.Scene
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetServiceDirection() *string {
	return s.ServiceDirection
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetSummaryConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig {
	return s.SummaryConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetVersionDesc() *string {
	return s.VersionDesc
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetVersionId() *int64 {
	return s.VersionId
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetVersionName() *string {
	return s.VersionName
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetVersionPublishStatus() *int64 {
	return s.VersionPublishStatus
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) GetVersionPublishTime() *string {
	return s.VersionPublishTime
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetAgentCallConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.AgentCallConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetAgentDemandConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.AgentDemandConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetAgentDesc(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.AgentDesc = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetAgentId(v int64) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.AgentId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetAgentMode(v int64) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.AgentMode = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetAgentName(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.AgentName = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetBranchDeployStatus(v int64) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.BranchDeployStatus = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetBranchDesc(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.BranchDesc = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetBranchId(v int64) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.BranchId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetBranchName(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.BranchName = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetKnowledgeConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.KnowledgeConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetPhoneTagConfig(v []*QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.PhoneTagConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetScene(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.Scene = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetServiceDirection(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.ServiceDirection = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetSummaryConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.SummaryConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetVersionDesc(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.VersionDesc = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetVersionId(v int64) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.VersionId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetVersionName(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.VersionName = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetVersionPublishStatus(v int64) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.VersionPublishStatus = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) SetVersionPublishTime(v string) *QueryAiVoiceAgentDetailNewResponseBodyData {
	s.VersionPublishTime = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyData) Validate() error {
	if s.AgentCallConfig != nil {
		if err := s.AgentCallConfig.Validate(); err != nil {
			return err
		}
	}
	if s.AgentDemandConfig != nil {
		if err := s.AgentDemandConfig.Validate(); err != nil {
			return err
		}
	}
	if s.KnowledgeConfig != nil {
		if err := s.KnowledgeConfig.Validate(); err != nil {
			return err
		}
	}
	if s.PhoneTagConfig != nil {
		for _, item := range s.PhoneTagConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SummaryConfig != nil {
		if err := s.SummaryConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig struct {
	// The event configuration.
	EventConfig *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig `json:"EventConfig,omitempty" xml:"EventConfig,omitempty" type:"Struct"`
	// The hang-up configuration.
	HangupConfig *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig `json:"HangupConfig,omitempty" xml:"HangupConfig,omitempty" type:"Struct"`
	// The opening remark.
	//
	// example:
	//
	// Hello, this is ******
	Prologue *string `json:"Prologue,omitempty" xml:"Prologue,omitempty"`
	// The URL of the audio file for the opening remark recording. This parameter has a value only when StartWordType is set to 1.
	//
	// example:
	//
	// /oss-file-key
	RecordingFile *string `json:"RecordingFile,omitempty" xml:"RecordingFile,omitempty"`
	// The type of the opening remark. Valid values:
	//
	// - 0: Text.
	//
	// - 1: Recording.
	//
	// example:
	//
	// 1
	StartWordType *int64 `json:"StartWordType,omitempty" xml:"StartWordType,omitempty"`
	// The agent transfer configuration.
	TransferConfig *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig `json:"TransferConfig,omitempty" xml:"TransferConfig,omitempty" type:"Struct"`
	// The TTS configuration.
	TtsConfig *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig `json:"TtsConfig,omitempty" xml:"TtsConfig,omitempty" type:"Struct"`
	// The ID of the hot word vocabulary.
	//
	// example:
	//
	// afb2c43**********83e6df30551c11f7
	VocabId *string `json:"VocabId,omitempty" xml:"VocabId,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GetEventConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig {
	return s.EventConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GetHangupConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig {
	return s.HangupConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GetPrologue() *string {
	return s.Prologue
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GetRecordingFile() *string {
	return s.RecordingFile
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GetStartWordType() *int64 {
	return s.StartWordType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GetTransferConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	return s.TransferConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GetTtsConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	return s.TtsConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) GetVocabId() *string {
	return s.VocabId
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) SetEventConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	s.EventConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) SetHangupConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	s.HangupConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) SetPrologue(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	s.Prologue = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) SetRecordingFile(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	s.RecordingFile = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) SetStartWordType(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	s.StartWordType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) SetTransferConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	s.TransferConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) SetTtsConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	s.TtsConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) SetVocabId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig {
	s.VocabId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfig) Validate() error {
	if s.EventConfig != nil {
		if err := s.EventConfig.Validate(); err != nil {
			return err
		}
	}
	if s.HangupConfig != nil {
		if err := s.HangupConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TransferConfig != nil {
		if err := s.TransferConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TtsConfig != nil {
		if err := s.TtsConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig struct {
	// Specifies whether to disconnect the call when an intelligent answering service is detected.
	//
	// example:
	//
	// false
	CallAssistantHangup *bool `json:"CallAssistantHangup,omitempty" xml:"CallAssistantHangup,omitempty"`
	// Specifies whether intelligent answering service detection is enabled.
	//
	// example:
	//
	// true
	CallAssistantRecognize *bool `json:"CallAssistantRecognize,omitempty" xml:"CallAssistantRecognize,omitempty"`
	// Specifies whether the first mute event triggers the model.
	//
	// example:
	//
	// true
	MuteActive *bool `json:"MuteActive,omitempty" xml:"MuteActive,omitempty"`
	// The mute duration in seconds. Minimum value: 3. Maximum value: 15.
	//
	// example:
	//
	// 5
	MuteDuration *int64 `json:"MuteDuration,omitempty" xml:"MuteDuration,omitempty"`
	// The number of consecutive mute events that trigger an automatic disconnection. Minimum value: 1. Maximum value: 5.
	//
	// example:
	//
	// 1
	MuteHangupNum *int64 `json:"MuteHangupNum,omitempty" xml:"MuteHangupNum,omitempty"`
	// The maximum call duration in seconds. Minimum value: 600. Maximum value: 3600. The call is automatically disconnected after the timeout.
	//
	// example:
	//
	// 1000
	SessionTimeout *int64 `json:"SessionTimeout,omitempty" xml:"SessionTimeout,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) GetCallAssistantHangup() *bool {
	return s.CallAssistantHangup
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) GetCallAssistantRecognize() *bool {
	return s.CallAssistantRecognize
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) GetMuteActive() *bool {
	return s.MuteActive
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) GetMuteDuration() *int64 {
	return s.MuteDuration
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) GetMuteHangupNum() *int64 {
	return s.MuteHangupNum
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) GetSessionTimeout() *int64 {
	return s.SessionTimeout
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) SetCallAssistantHangup(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig {
	s.CallAssistantHangup = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) SetCallAssistantRecognize(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig {
	s.CallAssistantRecognize = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) SetMuteActive(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig {
	s.MuteActive = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) SetMuteDuration(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig {
	s.MuteDuration = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) SetMuteHangupNum(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig {
	s.MuteHangupNum = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) SetSessionTimeout(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig {
	s.SessionTimeout = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigEventConfig) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig struct {
	// Specifies whether the hang-up can be interrupted and canceled by the user.
	//
	// example:
	//
	// true
	AllowInterrupt *bool `json:"AllowInterrupt,omitempty" xml:"AllowInterrupt,omitempty"`
	// The business judgment rule snippet that can be edited by the customer.
	//
	// example:
	//
	// Hang up directly at an appropriate time
	CustomJudgePrompt *string `json:"CustomJudgePrompt,omitempty" xml:"CustomJudgePrompt,omitempty"`
	// The hang-up judgment mode.
	//
	// example:
	//
	// KEYWORD_ONLY (hangs up immediately upon keyword match) / KEYWORD_WITH_MODEL (keyword match + hang-up model review)
	JudgeMode *string `json:"JudgeMode,omitempty" xml:"JudgeMode,omitempty"`
	// The hang-up keywords.
	Keywords []*string `json:"Keywords,omitempty" xml:"Keywords,omitempty" type:"Repeated"`
	// The timing of the hang-up model judgment.
	//
	// example:
	//
	// IMMEDIATE / WAIT_USER_REPLY
	ModelJudgeTiming *string `json:"ModelJudgeTiming,omitempty" xml:"ModelJudgeTiming,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) GetAllowInterrupt() *bool {
	return s.AllowInterrupt
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) GetCustomJudgePrompt() *string {
	return s.CustomJudgePrompt
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) GetJudgeMode() *string {
	return s.JudgeMode
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) GetKeywords() []*string {
	return s.Keywords
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) GetModelJudgeTiming() *string {
	return s.ModelJudgeTiming
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) SetAllowInterrupt(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig {
	s.AllowInterrupt = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) SetCustomJudgePrompt(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig {
	s.CustomJudgePrompt = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) SetJudgeMode(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig {
	s.JudgeMode = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) SetKeywords(v []*string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig {
	s.Keywords = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) SetModelJudgeTiming(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig {
	s.ModelJudgeTiming = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigHangupConfig) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig struct {
	// The called number.
	//
	// example:
	//
	// 123111122222
	CalledNumber *string `json:"CalledNumber,omitempty" xml:"CalledNumber,omitempty"`
	// The calling number.
	//
	// example:
	//
	// 123111122222
	CallerNumber *string `json:"CallerNumber,omitempty" xml:"CallerNumber,omitempty"`
	// The type of the calling number.
	//
	// example:
	//
	// 48
	CallerNumberType *int64 `json:"CallerNumberType,omitempty" xml:"CallerNumberType,omitempty"`
	// The number of the answering party, such as the user\"s mobile phone number, customer service agent number, or machine number.
	//
	// example:
	//
	// 123111122222
	CallingNumber *string `json:"CallingNumber,omitempty" xml:"CallingNumber,omitempty"`
	// The type of the called number.
	//
	// example:
	//
	// 1
	CallingNumberType *int64 `json:"CallingNumberType,omitempty" xml:"CallingNumberType,omitempty"`
	// The code of the customer route.
	//
	// example:
	//
	// 123
	CustomerRouteCode *string `json:"CustomerRouteCode,omitempty" xml:"CustomerRouteCode,omitempty"`
	// Specifies whether the transfer is enabled.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The supplementary information.
	//
	// example:
	//
	// Additional information for the agent
	ExtraInfo *string `json:"ExtraInfo,omitempty" xml:"ExtraInfo,omitempty"`
	// The prompt for agent transfer failure.
	//
	// example:
	//
	// Failure description
	FailureContent *string `json:"FailureContent,omitempty" xml:"FailureContent,omitempty"`
	// The code of the agent route.
	//
	// example:
	//
	// SEAT_CTI_A_NET
	SeatRouteCode *string `json:"SeatRouteCode,omitempty" xml:"SeatRouteCode,omitempty"`
	// The name of the agent route.
	//
	// example:
	//
	// Human agent
	SeatRouteName *string `json:"SeatRouteName,omitempty" xml:"SeatRouteName,omitempty"`
	// The business ID.
	//
	// example:
	//
	// 123
	TransferBizId *string `json:"TransferBizId,omitempty" xml:"TransferBizId,omitempty"`
	// The prompt for transferring to a human agent.
	//
	// example:
	//
	// Prompt
	TransferContent *string `json:"TransferContent,omitempty" xml:"TransferContent,omitempty"`
	// The type of the agent transfer.
	//
	// example:
	//
	// 73
	TransferType *int64 `json:"TransferType,omitempty" xml:"TransferType,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetCalledNumber() *string {
	return s.CalledNumber
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetCallerNumber() *string {
	return s.CallerNumber
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetCallerNumberType() *int64 {
	return s.CallerNumberType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetCallingNumber() *string {
	return s.CallingNumber
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetCallingNumberType() *int64 {
	return s.CallingNumberType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetCustomerRouteCode() *string {
	return s.CustomerRouteCode
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetEnabled() *bool {
	return s.Enabled
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetExtraInfo() *string {
	return s.ExtraInfo
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetFailureContent() *string {
	return s.FailureContent
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetSeatRouteCode() *string {
	return s.SeatRouteCode
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetSeatRouteName() *string {
	return s.SeatRouteName
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetTransferBizId() *string {
	return s.TransferBizId
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetTransferContent() *string {
	return s.TransferContent
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) GetTransferType() *int64 {
	return s.TransferType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetCalledNumber(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.CalledNumber = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetCallerNumber(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.CallerNumber = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetCallerNumberType(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.CallerNumberType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetCallingNumber(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.CallingNumber = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetCallingNumberType(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.CallingNumberType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetCustomerRouteCode(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.CustomerRouteCode = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetEnabled(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.Enabled = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetExtraInfo(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.ExtraInfo = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetFailureContent(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.FailureContent = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetSeatRouteCode(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.SeatRouteCode = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetSeatRouteName(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.SeatRouteName = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetTransferBizId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.TransferBizId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetTransferContent(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.TransferContent = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) SetTransferType(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig {
	s.TransferType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTransferConfig) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig struct {
	// Specifies whether background audio is enabled.
	//
	// example:
	//
	// true
	BackgroundEnabled *bool `json:"BackgroundEnabled,omitempty" xml:"BackgroundEnabled,omitempty"`
	// The ID of the background audio.
	//
	// example:
	//
	// 17
	BackgroundSound *int64 `json:"BackgroundSound,omitempty" xml:"BackgroundSound,omitempty"`
	// The volume of the background audio. Valid values:
	//
	// - 0: Low.
	//
	// - 1: Medium.
	//
	// - 2: High.
	//
	// example:
	//
	// 1
	BackgroundVolume *int64 `json:"BackgroundVolume,omitempty" xml:"BackgroundVolume,omitempty"`
	// The account of the third-party voice platform.
	//
	// example:
	//
	// 75
	CustomerAccountId *int64 `json:"CustomerAccountId,omitempty" xml:"CustomerAccountId,omitempty"`
	// Specifies whether audio mixing is enabled.
	//
	// example:
	//
	// true
	MixingEnabled *bool `json:"MixingEnabled,omitempty" xml:"MixingEnabled,omitempty"`
	// The ID of the audio mixing template.
	//
	// example:
	//
	// 1
	MixingTemplate *int64 `json:"MixingTemplate,omitempty" xml:"MixingTemplate,omitempty"`
	// The resource ID. This parameter is required only for third-party voices.
	//
	// example:
	//
	// voice-12345
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The speech rate of the TTS playback. Valid values: -200 to 200. Default value: 0.
	//
	// example:
	//
	// 0
	TtsSpeed *int64 `json:"TtsSpeed,omitempty" xml:"TtsSpeed,omitempty"`
	// The voice style.
	//
	// example:
	//
	// longxiaoxia_v2p1
	TtsStyle *string `json:"TtsStyle,omitempty" xml:"TtsStyle,omitempty"`
	// The volume of the TTS playback. Valid values: 0 to 100.
	//
	// example:
	//
	// 88
	TtsVolume *int64 `json:"TtsVolume,omitempty" xml:"TtsVolume,omitempty"`
	// The voice code.
	//
	// example:
	//
	// V123ABC00
	VoiceCode *string `json:"VoiceCode,omitempty" xml:"VoiceCode,omitempty"`
	// The enumeration value of the TTS voice type. Valid values:
	//
	// - `VOICE_TYPE_SYSTEM`: System voice.
	//
	// - `VOICE_TYPE_CLONE`: Cloned voice.
	//
	// - `VOICE_TYPE_DOUBAO`: Doubao voice.
	//
	// - `VOICE_TYPE_MINIMAX`: Minimax voice.
	//
	// - `VOICE_TYPE_OPENTTS`: Open voice.
	//
	// - `VOICE_TYPE_BL_CUSTOM`: Custom premium cloned voice.
	//
	// example:
	//
	// false
	VoiceType *bool `json:"VoiceType,omitempty" xml:"VoiceType,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetBackgroundEnabled() *bool {
	return s.BackgroundEnabled
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetBackgroundSound() *int64 {
	return s.BackgroundSound
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetBackgroundVolume() *int64 {
	return s.BackgroundVolume
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetCustomerAccountId() *int64 {
	return s.CustomerAccountId
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetMixingEnabled() *bool {
	return s.MixingEnabled
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetMixingTemplate() *int64 {
	return s.MixingTemplate
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetResourceId() *string {
	return s.ResourceId
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetTtsSpeed() *int64 {
	return s.TtsSpeed
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetTtsStyle() *string {
	return s.TtsStyle
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetTtsVolume() *int64 {
	return s.TtsVolume
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetVoiceCode() *string {
	return s.VoiceCode
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) GetVoiceType() *bool {
	return s.VoiceType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetBackgroundEnabled(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.BackgroundEnabled = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetBackgroundSound(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.BackgroundSound = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetBackgroundVolume(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.BackgroundVolume = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetCustomerAccountId(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.CustomerAccountId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetMixingEnabled(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.MixingEnabled = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetMixingTemplate(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.MixingTemplate = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetResourceId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.ResourceId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetTtsSpeed(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.TtsSpeed = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetTtsStyle(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.TtsStyle = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetTtsVolume(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.TtsVolume = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetVoiceCode(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.VoiceCode = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) SetVoiceType(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig {
	s.VoiceType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentCallConfigTtsConfig) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig struct {
	// Specifies whether AI-assisted building is used.
	//
	// example:
	//
	// false
	AiGenerate *bool `json:"AiGenerate,omitempty" xml:"AiGenerate,omitempty"`
	// The basic task configuration.
	//
	// example:
	//
	// Conduct product marketing and introduce advantages and features
	BasicTaskDescription *string `json:"BasicTaskDescription,omitempty" xml:"BasicTaskDescription,omitempty"`
	// The business scenario.
	//
	// example:
	//
	// 1
	BusinessType *int64 `json:"BusinessType,omitempty" xml:"BusinessType,omitempty"`
	// The core objective.
	//
	// example:
	//
	// Sales lead conversion
	CoreTarget *string `json:"CoreTarget,omitempty" xml:"CoreTarget,omitempty"`
	// The system role.
	//
	// example:
	//
	// Sales
	SysRole *string `json:"SysRole,omitempty" xml:"SysRole,omitempty"`
	// The user role.
	//
	// example:
	//
	// Potential customer
	UserRole *string `json:"UserRole,omitempty" xml:"UserRole,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) GetAiGenerate() *bool {
	return s.AiGenerate
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) GetBasicTaskDescription() *string {
	return s.BasicTaskDescription
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) GetBusinessType() *int64 {
	return s.BusinessType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) GetCoreTarget() *string {
	return s.CoreTarget
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) GetSysRole() *string {
	return s.SysRole
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) GetUserRole() *string {
	return s.UserRole
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) SetAiGenerate(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig {
	s.AiGenerate = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) SetBasicTaskDescription(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig {
	s.BasicTaskDescription = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) SetBusinessType(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig {
	s.BusinessType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) SetCoreTarget(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig {
	s.CoreTarget = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) SetSysRole(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig {
	s.SysRole = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) SetUserRole(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig {
	s.UserRole = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataAgentDemandConfig) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig struct {
	// The knowledge base collection.
	KnowledgeIds []*QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds `json:"KnowledgeIds,omitempty" xml:"KnowledgeIds,omitempty" type:"Repeated"`
	// The RAG configuration.
	RagConfig *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig `json:"RagConfig,omitempty" xml:"RagConfig,omitempty" type:"Struct"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig) GetKnowledgeIds() []*QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds {
	return s.KnowledgeIds
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig) GetRagConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig {
	return s.RagConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig) SetKnowledgeIds(v []*QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds) *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig {
	s.KnowledgeIds = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig) SetRagConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig) *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig {
	s.RagConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfig) Validate() error {
	if s.KnowledgeIds != nil {
		for _, item := range s.KnowledgeIds {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RagConfig != nil {
		if err := s.RagConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds struct {
	// The ID of the knowledge base.
	//
	// example:
	//
	// 68
	KnowledgeId *int64 `json:"KnowledgeId,omitempty" xml:"KnowledgeId,omitempty"`
	// The name of the knowledge base.
	//
	// example:
	//
	// Product knowledge base
	KnowledgeName *string `json:"KnowledgeName,omitempty" xml:"KnowledgeName,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds) GetKnowledgeId() *int64 {
	return s.KnowledgeId
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds) GetKnowledgeName() *string {
	return s.KnowledgeName
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds) SetKnowledgeId(v int64) *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds {
	s.KnowledgeId = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds) SetKnowledgeName(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds {
	s.KnowledgeName = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigKnowledgeIds) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig struct {
	// The description of RAG retrieval.
	//
	// example:
	//
	// Knowledge base retrieval
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether RAG retrieval is enabled.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig) GetDescription() *string {
	return s.Description
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig) GetEnabled() *bool {
	return s.Enabled
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig) SetDescription(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig {
	s.Description = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig) SetEnabled(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig {
	s.Enabled = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataKnowledgeConfigRagConfig) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig struct {
	// The ID of the call variable.
	//
	// example:
	//
	// 123
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The available values for the call variable tag.
	PhoneTagEnum []*QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum `json:"PhoneTagEnum,omitempty" xml:"PhoneTagEnum,omitempty" type:"Repeated"`
	// The key name of the call variable.
	//
	// example:
	//
	// gender
	PhoneTagKey *string `json:"PhoneTagKey,omitempty" xml:"PhoneTagKey,omitempty"`
	// The description of the call variable.
	//
	// example:
	//
	// User gender
	PhoneTagName *string `json:"PhoneTagName,omitempty" xml:"PhoneTagName,omitempty"`
	// Specifies whether the call variable is required.
	//
	// example:
	//
	// false
	PhoneTagRequired *bool `json:"PhoneTagRequired,omitempty" xml:"PhoneTagRequired,omitempty"`
	// The source of the call variable.
	//
	// example:
	//
	// MANUAL_CREATE
	PhoneTagSource *string `json:"PhoneTagSource,omitempty" xml:"PhoneTagSource,omitempty"`
	// The type of the call variable. Valid values: TEXT: text type, ENUM: enumerable type.
	//
	// example:
	//
	// ENUM
	PhoneTagType *string `json:"PhoneTagType,omitempty" xml:"PhoneTagType,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) GetId() *string {
	return s.Id
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) GetPhoneTagEnum() []*QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum {
	return s.PhoneTagEnum
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) GetPhoneTagKey() *string {
	return s.PhoneTagKey
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) GetPhoneTagName() *string {
	return s.PhoneTagName
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) GetPhoneTagRequired() *bool {
	return s.PhoneTagRequired
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) GetPhoneTagSource() *string {
	return s.PhoneTagSource
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) GetPhoneTagType() *string {
	return s.PhoneTagType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) SetId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig {
	s.Id = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) SetPhoneTagEnum(v []*QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig {
	s.PhoneTagEnum = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) SetPhoneTagKey(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig {
	s.PhoneTagKey = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) SetPhoneTagName(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig {
	s.PhoneTagName = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) SetPhoneTagRequired(v bool) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig {
	s.PhoneTagRequired = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) SetPhoneTagSource(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig {
	s.PhoneTagSource = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) SetPhoneTagType(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig {
	s.PhoneTagType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfig) Validate() error {
	if s.PhoneTagEnum != nil {
		for _, item := range s.PhoneTagEnum {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum struct {
	// The description.
	//
	// example:
	//
	// gender
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the tag.
	//
	// example:
	//
	// 123
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The tag value.
	//
	// example:
	//
	// male
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) GetDescription() *string {
	return s.Description
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) GetId() *string {
	return s.Id
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) GetValue() *string {
	return s.Value
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) SetDescription(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum {
	s.Description = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) SetId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum {
	s.Id = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) SetValue(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum {
	s.Value = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataPhoneTagConfigPhoneTagEnum) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig struct {
	// The call result tag mapping configuration.
	CallResultTagConfig *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig `json:"CallResultTagConfig,omitempty" xml:"CallResultTagConfig,omitempty" type:"Struct"`
	// The main intent.
	MainPurpose *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose `json:"MainPurpose,omitempty" xml:"MainPurpose,omitempty" type:"Struct"`
	// The output tag configuration.
	OutputTagConfig []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig `json:"OutputTagConfig,omitempty" xml:"OutputTagConfig,omitempty" type:"Repeated"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) GetCallResultTagConfig() *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig {
	return s.CallResultTagConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) GetMainPurpose() *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose {
	return s.MainPurpose
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) GetOutputTagConfig() []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig {
	return s.OutputTagConfig
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) SetCallResultTagConfig(v *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig {
	s.CallResultTagConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) SetMainPurpose(v *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig {
	s.MainPurpose = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) SetOutputTagConfig(v []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig {
	s.OutputTagConfig = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfig) Validate() error {
	if s.CallResultTagConfig != nil {
		if err := s.CallResultTagConfig.Validate(); err != nil {
			return err
		}
	}
	if s.MainPurpose != nil {
		if err := s.MainPurpose.Validate(); err != nil {
			return err
		}
	}
	if s.OutputTagConfig != nil {
		for _, item := range s.OutputTagConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig struct {
	// The default fallback tag information.
	DefaultTag *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag `json:"DefaultTag,omitempty" xml:"DefaultTag,omitempty" type:"Struct"`
	// The mapping between call results and tags.
	MappingTag map[string]*string `json:"MappingTag,omitempty" xml:"MappingTag,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig) GetDefaultTag() *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag {
	return s.DefaultTag
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig) GetMappingTag() map[string]*string {
	return s.MappingTag
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig) SetDefaultTag(v *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig {
	s.DefaultTag = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig) SetMappingTag(v map[string]*string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig {
	s.MappingTag = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfig) Validate() error {
	if s.DefaultTag != nil {
		if err := s.DefaultTag.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag struct {
	// The description.
	//
	// example:
	//
	// Tag description
	Desc *string `json:"Desc,omitempty" xml:"Desc,omitempty"`
	// The tag.
	//
	// example:
	//
	// Tag 1
	Tag *string `json:"Tag,omitempty" xml:"Tag,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag) GetDesc() *string {
	return s.Desc
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag) GetTag() *string {
	return s.Tag
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag) SetDesc(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag {
	s.Desc = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag) SetTag(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag {
	s.Tag = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigCallResultTagConfigDefaultTag) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose struct {
	// The ID of the main intent.
	//
	// example:
	//
	// 123
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The description of the main intent.
	//
	// example:
	//
	// Description of the main intent
	MainPurposeDescription *string `json:"MainPurposeDescription,omitempty" xml:"MainPurposeDescription,omitempty"`
	// The valid values for the main intent.
	MainPurposeEnum []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum `json:"MainPurposeEnum,omitempty" xml:"MainPurposeEnum,omitempty" type:"Repeated"`
	// The name of the main intent.
	//
	// example:
	//
	// Customer inquiry handling
	MainPurposeName *string `json:"MainPurposeName,omitempty" xml:"MainPurposeName,omitempty"`
	// The value type of the main intent. Valid values: TEXT: text type, ENUM: enumerable type.
	//
	// example:
	//
	// ENUM
	MainPurposeType *string `json:"MainPurposeType,omitempty" xml:"MainPurposeType,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) GetId() *string {
	return s.Id
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) GetMainPurposeDescription() *string {
	return s.MainPurposeDescription
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) GetMainPurposeEnum() []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum {
	return s.MainPurposeEnum
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) GetMainPurposeName() *string {
	return s.MainPurposeName
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) GetMainPurposeType() *string {
	return s.MainPurposeType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) SetId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose {
	s.Id = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) SetMainPurposeDescription(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose {
	s.MainPurposeDescription = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) SetMainPurposeEnum(v []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose {
	s.MainPurposeEnum = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) SetMainPurposeName(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose {
	s.MainPurposeName = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) SetMainPurposeType(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose {
	s.MainPurposeType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurpose) Validate() error {
	if s.MainPurposeEnum != nil {
		for _, item := range s.MainPurposeEnum {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum struct {
	// The description of the valid value.
	//
	// example:
	//
	// Description of the tag value
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The unique ID of the tag.
	//
	// example:
	//
	// tag_12345
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The valid value.
	//
	// example:
	//
	// Tag value example
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) GetDescription() *string {
	return s.Description
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) GetId() *string {
	return s.Id
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) GetValue() *string {
	return s.Value
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) SetDescription(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum {
	s.Description = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) SetId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum {
	s.Id = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) SetValue(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum {
	s.Value = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigMainPurposeMainPurposeEnum) Validate() error {
	return dara.Validate(s)
}

type QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig struct {
	// The ID of the output tag.
	//
	// example:
	//
	// 123
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The description of the output tag.
	//
	// example:
	//
	// User willingness to purchase the product
	OutputTagDescription *string `json:"OutputTagDescription,omitempty" xml:"OutputTagDescription,omitempty"`
	// The available options for the output tag.
	OutputTagEnum []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum `json:"OutputTagEnum,omitempty" xml:"OutputTagEnum,omitempty" type:"Repeated"`
	// The name of the output tag.
	//
	// example:
	//
	// Purchase willingness
	OutputTagName *string `json:"OutputTagName,omitempty" xml:"OutputTagName,omitempty"`
	// The value type of the output tag. Valid values: TEXT: text type, ENUM: enumerable type.
	//
	// example:
	//
	// ENUM
	OutputTagType *string `json:"OutputTagType,omitempty" xml:"OutputTagType,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) GetId() *string {
	return s.Id
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) GetOutputTagDescription() *string {
	return s.OutputTagDescription
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) GetOutputTagEnum() []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum {
	return s.OutputTagEnum
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) GetOutputTagName() *string {
	return s.OutputTagName
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) GetOutputTagType() *string {
	return s.OutputTagType
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) SetId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig {
	s.Id = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) SetOutputTagDescription(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig {
	s.OutputTagDescription = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) SetOutputTagEnum(v []*QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig {
	s.OutputTagEnum = v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) SetOutputTagName(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig {
	s.OutputTagName = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) SetOutputTagType(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig {
	s.OutputTagType = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfig) Validate() error {
	if s.OutputTagEnum != nil {
		for _, item := range s.OutputTagEnum {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum struct {
	// The description of the tag.
	//
	// example:
	//
	// The user has a high willingness to purchase
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the tag.
	//
	// example:
	//
	// 10
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The enumeration value of the tag.
	//
	// example:
	//
	// High willingness
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) String() string {
	return dara.Prettify(s)
}

func (s QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) GoString() string {
	return s.String()
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) GetDescription() *string {
	return s.Description
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) GetId() *string {
	return s.Id
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) GetValue() *string {
	return s.Value
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) SetDescription(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum {
	s.Description = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) SetId(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum {
	s.Id = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) SetValue(v string) *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum {
	s.Value = &v
	return s
}

func (s *QueryAiVoiceAgentDetailNewResponseBodyDataSummaryConfigOutputTagConfigOutputTagEnum) Validate() error {
	return dara.Validate(s)
}
