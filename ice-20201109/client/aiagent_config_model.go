// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAIAgentConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAmbientSoundConfig(v *AIAgentConfigAmbientSoundConfig) *AIAgentConfig
	GetAmbientSoundConfig() *AIAgentConfigAmbientSoundConfig
	SetAsrConfig(v *AIAgentConfigAsrConfig) *AIAgentConfig
	GetAsrConfig() *AIAgentConfigAsrConfig
	SetAutoSpeechConfig(v *AIAgentConfigAutoSpeechConfig) *AIAgentConfig
	GetAutoSpeechConfig() *AIAgentConfigAutoSpeechConfig
	SetAvatarConfig(v *AIAgentConfigAvatarConfig) *AIAgentConfig
	GetAvatarConfig() *AIAgentConfigAvatarConfig
	SetAvatarUrl(v string) *AIAgentConfig
	GetAvatarUrl() *string
	SetAvatarUrlType(v string) *AIAgentConfig
	GetAvatarUrlType() *string
	SetBackChannelingConfig(v []*AIAgentConfigBackChannelingConfig) *AIAgentConfig
	GetBackChannelingConfig() []*AIAgentConfigBackChannelingConfig
	SetBackChannelingConfigs(v []*AIAgentConfigBackChannelingConfigs) *AIAgentConfig
	GetBackChannelingConfigs() []*AIAgentConfigBackChannelingConfigs
	SetEnableIntelligentSegment(v bool) *AIAgentConfig
	GetEnableIntelligentSegment() *bool
	SetEnablePushToTalk(v bool) *AIAgentConfig
	GetEnablePushToTalk() *bool
	SetExperimentalConfig(v string) *AIAgentConfig
	GetExperimentalConfig() *string
	SetGracefulShutdown(v bool) *AIAgentConfig
	GetGracefulShutdown() *bool
	SetGreeting(v string) *AIAgentConfig
	GetGreeting() *string
	SetInterruptConfig(v *AIAgentConfigInterruptConfig) *AIAgentConfig
	GetInterruptConfig() *AIAgentConfigInterruptConfig
	SetLlmConfig(v *AIAgentConfigLlmConfig) *AIAgentConfig
	GetLlmConfig() *AIAgentConfigLlmConfig
	SetMaxIdleTime(v int32) *AIAgentConfig
	GetMaxIdleTime() *int32
	SetTransferCallConfig(v *AIAgentConfigTransferCallConfig) *AIAgentConfig
	GetTransferCallConfig() *AIAgentConfigTransferCallConfig
	SetTtsConfig(v *AIAgentConfigTtsConfig) *AIAgentConfig
	GetTtsConfig() *AIAgentConfigTtsConfig
	SetTurnDetectionConfig(v *AIAgentConfigTurnDetectionConfig) *AIAgentConfig
	GetTurnDetectionConfig() *AIAgentConfigTurnDetectionConfig
	SetUserOfflineTimeout(v int32) *AIAgentConfig
	GetUserOfflineTimeout() *int32
	SetUserOnlineTimeout(v int32) *AIAgentConfig
	GetUserOnlineTimeout() *int32
	SetVcrConfig(v *AIAgentConfigVcrConfig) *AIAgentConfig
	GetVcrConfig() *AIAgentConfigVcrConfig
	SetVoiceprintConfig(v *AIAgentConfigVoiceprintConfig) *AIAgentConfig
	GetVoiceprintConfig() *AIAgentConfigVoiceprintConfig
	SetVolume(v int64) *AIAgentConfig
	GetVolume() *int64
	SetWakeUpQuery(v string) *AIAgentConfig
	GetWakeUpQuery() *string
	SetWorkflowOverrideParams(v string) *AIAgentConfig
	GetWorkflowOverrideParams() *string
}

type AIAgentConfig struct {
	// The ambient sound configuration for calls.
	AmbientSoundConfig *AIAgentConfigAmbientSoundConfig `json:"AmbientSoundConfig,omitempty" xml:"AmbientSoundConfig,omitempty" type:"Struct"`
	// The automatic speech recognition (ASR) configuration.
	AsrConfig *AIAgentConfigAsrConfig `json:"AsrConfig,omitempty" xml:"AsrConfig,omitempty" type:"Struct"`
	// The automatic speech configuration module for the agent, including LLM wait prompts and user idle inquiries.
	AutoSpeechConfig *AIAgentConfigAutoSpeechConfig `json:"AutoSpeechConfig,omitempty" xml:"AutoSpeechConfig,omitempty" type:"Struct"`
	// The digital human configuration. This configuration takes effect only when the workflow contains a digital human node.
	AvatarConfig *AIAgentConfigAvatarConfig `json:"AvatarConfig,omitempty" xml:"AvatarConfig,omitempty" type:"Struct"`
	// The avatar URL of the agent for voice calls. Default value: none.
	//
	// example:
	//
	// http://example.com/a.jpg
	AvatarUrl *string `json:"AvatarUrl,omitempty" xml:"AvatarUrl,omitempty"`
	// The type of the agent avatar URL. Default value: none.
	//
	// example:
	//
	// USER
	AvatarUrlType *string `json:"AvatarUrlType,omitempty" xml:"AvatarUrlType,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Use BackChannelingConfigs instead.
	BackChannelingConfig []*AIAgentConfigBackChannelingConfig `json:"BackChannelingConfig,omitempty" xml:"BackChannelingConfig,omitempty" type:"Repeated"`
	// The backchanneling feature configuration module. When enabled, the system randomly broadcasts short backchanneling phrases at specific trigger points.
	BackChannelingConfigs []*AIAgentConfigBackChannelingConfigs `json:"BackChannelingConfigs,omitempty" xml:"BackChannelingConfigs,omitempty" type:"Repeated"`
	// Specifies whether to enable intelligent segmentation. When enabled, the segmented sentences spoken by the user are intelligently merged into a single sentence. Default value: true.
	//
	// example:
	//
	// true
	EnableIntelligentSegment *bool `json:"EnableIntelligentSegment,omitempty" xml:"EnableIntelligentSegment,omitempty"`
	// Specifies whether to enable the push-to-talk mode. Default value: false.
	//
	// example:
	//
	// false
	EnablePushToTalk *bool `json:"EnablePushToTalk,omitempty" xml:"EnablePushToTalk,omitempty"`
	// The experimental feature parameters. Contact technical support for assistance.
	//
	// example:
	//
	// ""
	ExperimentalConfig *string `json:"ExperimentalConfig,omitempty" xml:"ExperimentalConfig,omitempty"`
	// Specifies whether to enable graceful shutdown. Default value: false.
	//
	// Graceful shutdown: When the agent is stopped, it finishes speaking the current sentence before stopping. The maximum speaking time is 10 seconds.
	//
	// example:
	//
	// false
	GracefulShutdown *bool `json:"GracefulShutdown,omitempty" xml:"GracefulShutdown,omitempty"`
	// The greeting message. Changes take effect in the next session. Default value: none.
	//
	// example:
	//
	// hello
	Greeting *string `json:"Greeting,omitempty" xml:"Greeting,omitempty"`
	// The voice interruption policy configuration.
	InterruptConfig *AIAgentConfigInterruptConfig `json:"InterruptConfig,omitempty" xml:"InterruptConfig,omitempty" type:"Struct"`
	// The large language model (LLM) configuration.
	LlmConfig *AIAgentConfigLlmConfig `json:"LlmConfig,omitempty" xml:"LlmConfig,omitempty" type:"Struct"`
	// The maximum idle time without interaction with the agent. The agent goes offline when this time expires. Unit: seconds. Default value: 600.
	//
	// example:
	//
	// 600
	MaxIdleTime *int32 `json:"MaxIdleTime,omitempty" xml:"MaxIdleTime,omitempty"`
	// The RTC call transfer configuration. When you call ForwardAIAgentCall to transfer an RTC call (CallMode=0) to a regular phone number, this configuration specifies the route and caller number. Transfer is available only if CallerNumber is configured. If CallerNumber is not configured, calling the transfer API returns a 400 error. This configuration is read only once when the instance starts. Modifications during a call do not take effect. This configuration does not apply to inbound or outbound call transfers. Use InboundCallConfig and OutboundCallConfig for inbound and outbound calls.
	TransferCallConfig *AIAgentConfigTransferCallConfig `json:"TransferCallConfig,omitempty" xml:"TransferCallConfig,omitempty" type:"Struct"`
	// The speech synthesis configuration.
	TtsConfig *AIAgentConfigTtsConfig `json:"TtsConfig,omitempty" xml:"TtsConfig,omitempty" type:"Struct"`
	// The conversation turn detection configuration.
	TurnDetectionConfig *AIAgentConfigTurnDetectionConfig `json:"TurnDetectionConfig,omitempty" xml:"TurnDetectionConfig,omitempty" type:"Struct"`
	// The timeout period for the agent to close the task after the user leaves the session. Unit: seconds. Default value: 5.
	//
	// example:
	//
	// 5
	UserOfflineTimeout *int32 `json:"UserOfflineTimeout,omitempty" xml:"UserOfflineTimeout,omitempty"`
	// The timeout period for the agent to close the task if the user does not join the session. Unit: seconds. Default value: 60.
	//
	// example:
	//
	// 60
	UserOnlineTimeout *int32 `json:"UserOnlineTimeout,omitempty" xml:"UserOnlineTimeout,omitempty"`
	// The video content recognition configuration. It supports callbacks to the client for content recognized by algorithms in the video.
	VcrConfig *AIAgentConfigVcrConfig `json:"VcrConfig,omitempty" xml:"VcrConfig,omitempty" type:"Struct"`
	// The voiceprint configuration.
	VoiceprintConfig *AIAgentConfigVoiceprintConfig `json:"VoiceprintConfig,omitempty" xml:"VoiceprintConfig,omitempty" type:"Struct"`
	// The volume of the agent\"s voice.
	//
	// - If left empty: The adaptive volume mode recommended by Alibaba Cloud is used by default.
	//
	// - If specified: The valid range is 0 to 400. The output volume equals the voice output volume in the workflow multiplied by volume/100. Examples:
	//
	// 1. If volume is set to 0, the output volume is 0.
	//
	// 2. If volume is set to 100, the output volume is the original volume.
	//
	// 3. If volume is set to 200, the output volume is twice the original volume.
	//
	// example:
	//
	// 100
	Volume *int64 `json:"Volume,omitempty" xml:"Volume,omitempty"`
	// The instruction from the user before the call starts. The agent responds to this instruction immediately after the call starts.
	//
	// example:
	//
	// How’s the weather today?
	WakeUpQuery *string `json:"WakeUpQuery,omitempty" xml:"WakeUpQuery,omitempty"`
	// The workflow override parameters. Default value: none.
	//
	// example:
	//
	// {}
	WorkflowOverrideParams *string `json:"WorkflowOverrideParams,omitempty" xml:"WorkflowOverrideParams,omitempty"`
}

func (s AIAgentConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfig) GetAmbientSoundConfig() *AIAgentConfigAmbientSoundConfig {
	return s.AmbientSoundConfig
}

func (s *AIAgentConfig) GetAsrConfig() *AIAgentConfigAsrConfig {
	return s.AsrConfig
}

func (s *AIAgentConfig) GetAutoSpeechConfig() *AIAgentConfigAutoSpeechConfig {
	return s.AutoSpeechConfig
}

func (s *AIAgentConfig) GetAvatarConfig() *AIAgentConfigAvatarConfig {
	return s.AvatarConfig
}

func (s *AIAgentConfig) GetAvatarUrl() *string {
	return s.AvatarUrl
}

func (s *AIAgentConfig) GetAvatarUrlType() *string {
	return s.AvatarUrlType
}

func (s *AIAgentConfig) GetBackChannelingConfig() []*AIAgentConfigBackChannelingConfig {
	return s.BackChannelingConfig
}

func (s *AIAgentConfig) GetBackChannelingConfigs() []*AIAgentConfigBackChannelingConfigs {
	return s.BackChannelingConfigs
}

func (s *AIAgentConfig) GetEnableIntelligentSegment() *bool {
	return s.EnableIntelligentSegment
}

func (s *AIAgentConfig) GetEnablePushToTalk() *bool {
	return s.EnablePushToTalk
}

func (s *AIAgentConfig) GetExperimentalConfig() *string {
	return s.ExperimentalConfig
}

func (s *AIAgentConfig) GetGracefulShutdown() *bool {
	return s.GracefulShutdown
}

func (s *AIAgentConfig) GetGreeting() *string {
	return s.Greeting
}

func (s *AIAgentConfig) GetInterruptConfig() *AIAgentConfigInterruptConfig {
	return s.InterruptConfig
}

func (s *AIAgentConfig) GetLlmConfig() *AIAgentConfigLlmConfig {
	return s.LlmConfig
}

func (s *AIAgentConfig) GetMaxIdleTime() *int32 {
	return s.MaxIdleTime
}

func (s *AIAgentConfig) GetTransferCallConfig() *AIAgentConfigTransferCallConfig {
	return s.TransferCallConfig
}

func (s *AIAgentConfig) GetTtsConfig() *AIAgentConfigTtsConfig {
	return s.TtsConfig
}

func (s *AIAgentConfig) GetTurnDetectionConfig() *AIAgentConfigTurnDetectionConfig {
	return s.TurnDetectionConfig
}

func (s *AIAgentConfig) GetUserOfflineTimeout() *int32 {
	return s.UserOfflineTimeout
}

func (s *AIAgentConfig) GetUserOnlineTimeout() *int32 {
	return s.UserOnlineTimeout
}

func (s *AIAgentConfig) GetVcrConfig() *AIAgentConfigVcrConfig {
	return s.VcrConfig
}

func (s *AIAgentConfig) GetVoiceprintConfig() *AIAgentConfigVoiceprintConfig {
	return s.VoiceprintConfig
}

func (s *AIAgentConfig) GetVolume() *int64 {
	return s.Volume
}

func (s *AIAgentConfig) GetWakeUpQuery() *string {
	return s.WakeUpQuery
}

func (s *AIAgentConfig) GetWorkflowOverrideParams() *string {
	return s.WorkflowOverrideParams
}

func (s *AIAgentConfig) SetAmbientSoundConfig(v *AIAgentConfigAmbientSoundConfig) *AIAgentConfig {
	s.AmbientSoundConfig = v
	return s
}

func (s *AIAgentConfig) SetAsrConfig(v *AIAgentConfigAsrConfig) *AIAgentConfig {
	s.AsrConfig = v
	return s
}

func (s *AIAgentConfig) SetAutoSpeechConfig(v *AIAgentConfigAutoSpeechConfig) *AIAgentConfig {
	s.AutoSpeechConfig = v
	return s
}

func (s *AIAgentConfig) SetAvatarConfig(v *AIAgentConfigAvatarConfig) *AIAgentConfig {
	s.AvatarConfig = v
	return s
}

func (s *AIAgentConfig) SetAvatarUrl(v string) *AIAgentConfig {
	s.AvatarUrl = &v
	return s
}

func (s *AIAgentConfig) SetAvatarUrlType(v string) *AIAgentConfig {
	s.AvatarUrlType = &v
	return s
}

func (s *AIAgentConfig) SetBackChannelingConfig(v []*AIAgentConfigBackChannelingConfig) *AIAgentConfig {
	s.BackChannelingConfig = v
	return s
}

func (s *AIAgentConfig) SetBackChannelingConfigs(v []*AIAgentConfigBackChannelingConfigs) *AIAgentConfig {
	s.BackChannelingConfigs = v
	return s
}

func (s *AIAgentConfig) SetEnableIntelligentSegment(v bool) *AIAgentConfig {
	s.EnableIntelligentSegment = &v
	return s
}

func (s *AIAgentConfig) SetEnablePushToTalk(v bool) *AIAgentConfig {
	s.EnablePushToTalk = &v
	return s
}

func (s *AIAgentConfig) SetExperimentalConfig(v string) *AIAgentConfig {
	s.ExperimentalConfig = &v
	return s
}

func (s *AIAgentConfig) SetGracefulShutdown(v bool) *AIAgentConfig {
	s.GracefulShutdown = &v
	return s
}

func (s *AIAgentConfig) SetGreeting(v string) *AIAgentConfig {
	s.Greeting = &v
	return s
}

func (s *AIAgentConfig) SetInterruptConfig(v *AIAgentConfigInterruptConfig) *AIAgentConfig {
	s.InterruptConfig = v
	return s
}

func (s *AIAgentConfig) SetLlmConfig(v *AIAgentConfigLlmConfig) *AIAgentConfig {
	s.LlmConfig = v
	return s
}

func (s *AIAgentConfig) SetMaxIdleTime(v int32) *AIAgentConfig {
	s.MaxIdleTime = &v
	return s
}

func (s *AIAgentConfig) SetTransferCallConfig(v *AIAgentConfigTransferCallConfig) *AIAgentConfig {
	s.TransferCallConfig = v
	return s
}

func (s *AIAgentConfig) SetTtsConfig(v *AIAgentConfigTtsConfig) *AIAgentConfig {
	s.TtsConfig = v
	return s
}

func (s *AIAgentConfig) SetTurnDetectionConfig(v *AIAgentConfigTurnDetectionConfig) *AIAgentConfig {
	s.TurnDetectionConfig = v
	return s
}

func (s *AIAgentConfig) SetUserOfflineTimeout(v int32) *AIAgentConfig {
	s.UserOfflineTimeout = &v
	return s
}

func (s *AIAgentConfig) SetUserOnlineTimeout(v int32) *AIAgentConfig {
	s.UserOnlineTimeout = &v
	return s
}

func (s *AIAgentConfig) SetVcrConfig(v *AIAgentConfigVcrConfig) *AIAgentConfig {
	s.VcrConfig = v
	return s
}

func (s *AIAgentConfig) SetVoiceprintConfig(v *AIAgentConfigVoiceprintConfig) *AIAgentConfig {
	s.VoiceprintConfig = v
	return s
}

func (s *AIAgentConfig) SetVolume(v int64) *AIAgentConfig {
	s.Volume = &v
	return s
}

func (s *AIAgentConfig) SetWakeUpQuery(v string) *AIAgentConfig {
	s.WakeUpQuery = &v
	return s
}

func (s *AIAgentConfig) SetWorkflowOverrideParams(v string) *AIAgentConfig {
	s.WorkflowOverrideParams = &v
	return s
}

func (s *AIAgentConfig) Validate() error {
	if s.AmbientSoundConfig != nil {
		if err := s.AmbientSoundConfig.Validate(); err != nil {
			return err
		}
	}
	if s.AsrConfig != nil {
		if err := s.AsrConfig.Validate(); err != nil {
			return err
		}
	}
	if s.AutoSpeechConfig != nil {
		if err := s.AutoSpeechConfig.Validate(); err != nil {
			return err
		}
	}
	if s.AvatarConfig != nil {
		if err := s.AvatarConfig.Validate(); err != nil {
			return err
		}
	}
	if s.BackChannelingConfig != nil {
		for _, item := range s.BackChannelingConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.BackChannelingConfigs != nil {
		for _, item := range s.BackChannelingConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.InterruptConfig != nil {
		if err := s.InterruptConfig.Validate(); err != nil {
			return err
		}
	}
	if s.LlmConfig != nil {
		if err := s.LlmConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TransferCallConfig != nil {
		if err := s.TransferCallConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TtsConfig != nil {
		if err := s.TtsConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TurnDetectionConfig != nil {
		if err := s.TurnDetectionConfig.Validate(); err != nil {
			return err
		}
	}
	if s.VcrConfig != nil {
		if err := s.VcrConfig.Validate(); err != nil {
			return err
		}
	}
	if s.VoiceprintConfig != nil {
		if err := s.VoiceprintConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AIAgentConfigAmbientSoundConfig struct {
	// The ID of the ambient sound resource. You can obtain this ID from the advanced settings of the agent configuration in the console.
	//
	// example:
	//
	// f67901c595834************
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The volume of the background sound during the call. Valid values: 0 to 100. A value of 0 indicates that the background sound is disabled.
	//
	// example:
	//
	// 50
	Volume *int32 `json:"Volume,omitempty" xml:"Volume,omitempty"`
}

func (s AIAgentConfigAmbientSoundConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigAmbientSoundConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigAmbientSoundConfig) GetResourceId() *string {
	return s.ResourceId
}

func (s *AIAgentConfigAmbientSoundConfig) GetVolume() *int32 {
	return s.Volume
}

func (s *AIAgentConfigAmbientSoundConfig) SetResourceId(v string) *AIAgentConfigAmbientSoundConfig {
	s.ResourceId = &v
	return s
}

func (s *AIAgentConfigAmbientSoundConfig) SetVolume(v int32) *AIAgentConfigAmbientSoundConfig {
	s.Volume = &v
	return s
}

func (s *AIAgentConfigAmbientSoundConfig) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigAsrConfig struct {
	// The ASR context enhancement.
	//
	// example:
	//
	// [{"role":"user","content":[{"type":"input_text","text":"Alibaba Cloud, Qwen, Qwen-Audio"}]},{"role":"assistant","content":[{"type":"text","text":"Okay, I will incorporate these terms into our conversation."}]}]
	AsrContext *string `json:"AsrContext,omitempty" xml:"AsrContext,omitempty"`
	// The content source for automatically updating the ASR contextual content when the instance starts. Supported models include Qwen-Audio-ASR-Streaming 3.0 and 3.1. The actual model support is determined by the DPI engine. The value is determined when the instance starts, and updating the agent does not change the running instances. The value is case-sensitive and uses the English period as the separator. Valid values:
	//
	// 	- "": Performs a shutdown of automatic dynamic updates and retains only the original fixed contextual logic.
	//
	// 	- "user": Uses the final recognized content of the user from the previous turn as the dynamic contextual source.
	//
	// 	- "LLM": Uses the model reply content from the previous turn as the dynamic contextual source.
	//
	// 	- "user.LLM": Uses both the recognized content of the user and the model reply content from the previous turn as the dynamic contextual source.
	//
	// example:
	//
	// user
	AsrDynamicContext *string `json:"AsrDynamicContext,omitempty" xml:"AsrDynamicContext,omitempty"`
	// The ASR hot word list. The list supports a maximum of 128 hot words.
	AsrHotWords []*string `json:"AsrHotWords,omitempty" xml:"AsrHotWords,omitempty" type:"Repeated"`
	// The ASR language ID. Valid values:
	//
	// - zh_mandarin: Chinese.
	//
	// - en: English.
	//
	// - zh_en: Mixed Chinese and English.
	//
	// - es: Spanish.
	//
	// - jp: Japanese.
	//
	// example:
	//
	// zh_mandarin
	AsrLanguageId *string `json:"AsrLanguageId,omitempty" xml:"AsrLanguageId,omitempty"`
	// The silence duration threshold for speech segmentation. Silence exceeding this threshold is considered a sentence break. Valid values: 200 to 1200. Unit: milliseconds. Default value: 400.
	//
	// example:
	//
	// 400
	AsrMaxSilence *int32 `json:"AsrMaxSilence,omitempty" xml:"AsrMaxSilence,omitempty"`
	// The instance-level real-time hot words and their weights for ASR.
	//
	// example:
	//
	// {"Qwen":4,"Qwen-Audio":5,"Alibaba Cloud Speech Lab":50}
	AsrVocabulary *string `json:"AsrVocabulary,omitempty" xml:"AsrVocabulary,omitempty"`
	// The pass-through parameters for the proprietary ASR integration.
	//
	// example:
	//
	// mode=fast&sample=16000&format=wav
	CustomParams *string `json:"CustomParams,omitempty" xml:"CustomParams,omitempty"`
	// The minimum duration threshold for voice activity detection, which is used to control the interruption sensitivity. A value of 0 disables this feature. Valid values: 200 to 2000. Unit: milliseconds. Common values: 200 to 500, which correspond to 1 to 4 words. Default value: empty. This feature does not take effect when the value is empty.
	//
	// example:
	//
	// 300
	VadDuration *int32 `json:"VadDuration,omitempty" xml:"VadDuration,omitempty"`
	// The interruption threshold parameter. Valid values: 0 to 11. Default value: 11.
	//
	// - 0: Disables the voice activity detection (VAD) feature.
	//
	// - 1 to 10: A higher value indicates that it is more difficult to interrupt the agent.
	//
	// - 11: Significantly different from previous values, providing lower voice damage in pre-processing and stronger anti-interference capabilities.
	//
	// example:
	//
	// 11
	VadLevel *int32 `json:"VadLevel,omitempty" xml:"VadLevel,omitempty"`
	// The near-field or far-field VAD model for speech recognition. If not specified, the default value far_field_meeting_16k is used. The value is case-sensitive and must not contain leading or trailing spaces. Valid values:
	//
	// 	- near_meeting_16k
	//
	// 	- far_field_meeting_16k
	//
	// example:
	//
	// far_field_meeting_16k
	VadModel *string `json:"VadModel,omitempty" xml:"VadModel,omitempty"`
}

func (s AIAgentConfigAsrConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigAsrConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigAsrConfig) GetAsrContext() *string {
	return s.AsrContext
}

func (s *AIAgentConfigAsrConfig) GetAsrDynamicContext() *string {
	return s.AsrDynamicContext
}

func (s *AIAgentConfigAsrConfig) GetAsrHotWords() []*string {
	return s.AsrHotWords
}

func (s *AIAgentConfigAsrConfig) GetAsrLanguageId() *string {
	return s.AsrLanguageId
}

func (s *AIAgentConfigAsrConfig) GetAsrMaxSilence() *int32 {
	return s.AsrMaxSilence
}

func (s *AIAgentConfigAsrConfig) GetAsrVocabulary() *string {
	return s.AsrVocabulary
}

func (s *AIAgentConfigAsrConfig) GetCustomParams() *string {
	return s.CustomParams
}

func (s *AIAgentConfigAsrConfig) GetVadDuration() *int32 {
	return s.VadDuration
}

func (s *AIAgentConfigAsrConfig) GetVadLevel() *int32 {
	return s.VadLevel
}

func (s *AIAgentConfigAsrConfig) GetVadModel() *string {
	return s.VadModel
}

func (s *AIAgentConfigAsrConfig) SetAsrContext(v string) *AIAgentConfigAsrConfig {
	s.AsrContext = &v
	return s
}

func (s *AIAgentConfigAsrConfig) SetAsrDynamicContext(v string) *AIAgentConfigAsrConfig {
	s.AsrDynamicContext = &v
	return s
}

func (s *AIAgentConfigAsrConfig) SetAsrHotWords(v []*string) *AIAgentConfigAsrConfig {
	s.AsrHotWords = v
	return s
}

func (s *AIAgentConfigAsrConfig) SetAsrLanguageId(v string) *AIAgentConfigAsrConfig {
	s.AsrLanguageId = &v
	return s
}

func (s *AIAgentConfigAsrConfig) SetAsrMaxSilence(v int32) *AIAgentConfigAsrConfig {
	s.AsrMaxSilence = &v
	return s
}

func (s *AIAgentConfigAsrConfig) SetAsrVocabulary(v string) *AIAgentConfigAsrConfig {
	s.AsrVocabulary = &v
	return s
}

func (s *AIAgentConfigAsrConfig) SetCustomParams(v string) *AIAgentConfigAsrConfig {
	s.CustomParams = &v
	return s
}

func (s *AIAgentConfigAsrConfig) SetVadDuration(v int32) *AIAgentConfigAsrConfig {
	s.VadDuration = &v
	return s
}

func (s *AIAgentConfigAsrConfig) SetVadLevel(v int32) *AIAgentConfigAsrConfig {
	s.VadLevel = &v
	return s
}

func (s *AIAgentConfigAsrConfig) SetVadModel(v string) *AIAgentConfigAsrConfig {
	s.VadModel = &v
	return s
}

func (s *AIAgentConfigAsrConfig) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigAutoSpeechConfig struct {
	// The broadcast configuration for LLM response delays.
	LlmPending *AIAgentConfigAutoSpeechConfigLlmPending `json:"LlmPending,omitempty" xml:"LlmPending,omitempty" type:"Struct"`
	// The inquiry broadcast configuration for prolonged user silence.
	UserIdle *AIAgentConfigAutoSpeechConfigUserIdle `json:"UserIdle,omitempty" xml:"UserIdle,omitempty" type:"Struct"`
}

func (s AIAgentConfigAutoSpeechConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigAutoSpeechConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigAutoSpeechConfig) GetLlmPending() *AIAgentConfigAutoSpeechConfigLlmPending {
	return s.LlmPending
}

func (s *AIAgentConfigAutoSpeechConfig) GetUserIdle() *AIAgentConfigAutoSpeechConfigUserIdle {
	return s.UserIdle
}

func (s *AIAgentConfigAutoSpeechConfig) SetLlmPending(v *AIAgentConfigAutoSpeechConfigLlmPending) *AIAgentConfigAutoSpeechConfig {
	s.LlmPending = v
	return s
}

func (s *AIAgentConfigAutoSpeechConfig) SetUserIdle(v *AIAgentConfigAutoSpeechConfigUserIdle) *AIAgentConfigAutoSpeechConfig {
	s.UserIdle = v
	return s
}

func (s *AIAgentConfigAutoSpeechConfig) Validate() error {
	if s.LlmPending != nil {
		if err := s.LlmPending.Validate(); err != nil {
			return err
		}
	}
	if s.UserIdle != nil {
		if err := s.UserIdle.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AIAgentConfigAutoSpeechConfigLlmPending struct {
	// The collection of inquiry prompts. A maximum of 10 prompts are supported. Each prompt can be up to 100 characters in length. The sum of probabilities must be 100%.
	Messages []*AIAgentConfigAutoSpeechConfigLlmPendingMessages `json:"Messages,omitempty" xml:"Messages,omitempty" type:"Repeated"`
	// The mode for selecting the soothing message (LlmPending.Messages) to broadcast while waiting for the agent to reply. Valid values:
	//
	// ai_select (default): The AI selects the most appropriate message from Messages based on the current conversation. This mode does not check whether the sum of Probability values equals 1, but WaitTime must not be less than 800 milliseconds.
	//
	// probability: A message is randomly selected based on the Probability weight of each message. The sum of all Probability values must equal 1.0.
	//
	// example:
	//
	// ai_select
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The wait time threshold for LLM responses. A broadcast prompt is triggered when the wait time exceeds this threshold. This parameter is required. Unit: milliseconds. Valid values: 500 to 10000. Set this value based on the actual usage of the LLM.
	//
	// example:
	//
	// 3000
	WaitTime *int32 `json:"WaitTime,omitempty" xml:"WaitTime,omitempty"`
}

func (s AIAgentConfigAutoSpeechConfigLlmPending) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigAutoSpeechConfigLlmPending) GoString() string {
	return s.String()
}

func (s *AIAgentConfigAutoSpeechConfigLlmPending) GetMessages() []*AIAgentConfigAutoSpeechConfigLlmPendingMessages {
	return s.Messages
}

func (s *AIAgentConfigAutoSpeechConfigLlmPending) GetMode() *string {
	return s.Mode
}

func (s *AIAgentConfigAutoSpeechConfigLlmPending) GetWaitTime() *int32 {
	return s.WaitTime
}

func (s *AIAgentConfigAutoSpeechConfigLlmPending) SetMessages(v []*AIAgentConfigAutoSpeechConfigLlmPendingMessages) *AIAgentConfigAutoSpeechConfigLlmPending {
	s.Messages = v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigLlmPending) SetMode(v string) *AIAgentConfigAutoSpeechConfigLlmPending {
	s.Mode = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigLlmPending) SetWaitTime(v int32) *AIAgentConfigAutoSpeechConfigLlmPending {
	s.WaitTime = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigLlmPending) Validate() error {
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AIAgentConfigAutoSpeechConfigLlmPendingMessages struct {
	// The selection probability of the prompt. Valid values: 0 to 1, which corresponds to 0% to 100%.
	//
	// example:
	//
	// 0.5
	Probability *float64 `json:"Probability,omitempty" xml:"Probability,omitempty"`
	// The text of the inquiry prompt. Maximum length: 100 characters.
	//
	// example:
	//
	// Just a moment
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s AIAgentConfigAutoSpeechConfigLlmPendingMessages) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigAutoSpeechConfigLlmPendingMessages) GoString() string {
	return s.String()
}

func (s *AIAgentConfigAutoSpeechConfigLlmPendingMessages) GetProbability() *float64 {
	return s.Probability
}

func (s *AIAgentConfigAutoSpeechConfigLlmPendingMessages) GetText() *string {
	return s.Text
}

func (s *AIAgentConfigAutoSpeechConfigLlmPendingMessages) SetProbability(v float64) *AIAgentConfigAutoSpeechConfigLlmPendingMessages {
	s.Probability = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigLlmPendingMessages) SetText(v string) *AIAgentConfigAutoSpeechConfigLlmPendingMessages {
	s.Text = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigLlmPendingMessages) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigAutoSpeechConfigUserIdle struct {
	// The hang-up closing remark. This remark is broadcast before the call is disconnected due to prolonged user unresponsiveness. Maximum length: 200 characters.
	//
	// example:
	//
	// I\"m hanging up, bye
	HangupEndWord *string `json:"HangupEndWord,omitempty" xml:"HangupEndWord,omitempty"`
	// The maximum number of inquiries. Valid values: 0 to 10. This parameter is required. If the limit is exceeded, no more inquiries are triggered and the call is terminated.
	//
	// example:
	//
	// 5
	MaxRepeats *int32 `json:"MaxRepeats,omitempty" xml:"MaxRepeats,omitempty"`
	// The collection of inquiry prompts. A maximum of 10 prompts are supported. Each prompt can be up to 100 characters in length. The sum of probabilities must be 100%.
	Messages []*AIAgentConfigAutoSpeechConfigUserIdleMessages `json:"Messages,omitempty" xml:"Messages,omitempty" type:"Repeated"`
	// The silence duration threshold. Unit: milliseconds. This parameter is required. An inquiry is triggered when the silence exceeds this duration. Valid values: 5000 to 600000.
	//
	// example:
	//
	// 5000
	WaitTime *int32 `json:"WaitTime,omitempty" xml:"WaitTime,omitempty"`
}

func (s AIAgentConfigAutoSpeechConfigUserIdle) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigAutoSpeechConfigUserIdle) GoString() string {
	return s.String()
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) GetHangupEndWord() *string {
	return s.HangupEndWord
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) GetMaxRepeats() *int32 {
	return s.MaxRepeats
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) GetMessages() []*AIAgentConfigAutoSpeechConfigUserIdleMessages {
	return s.Messages
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) GetWaitTime() *int32 {
	return s.WaitTime
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) SetHangupEndWord(v string) *AIAgentConfigAutoSpeechConfigUserIdle {
	s.HangupEndWord = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) SetMaxRepeats(v int32) *AIAgentConfigAutoSpeechConfigUserIdle {
	s.MaxRepeats = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) SetMessages(v []*AIAgentConfigAutoSpeechConfigUserIdleMessages) *AIAgentConfigAutoSpeechConfigUserIdle {
	s.Messages = v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) SetWaitTime(v int32) *AIAgentConfigAutoSpeechConfigUserIdle {
	s.WaitTime = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigUserIdle) Validate() error {
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AIAgentConfigAutoSpeechConfigUserIdleMessages struct {
	// The selection probability of the prompt. Valid values: 0 to 1, which corresponds to 0% to 100%.
	//
	// example:
	//
	// 0.5
	Probability *float64 `json:"Probability,omitempty" xml:"Probability,omitempty"`
	// The text of the inquiry prompt. Maximum length: 100 characters.
	//
	// example:
	//
	// Are you still there?
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s AIAgentConfigAutoSpeechConfigUserIdleMessages) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigAutoSpeechConfigUserIdleMessages) GoString() string {
	return s.String()
}

func (s *AIAgentConfigAutoSpeechConfigUserIdleMessages) GetProbability() *float64 {
	return s.Probability
}

func (s *AIAgentConfigAutoSpeechConfigUserIdleMessages) GetText() *string {
	return s.Text
}

func (s *AIAgentConfigAutoSpeechConfigUserIdleMessages) SetProbability(v float64) *AIAgentConfigAutoSpeechConfigUserIdleMessages {
	s.Probability = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigUserIdleMessages) SetText(v string) *AIAgentConfigAutoSpeechConfigUserIdleMessages {
	s.Text = &v
	return s
}

func (s *AIAgentConfigAutoSpeechConfigUserIdleMessages) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigAvatarConfig struct {
	// The model ID of the digital human.
	//
	// example:
	//
	// 5257
	AvatarId *string `json:"AvatarId,omitempty" xml:"AvatarId,omitempty"`
	// The resolution of the digital human video stream. The value must be strictly in lowercase and must be passed together with AvatarId. Valid values:
	//
	// 	- 360p
	//
	// 	- 480p
	//
	// 	- 720p
	//
	// 	- 1080p
	//
	// example:
	//
	// 1080p
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
	// The digital human template ID, which is used to specify the template used when the digital human starts. The template is provided by the digital human service provider, and the validity of the value is also checked by the service provider.
	//
	// example:
	//
	// tpl-9527
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s AIAgentConfigAvatarConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigAvatarConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigAvatarConfig) GetAvatarId() *string {
	return s.AvatarId
}

func (s *AIAgentConfigAvatarConfig) GetResolution() *string {
	return s.Resolution
}

func (s *AIAgentConfigAvatarConfig) GetTemplateId() *string {
	return s.TemplateId
}

func (s *AIAgentConfigAvatarConfig) SetAvatarId(v string) *AIAgentConfigAvatarConfig {
	s.AvatarId = &v
	return s
}

func (s *AIAgentConfigAvatarConfig) SetResolution(v string) *AIAgentConfigAvatarConfig {
	s.Resolution = &v
	return s
}

func (s *AIAgentConfigAvatarConfig) SetTemplateId(v string) *AIAgentConfigAvatarConfig {
	s.TemplateId = &v
	return s
}

func (s *AIAgentConfigAvatarConfig) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigBackChannelingConfig struct {
	// Specifies whether to enable the backchanneling feature. This parameter is required. Valid values: true and false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The trigger probability of the feature. Valid values: 0.0 to 1.0. This parameter is required.
	//
	// example:
	//
	// 0.5
	Probability *float64 `json:"Probability,omitempty" xml:"Probability,omitempty"`
	// The trigger point for backchanneling. Valid values:
	//
	// - pause_detected: A short pause in speech is detected.
	//
	// example:
	//
	// pause_detected
	TriggerStage *string `json:"TriggerStage,omitempty" xml:"TriggerStage,omitempty"`
	// The collection of backchanneling phrases. A maximum of 10 phrases are supported. Each phrase can be up to 20 characters in length. The sum of probabilities must be 1.0.
	Words []*AIAgentConfigBackChannelingConfigWords `json:"Words,omitempty" xml:"Words,omitempty" type:"Repeated"`
}

func (s AIAgentConfigBackChannelingConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigBackChannelingConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigBackChannelingConfig) GetEnabled() *bool {
	return s.Enabled
}

func (s *AIAgentConfigBackChannelingConfig) GetProbability() *float64 {
	return s.Probability
}

func (s *AIAgentConfigBackChannelingConfig) GetTriggerStage() *string {
	return s.TriggerStage
}

func (s *AIAgentConfigBackChannelingConfig) GetWords() []*AIAgentConfigBackChannelingConfigWords {
	return s.Words
}

func (s *AIAgentConfigBackChannelingConfig) SetEnabled(v bool) *AIAgentConfigBackChannelingConfig {
	s.Enabled = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfig) SetProbability(v float64) *AIAgentConfigBackChannelingConfig {
	s.Probability = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfig) SetTriggerStage(v string) *AIAgentConfigBackChannelingConfig {
	s.TriggerStage = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfig) SetWords(v []*AIAgentConfigBackChannelingConfigWords) *AIAgentConfigBackChannelingConfig {
	s.Words = v
	return s
}

func (s *AIAgentConfigBackChannelingConfig) Validate() error {
	if s.Words != nil {
		for _, item := range s.Words {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AIAgentConfigBackChannelingConfigWords struct {
	// The trigger probability of the phrase. Valid values: 0.0 to 1.0. This parameter is required.
	//
	// example:
	//
	// 0.3
	Probability *float64 `json:"Probability,omitempty" xml:"Probability,omitempty"`
	// The text of the phrase. Maximum length: 20 characters. Multiple languages are supported. This parameter is required.
	//
	// example:
	//
	// ok
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s AIAgentConfigBackChannelingConfigWords) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigBackChannelingConfigWords) GoString() string {
	return s.String()
}

func (s *AIAgentConfigBackChannelingConfigWords) GetProbability() *float64 {
	return s.Probability
}

func (s *AIAgentConfigBackChannelingConfigWords) GetText() *string {
	return s.Text
}

func (s *AIAgentConfigBackChannelingConfigWords) SetProbability(v float64) *AIAgentConfigBackChannelingConfigWords {
	s.Probability = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfigWords) SetText(v string) *AIAgentConfigBackChannelingConfigWords {
	s.Text = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfigWords) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigBackChannelingConfigs struct {
	// Specifies whether to enable the backchanneling feature. This parameter is required. Valid values: true and false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The trigger probability of the feature. Valid values: 0.0 to 1.0. This parameter is required.
	//
	// example:
	//
	// 0.5
	Probability *float64 `json:"Probability,omitempty" xml:"Probability,omitempty"`
	// The trigger point for backchanneling. Valid values:
	//
	// - pause_detected: A short pause in speech is detected.
	//
	// example:
	//
	// pause_detected
	TriggerStage *string `json:"TriggerStage,omitempty" xml:"TriggerStage,omitempty"`
	// The collection of backchanneling phrases. A maximum of 10 phrases are supported. Each phrase can be up to 20 characters in length. The sum of probabilities must be 1.0.
	Words []*AIAgentConfigBackChannelingConfigsWords `json:"Words,omitempty" xml:"Words,omitempty" type:"Repeated"`
}

func (s AIAgentConfigBackChannelingConfigs) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigBackChannelingConfigs) GoString() string {
	return s.String()
}

func (s *AIAgentConfigBackChannelingConfigs) GetEnabled() *bool {
	return s.Enabled
}

func (s *AIAgentConfigBackChannelingConfigs) GetProbability() *float64 {
	return s.Probability
}

func (s *AIAgentConfigBackChannelingConfigs) GetTriggerStage() *string {
	return s.TriggerStage
}

func (s *AIAgentConfigBackChannelingConfigs) GetWords() []*AIAgentConfigBackChannelingConfigsWords {
	return s.Words
}

func (s *AIAgentConfigBackChannelingConfigs) SetEnabled(v bool) *AIAgentConfigBackChannelingConfigs {
	s.Enabled = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfigs) SetProbability(v float64) *AIAgentConfigBackChannelingConfigs {
	s.Probability = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfigs) SetTriggerStage(v string) *AIAgentConfigBackChannelingConfigs {
	s.TriggerStage = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfigs) SetWords(v []*AIAgentConfigBackChannelingConfigsWords) *AIAgentConfigBackChannelingConfigs {
	s.Words = v
	return s
}

func (s *AIAgentConfigBackChannelingConfigs) Validate() error {
	if s.Words != nil {
		for _, item := range s.Words {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AIAgentConfigBackChannelingConfigsWords struct {
	// The trigger probability of the phrase. Valid values: 0.0 to 1.0. This parameter is required.
	//
	// example:
	//
	// 0.3
	Probability *float64 `json:"Probability,omitempty" xml:"Probability,omitempty"`
	// The text of the phrase. Maximum length: 20 characters. Multiple languages are supported. This parameter is required.
	//
	// example:
	//
	// ok
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s AIAgentConfigBackChannelingConfigsWords) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigBackChannelingConfigsWords) GoString() string {
	return s.String()
}

func (s *AIAgentConfigBackChannelingConfigsWords) GetProbability() *float64 {
	return s.Probability
}

func (s *AIAgentConfigBackChannelingConfigsWords) GetText() *string {
	return s.Text
}

func (s *AIAgentConfigBackChannelingConfigsWords) SetProbability(v float64) *AIAgentConfigBackChannelingConfigsWords {
	s.Probability = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfigsWords) SetText(v string) *AIAgentConfigBackChannelingConfigsWords {
	s.Text = &v
	return s
}

func (s *AIAgentConfigBackChannelingConfigsWords) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigInterruptConfig struct {
	// Specifies whether to support voice interruption. Default value: true.
	//
	// example:
	//
	// true
	EnableVoiceInterrupt *bool `json:"EnableVoiceInterrupt,omitempty" xml:"EnableVoiceInterrupt,omitempty"`
	// The list of specific words or phrases that trigger conversation interruption.
	InterruptWords []*string `json:"InterruptWords,omitempty" xml:"InterruptWords,omitempty" type:"Repeated"`
	// Specifies whether to retain the interruption words and send them to the LLM. Default value: false.
	//
	// > Example: The interruption word is "wait". "Wait, how is the weather today" becomes "how is the weather today" after the interruption word is discarded and sent to the LLM.
	//
	// example:
	//
	// true
	KeepInterruptWordsForLLM *bool `json:"KeepInterruptWordsForLLM,omitempty" xml:"KeepInterruptWordsForLLM,omitempty"`
	// The ASR processing policy in <No Interrupting> mode. Valid values:
	//
	// - cache: Caches the ASR text. After the current turn ends, the cached ASR text is processed together in the next turn.
	//
	// - discard: Directly discards the ASR text.
	//
	// Default value: cache.
	//
	// example:
	//
	// cache
	NoInterruptMode *string `json:"NoInterruptMode,omitempty" xml:"NoInterruptMode,omitempty"`
}

func (s AIAgentConfigInterruptConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigInterruptConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigInterruptConfig) GetEnableVoiceInterrupt() *bool {
	return s.EnableVoiceInterrupt
}

func (s *AIAgentConfigInterruptConfig) GetInterruptWords() []*string {
	return s.InterruptWords
}

func (s *AIAgentConfigInterruptConfig) GetKeepInterruptWordsForLLM() *bool {
	return s.KeepInterruptWordsForLLM
}

func (s *AIAgentConfigInterruptConfig) GetNoInterruptMode() *string {
	return s.NoInterruptMode
}

func (s *AIAgentConfigInterruptConfig) SetEnableVoiceInterrupt(v bool) *AIAgentConfigInterruptConfig {
	s.EnableVoiceInterrupt = &v
	return s
}

func (s *AIAgentConfigInterruptConfig) SetInterruptWords(v []*string) *AIAgentConfigInterruptConfig {
	s.InterruptWords = v
	return s
}

func (s *AIAgentConfigInterruptConfig) SetKeepInterruptWordsForLLM(v bool) *AIAgentConfigInterruptConfig {
	s.KeepInterruptWordsForLLM = &v
	return s
}

func (s *AIAgentConfigInterruptConfig) SetNoInterruptMode(v string) *AIAgentConfigInterruptConfig {
	s.NoInterruptMode = &v
	return s
}

func (s *AIAgentConfigInterruptConfig) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigLlmConfig struct {
	// The parameters for Alibaba Cloud Model Studio. The type is a JSON string. For the parameter format, refer to:
	//
	// [Alibaba Cloud Model Studio parameters](https://help.aliyun.com/document_detail/2858132.html)
	//
	// example:
	//
	// "{\"biz_params\":{\"user_defined_params\":{\"your_plugin_id\":{\"article_index\":2}}},\"memory_id\":\"your_memory_id\",\"image_list\":[\"https://your_image_url\"],\"rag_options\":{\"pipeline_ids\":[\"your_id\"],\"file_ids\":[\"DocumentID1\",\"DocumentID2\"],\"metadata_filter\":{\"name\":\"ZhangSan\"},\"structured_filter\":{\"key1\":\"value1\",\"key2\":\"value2\"},\"tags\":[\"Tag1\",\"Tag2\"]}}"
	BailianAppParams *string `json:"BailianAppParams,omitempty" xml:"BailianAppParams,omitempty"`
	// The function mapping list, which is used to map agent capabilities to LLM functions. Currently, only function calling with user-defined OpenAI-compatible LLMs is supported.
	FunctionMap []*AIAgentConfigLlmConfigFunctionMap `json:"FunctionMap,omitempty" xml:"FunctionMap,omitempty" type:"Repeated"`
	// Specifies whether the message history of the large model is consistent with the TTS playback content. Default value: false. When enabled, the saved large model messages are consistent with the TTS playback content.
	//
	// > In the message history of the large model, when the user interrupts the agent, the next message sent to the large model will insert the <ims_agent_interrupted> tag at the interruption position. Example:
	//
	// ```
	//
	// [
	//
	//   {"role": "user", "content": "Tell me a story."},
	//
	//   {"role": "assistant", "content": "Okay, let me tell you a story about Romance of the Three Kingdoms. Do<ims_agent_interrupted> you want to listen?"},
	//
	//   {"role": "user", "content": "Tell me another one."}
	//
	// ]
	//
	// ```
	//
	// example:
	//
	// false
	HistorySyncWithTTS *bool `json:"HistorySyncWithTTS,omitempty" xml:"HistorySyncWithTTS,omitempty"`
	// Specifies whether to send the complete LLM result to the client after the LLM finishes generating the complete reply. This switch does not affect the streaming generation of subtitles.
	//
	// example:
	//
	// true
	LlmCompleteReply *bool `json:"LlmCompleteReply,omitempty" xml:"LlmCompleteReply,omitempty"`
	// The historical conversation context of the LLM or multimodal LLM.
	LlmHistory []*AIAgentConfigLlmConfigLlmHistory `json:"LlmHistory,omitempty" xml:"LlmHistory,omitempty" type:"Repeated"`
	// The maximum number of retained turns for the historical conversation context of the LLM or multimodal LLM. Default value: 10.
	//
	// example:
	//
	// 10
	LlmHistoryLimit *int32 `json:"LlmHistoryLimit,omitempty" xml:"LlmHistoryLimit,omitempty"`
	// The system prompt for the LLM after the call starts.
	//
	// example:
	//
	// You are the 1 friendly and helpful assistant, focused on providing accurate information and advice to users.
	LlmSystemPrompt *string `json:"LlmSystemPrompt,omitempty" xml:"LlmSystemPrompt,omitempty"`
	// The additional query parameters for the OpenAI-compatible LLM. The parameters must use the key=value format. Multiple parameters are connected by an ampersand (&). All values must be of the string type.
	//
	// example:
	//
	// api-version=2024-02-01&api-key=sk-xxx
	OpenAIExtraQuery *string `json:"OpenAIExtraQuery,omitempty" xml:"OpenAIExtraQuery,omitempty"`
	// The maximum delay time for text output in milliseconds. If this time is exceeded, the cached text is forcibly output. Valid values: 1000 to 10000. A value of 0 or empty indicates no limit. Default value: empty.
	//
	// example:
	//
	// 2000
	OutputMaxDelay *int32 `json:"OutputMaxDelay,omitempty" xml:"OutputMaxDelay,omitempty"`
	// The minimum length of text output in characters. Text shorter than this length is cached and waiting for concatenation. Valid values: 0 to 100. A value of 0 or empty indicates no limit. Default value: empty.
	//
	// example:
	//
	// 5
	OutputMinLength *int32 `json:"OutputMinLength,omitempty" xml:"OutputMinLength,omitempty"`
}

func (s AIAgentConfigLlmConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigLlmConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigLlmConfig) GetBailianAppParams() *string {
	return s.BailianAppParams
}

func (s *AIAgentConfigLlmConfig) GetFunctionMap() []*AIAgentConfigLlmConfigFunctionMap {
	return s.FunctionMap
}

func (s *AIAgentConfigLlmConfig) GetHistorySyncWithTTS() *bool {
	return s.HistorySyncWithTTS
}

func (s *AIAgentConfigLlmConfig) GetLlmCompleteReply() *bool {
	return s.LlmCompleteReply
}

func (s *AIAgentConfigLlmConfig) GetLlmHistory() []*AIAgentConfigLlmConfigLlmHistory {
	return s.LlmHistory
}

func (s *AIAgentConfigLlmConfig) GetLlmHistoryLimit() *int32 {
	return s.LlmHistoryLimit
}

func (s *AIAgentConfigLlmConfig) GetLlmSystemPrompt() *string {
	return s.LlmSystemPrompt
}

func (s *AIAgentConfigLlmConfig) GetOpenAIExtraQuery() *string {
	return s.OpenAIExtraQuery
}

func (s *AIAgentConfigLlmConfig) GetOutputMaxDelay() *int32 {
	return s.OutputMaxDelay
}

func (s *AIAgentConfigLlmConfig) GetOutputMinLength() *int32 {
	return s.OutputMinLength
}

func (s *AIAgentConfigLlmConfig) SetBailianAppParams(v string) *AIAgentConfigLlmConfig {
	s.BailianAppParams = &v
	return s
}

func (s *AIAgentConfigLlmConfig) SetFunctionMap(v []*AIAgentConfigLlmConfigFunctionMap) *AIAgentConfigLlmConfig {
	s.FunctionMap = v
	return s
}

func (s *AIAgentConfigLlmConfig) SetHistorySyncWithTTS(v bool) *AIAgentConfigLlmConfig {
	s.HistorySyncWithTTS = &v
	return s
}

func (s *AIAgentConfigLlmConfig) SetLlmCompleteReply(v bool) *AIAgentConfigLlmConfig {
	s.LlmCompleteReply = &v
	return s
}

func (s *AIAgentConfigLlmConfig) SetLlmHistory(v []*AIAgentConfigLlmConfigLlmHistory) *AIAgentConfigLlmConfig {
	s.LlmHistory = v
	return s
}

func (s *AIAgentConfigLlmConfig) SetLlmHistoryLimit(v int32) *AIAgentConfigLlmConfig {
	s.LlmHistoryLimit = &v
	return s
}

func (s *AIAgentConfigLlmConfig) SetLlmSystemPrompt(v string) *AIAgentConfigLlmConfig {
	s.LlmSystemPrompt = &v
	return s
}

func (s *AIAgentConfigLlmConfig) SetOpenAIExtraQuery(v string) *AIAgentConfigLlmConfig {
	s.OpenAIExtraQuery = &v
	return s
}

func (s *AIAgentConfigLlmConfig) SetOutputMaxDelay(v int32) *AIAgentConfigLlmConfig {
	s.OutputMaxDelay = &v
	return s
}

func (s *AIAgentConfigLlmConfig) SetOutputMinLength(v int32) *AIAgentConfigLlmConfig {
	s.OutputMinLength = &v
	return s
}

func (s *AIAgentConfigLlmConfig) Validate() error {
	if s.FunctionMap != nil {
		for _, item := range s.FunctionMap {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.LlmHistory != nil {
		for _, item := range s.LlmHistory {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AIAgentConfigLlmConfigFunctionMap struct {
	// The name of the built-in feature provided by the Alibaba Cloud agent system. Currently, only hangup is supported.
	//
	// example:
	//
	// hangup
	Function *string `json:"Function,omitempty" xml:"Function,omitempty"`
	// The name of the LLM function that corresponds to this feature. This name is customized by the user and is used to call the corresponding feature in the LLM. For the user-defined LLM protocol, refer to [LLM standard API](https://help.aliyun.com/document_detail/2839094.html).
	//
	// example:
	//
	// hangup
	MatchFunction *string `json:"MatchFunction,omitempty" xml:"MatchFunction,omitempty"`
}

func (s AIAgentConfigLlmConfigFunctionMap) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigLlmConfigFunctionMap) GoString() string {
	return s.String()
}

func (s *AIAgentConfigLlmConfigFunctionMap) GetFunction() *string {
	return s.Function
}

func (s *AIAgentConfigLlmConfigFunctionMap) GetMatchFunction() *string {
	return s.MatchFunction
}

func (s *AIAgentConfigLlmConfigFunctionMap) SetFunction(v string) *AIAgentConfigLlmConfigFunctionMap {
	s.Function = &v
	return s
}

func (s *AIAgentConfigLlmConfigFunctionMap) SetMatchFunction(v string) *AIAgentConfigLlmConfigFunctionMap {
	s.MatchFunction = &v
	return s
}

func (s *AIAgentConfigLlmConfigFunctionMap) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigLlmConfigLlmHistory struct {
	// The actual text content of the conversation, which records the specific expression or response of the role in the conversation.
	//
	// example:
	//
	// hello
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The role of the conversation participant. Valid values:
	//
	// - user: User
	//
	// - assistant: Assistant
	//
	// - system: System
	//
	// - function: Function
	//
	// - plugin: Plugin
	//
	// - tool: Tool
	//
	// example:
	//
	// user
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
}

func (s AIAgentConfigLlmConfigLlmHistory) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigLlmConfigLlmHistory) GoString() string {
	return s.String()
}

func (s *AIAgentConfigLlmConfigLlmHistory) GetContent() *string {
	return s.Content
}

func (s *AIAgentConfigLlmConfigLlmHistory) GetRole() *string {
	return s.Role
}

func (s *AIAgentConfigLlmConfigLlmHistory) SetContent(v string) *AIAgentConfigLlmConfigLlmHistory {
	s.Content = &v
	return s
}

func (s *AIAgentConfigLlmConfigLlmHistory) SetRole(v string) *AIAgentConfigLlmConfigLlmHistory {
	s.Role = &v
	return s
}

func (s *AIAgentConfigLlmConfigLlmHistory) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigTransferCallConfig struct {
	// The default transfer number. This is a backup number. You must still explicitly specify the called number when initiating a call transfer.
	//
	// example:
	//
	// 0571xxxxxxx
	CalledNumber *string `json:"CalledNumber,omitempty" xml:"CalledNumber,omitempty"`
	// The caller number used for call transfers. Configuring this field enables the RTC call transfer capability. If this field is not configured, the behavior remains unchanged.
	//
	// example:
	//
	// 0571xxxxxxx
	CallerNumber *string `json:"CallerNumber,omitempty" xml:"CallerNumber,omitempty"`
	// Specifies whether to perform real-time speech recognition for both parties (the RTC user and the transferred phone user) after the transfer is connected. If enabled, the recognition results are pushed to the client as subtitles through the RTC message channel and written to the call record. Valid values:
	//
	// 	- true (default): Enabled.
	//
	// 	- false: Disabled. Subtitles and call records are not generated during the transfer.
	//
	// example:
	//
	// false
	ForwardTranscriptionEnabled *bool `json:"ForwardTranscriptionEnabled,omitempty" xml:"ForwardTranscriptionEnabled,omitempty"`
	// The custom SIP egress gateway address. This parameter is required only when Type is set to 1.
	//
	// example:
	//
	// sip.example.com:5060
	SipDomain *string `json:"SipDomain,omitempty" xml:"SipDomain,omitempty"`
	// Valid values:
	//
	// 	- 0 (default): Alibaba Cloud communication route.
	//
	// 	- 1: Custom SIP route.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AIAgentConfigTransferCallConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigTransferCallConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigTransferCallConfig) GetCalledNumber() *string {
	return s.CalledNumber
}

func (s *AIAgentConfigTransferCallConfig) GetCallerNumber() *string {
	return s.CallerNumber
}

func (s *AIAgentConfigTransferCallConfig) GetForwardTranscriptionEnabled() *bool {
	return s.ForwardTranscriptionEnabled
}

func (s *AIAgentConfigTransferCallConfig) GetSipDomain() *string {
	return s.SipDomain
}

func (s *AIAgentConfigTransferCallConfig) GetType() *int32 {
	return s.Type
}

func (s *AIAgentConfigTransferCallConfig) SetCalledNumber(v string) *AIAgentConfigTransferCallConfig {
	s.CalledNumber = &v
	return s
}

func (s *AIAgentConfigTransferCallConfig) SetCallerNumber(v string) *AIAgentConfigTransferCallConfig {
	s.CallerNumber = &v
	return s
}

func (s *AIAgentConfigTransferCallConfig) SetForwardTranscriptionEnabled(v bool) *AIAgentConfigTransferCallConfig {
	s.ForwardTranscriptionEnabled = &v
	return s
}

func (s *AIAgentConfigTransferCallConfig) SetSipDomain(v string) *AIAgentConfigTransferCallConfig {
	s.SipDomain = &v
	return s
}

func (s *AIAgentConfigTransferCallConfig) SetType(v int32) *AIAgentConfigTransferCallConfig {
	s.Type = &v
	return s
}

func (s *AIAgentConfigTransferCallConfig) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigTtsConfig struct {
	// The emotion. Currently, only minimax is supported. minimax supports the following 7 emotions:
	//
	// - happy: Happy
	//
	// - sad: Sad
	//
	// - angry: Angry
	//
	// - fearful: Fearful
	//
	// - disgusted: Disgusted
	//
	// - surprised: Surprised
	//
	// - calm: Neutral
	//
	// example:
	//
	// happy
	Emotion *string `json:"Emotion,omitempty" xml:"Emotion,omitempty"`
	// The TTS pronunciation correction and text replacement.
	//
	// example:
	//
	// {"pronunciation":[{"天气":"tian1 qi4"}],"replace":[{"今天":"金天"}]}
	HotFix *string `json:"HotFix,omitempty" xml:"HotFix,omitempty"`
	// The TTS natural language instruction control.
	//
	// example:
	//
	// Please use a gentle and friendly female voice, and speak at a slightly slower pace
	Instruction *string `json:"Instruction,omitempty" xml:"Instruction,omitempty"`
	// The language ID. Currently, only minimax is supported. Default value: empty. This parameter enhances the recognition capability for specified minor languages and dialects. Setting this parameter can improve the voice performance in specified minor language or dialect scenarios. If the minor language type is not clear, you can set this parameter to "auto", and the model will automatically determine the minor language type. Valid values:
	//
	// <details>
	//
	// <summary>Supported languages</summary>
	//
	// - Chinese: Chinese
	//
	// - Chinese,Yue: Cantonese
	//
	// - English: English
	//
	// - Arabic: Arabic
	//
	// - Russian: Russian
	//
	// - Spanish: Spanish
	//
	// - French: French
	//
	// - Portuguese: Portuguese
	//
	// - German: German
	//
	// - Turkish: Turkish
	//
	// - Dutch: Dutch
	//
	// - Ukrainian: Ukrainian
	//
	// - Vietnamese: Vietnamese
	//
	// - Indonesian: Indonesian
	//
	// - Japanese: Japanese
	//
	// - Italian: Italian
	//
	// - Korean: Korean
	//
	// - Thai: Thai
	//
	// - Polish: Polish
	//
	// - Romanian: Romanian
	//
	// - Greek: Greek
	//
	// - Czech: Czech
	//
	// - Finnish: Finnish
	//
	// - Hindi: Hindi
	//
	// - auto: Automatic detection
	//
	// </details>
	//
	// example:
	//
	// Chinese
	LanguageId *string `json:"LanguageId,omitempty" xml:"LanguageId,omitempty"`
	// The model ID. Currently, only minimax is supported. Valid values:
	//
	// speech-01-turbo and speech-02-turbo.
	//
	// example:
	//
	// speech-01-turbo
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The TTS pronunciation rules. The array length cannot exceed 20. The rules are executed in sequence.
	PronunciationRules []*AIAgentConfigTtsConfigPronunciationRules `json:"PronunciationRules,omitempty" xml:"PronunciationRules,omitempty" type:"Repeated"`
	// The speech rate. This parameter is supported on all platforms.
	//
	// For cosyvoice, the default value is 1.0, and the valid range is 0.5 to 2.0.
	//
	// For minimax, the default value is 1.0, and the valid range is 0.5 to 2.0.
	//
	// example:
	//
	// 1.0
	SpeechRate *float64 `json:"SpeechRate,omitempty" xml:"SpeechRate,omitempty"`
	// The voice ID. Changes take effect in the next sentence. If not specified, the voice ID configured in the agent template is used. This parameter applies only to preset TTS. The input length cannot exceed 64 characters. For valid values, refer to [Intelligent speech effect examples](https://help.aliyun.com/document_detail/449563.html).
	//
	// example:
	//
	// longcheng_v2
	VoiceId *string `json:"VoiceId,omitempty" xml:"VoiceId,omitempty"`
	// The list of available voices.
	VoiceIdList []*string `json:"VoiceIdList,omitempty" xml:"VoiceIdList,omitempty" type:"Repeated"`
}

func (s AIAgentConfigTtsConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigTtsConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigTtsConfig) GetEmotion() *string {
	return s.Emotion
}

func (s *AIAgentConfigTtsConfig) GetHotFix() *string {
	return s.HotFix
}

func (s *AIAgentConfigTtsConfig) GetInstruction() *string {
	return s.Instruction
}

func (s *AIAgentConfigTtsConfig) GetLanguageId() *string {
	return s.LanguageId
}

func (s *AIAgentConfigTtsConfig) GetModelId() *string {
	return s.ModelId
}

func (s *AIAgentConfigTtsConfig) GetPronunciationRules() []*AIAgentConfigTtsConfigPronunciationRules {
	return s.PronunciationRules
}

func (s *AIAgentConfigTtsConfig) GetSpeechRate() *float64 {
	return s.SpeechRate
}

func (s *AIAgentConfigTtsConfig) GetVoiceId() *string {
	return s.VoiceId
}

func (s *AIAgentConfigTtsConfig) GetVoiceIdList() []*string {
	return s.VoiceIdList
}

func (s *AIAgentConfigTtsConfig) SetEmotion(v string) *AIAgentConfigTtsConfig {
	s.Emotion = &v
	return s
}

func (s *AIAgentConfigTtsConfig) SetHotFix(v string) *AIAgentConfigTtsConfig {
	s.HotFix = &v
	return s
}

func (s *AIAgentConfigTtsConfig) SetInstruction(v string) *AIAgentConfigTtsConfig {
	s.Instruction = &v
	return s
}

func (s *AIAgentConfigTtsConfig) SetLanguageId(v string) *AIAgentConfigTtsConfig {
	s.LanguageId = &v
	return s
}

func (s *AIAgentConfigTtsConfig) SetModelId(v string) *AIAgentConfigTtsConfig {
	s.ModelId = &v
	return s
}

func (s *AIAgentConfigTtsConfig) SetPronunciationRules(v []*AIAgentConfigTtsConfigPronunciationRules) *AIAgentConfigTtsConfig {
	s.PronunciationRules = v
	return s
}

func (s *AIAgentConfigTtsConfig) SetSpeechRate(v float64) *AIAgentConfigTtsConfig {
	s.SpeechRate = &v
	return s
}

func (s *AIAgentConfigTtsConfig) SetVoiceId(v string) *AIAgentConfigTtsConfig {
	s.VoiceId = &v
	return s
}

func (s *AIAgentConfigTtsConfig) SetVoiceIdList(v []*string) *AIAgentConfigTtsConfig {
	s.VoiceIdList = v
	return s
}

func (s *AIAgentConfigTtsConfig) Validate() error {
	if s.PronunciationRules != nil {
		for _, item := range s.PronunciationRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AIAgentConfigTtsConfigPronunciationRules struct {
	// The target pronunciation. The length must be less than 10 characters. The pronunciation must consist of Chinese characters and cannot contain spaces.
	//
	// example:
	//
	// 110
	Pronunciation *string `json:"Pronunciation,omitempty" xml:"Pronunciation,omitempty"`
	// The specific pronunciation rule type. Valid values:
	//
	// - replacement: Directly replaces the word with the pronunciation.
	//
	// example:
	//
	// replacement
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The word to be replaced. The length must be less than 10 characters. The word must consist of Chinese characters and cannot contain spaces.
	//
	// example:
	//
	// 110
	Word *string `json:"Word,omitempty" xml:"Word,omitempty"`
}

func (s AIAgentConfigTtsConfigPronunciationRules) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigTtsConfigPronunciationRules) GoString() string {
	return s.String()
}

func (s *AIAgentConfigTtsConfigPronunciationRules) GetPronunciation() *string {
	return s.Pronunciation
}

func (s *AIAgentConfigTtsConfigPronunciationRules) GetType() *string {
	return s.Type
}

func (s *AIAgentConfigTtsConfigPronunciationRules) GetWord() *string {
	return s.Word
}

func (s *AIAgentConfigTtsConfigPronunciationRules) SetPronunciation(v string) *AIAgentConfigTtsConfigPronunciationRules {
	s.Pronunciation = &v
	return s
}

func (s *AIAgentConfigTtsConfigPronunciationRules) SetType(v string) *AIAgentConfigTtsConfigPronunciationRules {
	s.Type = &v
	return s
}

func (s *AIAgentConfigTtsConfigPronunciationRules) SetWord(v string) *AIAgentConfigTtsConfigPronunciationRules {
	s.Word = &v
	return s
}

func (s *AIAgentConfigTtsConfigPronunciationRules) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigTurnDetectionConfig struct {
	// The eagerness level. This parameter takes effect only in Semantic mode. It controls the speed at which the AI starts responding after detecting a pause. Valid values:
	//
	// - "Low": Patient waiting. The maximum waiting time is 6 seconds, which reduces the risk of being interrupted.
	//
	// - "Medium": Balanced waiting. The maximum waiting time is 4 seconds, which is suitable for most scenarios.
	//
	// - "High": Fast response. The maximum waiting time is 2 seconds, which improves speed but may increase the risk of false cuts.
	//
	// Default value: empty.
	//
	// example:
	//
	// High
	Eagerness *string `json:"Eagerness,omitempty" xml:"Eagerness,omitempty"`
	// The turn detection mode. Valid values:
	//
	// - Normal (default): Normal mode. AI is not used to determine semantics.
	//
	// - Semantic: Semantic mode. AI is used to determine whether the user has finished speaking based on the context semantics.
	//
	// example:
	//
	// Semantic
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The pause determination time in AI mode. Unit: milliseconds. Default value: -1. Valid values:
	//
	// - -1: AI automatically determines the appropriate waiting time.
	//
	// - 0 to 10000: A custom waiting time. Set this value to 0 to 1500 milliseconds.
	//
	// > This parameter is invalid in normal mode.
	//
	// example:
	//
	// -1
	SemanticWaitDuration *int32 `json:"SemanticWaitDuration,omitempty" xml:"SemanticWaitDuration,omitempty"`
	// The list of keywords used to determine the end of a user\"s turn.
	TurnEndWords []*string `json:"TurnEndWords,omitempty" xml:"TurnEndWords,omitempty" type:"Repeated"`
}

func (s AIAgentConfigTurnDetectionConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigTurnDetectionConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigTurnDetectionConfig) GetEagerness() *string {
	return s.Eagerness
}

func (s *AIAgentConfigTurnDetectionConfig) GetMode() *string {
	return s.Mode
}

func (s *AIAgentConfigTurnDetectionConfig) GetSemanticWaitDuration() *int32 {
	return s.SemanticWaitDuration
}

func (s *AIAgentConfigTurnDetectionConfig) GetTurnEndWords() []*string {
	return s.TurnEndWords
}

func (s *AIAgentConfigTurnDetectionConfig) SetEagerness(v string) *AIAgentConfigTurnDetectionConfig {
	s.Eagerness = &v
	return s
}

func (s *AIAgentConfigTurnDetectionConfig) SetMode(v string) *AIAgentConfigTurnDetectionConfig {
	s.Mode = &v
	return s
}

func (s *AIAgentConfigTurnDetectionConfig) SetSemanticWaitDuration(v int32) *AIAgentConfigTurnDetectionConfig {
	s.SemanticWaitDuration = &v
	return s
}

func (s *AIAgentConfigTurnDetectionConfig) SetTurnEndWords(v []*string) *AIAgentConfigTurnDetectionConfig {
	s.TurnEndWords = v
	return s
}

func (s *AIAgentConfigTurnDetectionConfig) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigVcrConfig struct {
	// The device recognition configuration.
	Equipment *AIAgentConfigVcrConfigEquipment `json:"Equipment,omitempty" xml:"Equipment,omitempty" type:"Struct"`
	// The head motion recognition configuration.
	HeadMotion *AIAgentConfigVcrConfigHeadMotion `json:"HeadMotion,omitempty" xml:"HeadMotion,omitempty" type:"Struct"`
	// The parameter settings for invalid frame detection.
	InvalidFrameMotion *AIAgentConfigVcrConfigInvalidFrameMotion `json:"InvalidFrameMotion,omitempty" xml:"InvalidFrameMotion,omitempty" type:"Struct"`
	// The look-away detection configuration.
	LookAway *AIAgentConfigVcrConfigLookAway `json:"LookAway,omitempty" xml:"LookAway,omitempty" type:"Struct"`
	// The people counting feature configuration.
	PeopleCount *AIAgentConfigVcrConfigPeopleCount `json:"PeopleCount,omitempty" xml:"PeopleCount,omitempty" type:"Struct"`
	// The still frame detection configuration.
	StillFrameMotion *AIAgentConfigVcrConfigStillFrameMotion `json:"StillFrameMotion,omitempty" xml:"StillFrameMotion,omitempty" type:"Struct"`
}

func (s AIAgentConfigVcrConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigVcrConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigVcrConfig) GetEquipment() *AIAgentConfigVcrConfigEquipment {
	return s.Equipment
}

func (s *AIAgentConfigVcrConfig) GetHeadMotion() *AIAgentConfigVcrConfigHeadMotion {
	return s.HeadMotion
}

func (s *AIAgentConfigVcrConfig) GetInvalidFrameMotion() *AIAgentConfigVcrConfigInvalidFrameMotion {
	return s.InvalidFrameMotion
}

func (s *AIAgentConfigVcrConfig) GetLookAway() *AIAgentConfigVcrConfigLookAway {
	return s.LookAway
}

func (s *AIAgentConfigVcrConfig) GetPeopleCount() *AIAgentConfigVcrConfigPeopleCount {
	return s.PeopleCount
}

func (s *AIAgentConfigVcrConfig) GetStillFrameMotion() *AIAgentConfigVcrConfigStillFrameMotion {
	return s.StillFrameMotion
}

func (s *AIAgentConfigVcrConfig) SetEquipment(v *AIAgentConfigVcrConfigEquipment) *AIAgentConfigVcrConfig {
	s.Equipment = v
	return s
}

func (s *AIAgentConfigVcrConfig) SetHeadMotion(v *AIAgentConfigVcrConfigHeadMotion) *AIAgentConfigVcrConfig {
	s.HeadMotion = v
	return s
}

func (s *AIAgentConfigVcrConfig) SetInvalidFrameMotion(v *AIAgentConfigVcrConfigInvalidFrameMotion) *AIAgentConfigVcrConfig {
	s.InvalidFrameMotion = v
	return s
}

func (s *AIAgentConfigVcrConfig) SetLookAway(v *AIAgentConfigVcrConfigLookAway) *AIAgentConfigVcrConfig {
	s.LookAway = v
	return s
}

func (s *AIAgentConfigVcrConfig) SetPeopleCount(v *AIAgentConfigVcrConfigPeopleCount) *AIAgentConfigVcrConfig {
	s.PeopleCount = v
	return s
}

func (s *AIAgentConfigVcrConfig) SetStillFrameMotion(v *AIAgentConfigVcrConfigStillFrameMotion) *AIAgentConfigVcrConfig {
	s.StillFrameMotion = v
	return s
}

func (s *AIAgentConfigVcrConfig) Validate() error {
	if s.Equipment != nil {
		if err := s.Equipment.Validate(); err != nil {
			return err
		}
	}
	if s.HeadMotion != nil {
		if err := s.HeadMotion.Validate(); err != nil {
			return err
		}
	}
	if s.InvalidFrameMotion != nil {
		if err := s.InvalidFrameMotion.Validate(); err != nil {
			return err
		}
	}
	if s.LookAway != nil {
		if err := s.LookAway.Validate(); err != nil {
			return err
		}
	}
	if s.PeopleCount != nil {
		if err := s.PeopleCount.Validate(); err != nil {
			return err
		}
	}
	if s.StillFrameMotion != nil {
		if err := s.StillFrameMotion.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AIAgentConfigVcrConfigEquipment struct {
	// Specifies whether to enable prohibited device detection. Default value: false.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
}

func (s AIAgentConfigVcrConfigEquipment) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigVcrConfigEquipment) GoString() string {
	return s.String()
}

func (s *AIAgentConfigVcrConfigEquipment) GetEnabled() *bool {
	return s.Enabled
}

func (s *AIAgentConfigVcrConfigEquipment) SetEnabled(v bool) *AIAgentConfigVcrConfigEquipment {
	s.Enabled = &v
	return s
}

func (s *AIAgentConfigVcrConfigEquipment) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigVcrConfigHeadMotion struct {
	// Specifies whether to enable head motion recognition. Default value: false.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
}

func (s AIAgentConfigVcrConfigHeadMotion) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigVcrConfigHeadMotion) GoString() string {
	return s.String()
}

func (s *AIAgentConfigVcrConfigHeadMotion) GetEnabled() *bool {
	return s.Enabled
}

func (s *AIAgentConfigVcrConfigHeadMotion) SetEnabled(v bool) *AIAgentConfigVcrConfigHeadMotion {
	s.Enabled = &v
	return s
}

func (s *AIAgentConfigVcrConfigHeadMotion) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigVcrConfigInvalidFrameMotion struct {
	// The delay for invalid frame detection notifications. If set, the notification is triggered after an invalid frame persists for the specified duration. Unit: milliseconds. Default value: null. If left empty, the console configuration is used during the call. Valid values: 200 to 5000.
	//
	// example:
	//
	// 3000
	CallbackDelay *int32 `json:"CallbackDelay,omitempty" xml:"CallbackDelay,omitempty"`
	// Specifies whether to enable invalid frame detection.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
}

func (s AIAgentConfigVcrConfigInvalidFrameMotion) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigVcrConfigInvalidFrameMotion) GoString() string {
	return s.String()
}

func (s *AIAgentConfigVcrConfigInvalidFrameMotion) GetCallbackDelay() *int32 {
	return s.CallbackDelay
}

func (s *AIAgentConfigVcrConfigInvalidFrameMotion) GetEnabled() *bool {
	return s.Enabled
}

func (s *AIAgentConfigVcrConfigInvalidFrameMotion) SetCallbackDelay(v int32) *AIAgentConfigVcrConfigInvalidFrameMotion {
	s.CallbackDelay = &v
	return s
}

func (s *AIAgentConfigVcrConfigInvalidFrameMotion) SetEnabled(v bool) *AIAgentConfigVcrConfigInvalidFrameMotion {
	s.Enabled = &v
	return s
}

func (s *AIAgentConfigVcrConfigInvalidFrameMotion) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigVcrConfigLookAway struct {
	// Specifies whether to enable look-away detection. Default value: false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
}

func (s AIAgentConfigVcrConfigLookAway) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigVcrConfigLookAway) GoString() string {
	return s.String()
}

func (s *AIAgentConfigVcrConfigLookAway) GetEnabled() *bool {
	return s.Enabled
}

func (s *AIAgentConfigVcrConfigLookAway) SetEnabled(v bool) *AIAgentConfigVcrConfigLookAway {
	s.Enabled = &v
	return s
}

func (s *AIAgentConfigVcrConfigLookAway) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigVcrConfigPeopleCount struct {
	// Specifies whether to enable the feature. Default value: false.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
}

func (s AIAgentConfigVcrConfigPeopleCount) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigVcrConfigPeopleCount) GoString() string {
	return s.String()
}

func (s *AIAgentConfigVcrConfigPeopleCount) GetEnabled() *bool {
	return s.Enabled
}

func (s *AIAgentConfigVcrConfigPeopleCount) SetEnabled(v bool) *AIAgentConfigVcrConfigPeopleCount {
	s.Enabled = &v
	return s
}

func (s *AIAgentConfigVcrConfigPeopleCount) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigVcrConfigStillFrameMotion struct {
	// The delay for still frame detection notifications. If set, the notification is triggered after a still frame persists for the specified duration. Unit: milliseconds. Default value: null. If left empty, the console configuration is used during the call. Valid values: 200 to 5000.
	//
	// example:
	//
	// 3000
	CallbackDelay *int32 `json:"CallbackDelay,omitempty" xml:"CallbackDelay,omitempty"`
	// Specifies whether to enable still frame detection. Default value: false.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
}

func (s AIAgentConfigVcrConfigStillFrameMotion) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigVcrConfigStillFrameMotion) GoString() string {
	return s.String()
}

func (s *AIAgentConfigVcrConfigStillFrameMotion) GetCallbackDelay() *int32 {
	return s.CallbackDelay
}

func (s *AIAgentConfigVcrConfigStillFrameMotion) GetEnabled() *bool {
	return s.Enabled
}

func (s *AIAgentConfigVcrConfigStillFrameMotion) SetCallbackDelay(v int32) *AIAgentConfigVcrConfigStillFrameMotion {
	s.CallbackDelay = &v
	return s
}

func (s *AIAgentConfigVcrConfigStillFrameMotion) SetEnabled(v bool) *AIAgentConfigVcrConfigStillFrameMotion {
	s.Enabled = &v
	return s
}

func (s *AIAgentConfigVcrConfigStillFrameMotion) Validate() error {
	return dara.Validate(s)
}

type AIAgentConfigVoiceprintConfig struct {
	// The voiceprint registration mode. Default value: Explicit. Valid values:
	//
	//   | Value | Description |
	//
	//   |-------|-------------|
	//
	//   | Explicit | Explicit registration mode. The user must upload audio through the voiceprint registration API in advance to complete the registration. |
	//
	//   | Implicit | Implicit registration mode. The user\"s voice is automatically collected during the conversation to generate voiceprint features. |
	//
	// example:
	//
	// Explicit
	RegistrationMode *string `json:"RegistrationMode,omitempty" xml:"RegistrationMode,omitempty"`
	// Specifies whether to use voiceprint recognition. Default value: false. When voiceprint recognition is enabled, a valid voiceprint ID must be passed.
	//
	// example:
	//
	// false
	UseVoiceprint *bool `json:"UseVoiceprint,omitempty" xml:"UseVoiceprint,omitempty"`
	// The unique identity ID for voiceprint recognition. Default value: empty. The passed voiceprint ID must have been registered through the voiceprint registration API. For the API documentation, refer to [Register voiceprint](https://help.aliyun.com/document_detail/2964738.html).
	//
	// example:
	//
	// zhixiaoxia
	VoiceprintId *string `json:"VoiceprintId,omitempty" xml:"VoiceprintId,omitempty"`
}

func (s AIAgentConfigVoiceprintConfig) String() string {
	return dara.Prettify(s)
}

func (s AIAgentConfigVoiceprintConfig) GoString() string {
	return s.String()
}

func (s *AIAgentConfigVoiceprintConfig) GetRegistrationMode() *string {
	return s.RegistrationMode
}

func (s *AIAgentConfigVoiceprintConfig) GetUseVoiceprint() *bool {
	return s.UseVoiceprint
}

func (s *AIAgentConfigVoiceprintConfig) GetVoiceprintId() *string {
	return s.VoiceprintId
}

func (s *AIAgentConfigVoiceprintConfig) SetRegistrationMode(v string) *AIAgentConfigVoiceprintConfig {
	s.RegistrationMode = &v
	return s
}

func (s *AIAgentConfigVoiceprintConfig) SetUseVoiceprint(v bool) *AIAgentConfigVoiceprintConfig {
	s.UseVoiceprint = &v
	return s
}

func (s *AIAgentConfigVoiceprintConfig) SetVoiceprintId(v string) *AIAgentConfigVoiceprintConfig {
	s.VoiceprintId = &v
	return s
}

func (s *AIAgentConfigVoiceprintConfig) Validate() error {
	return dara.Validate(s)
}
