// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartRtcRobotInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthToken(v string) *StartRtcRobotInstanceRequest
	GetAuthToken() *string
	SetChannelId(v string) *StartRtcRobotInstanceRequest
	GetChannelId() *string
	SetConfig(v *StartRtcRobotInstanceRequestConfig) *StartRtcRobotInstanceRequest
	GetConfig() *StartRtcRobotInstanceRequestConfig
	SetRobotId(v string) *StartRtcRobotInstanceRequest
	GetRobotId() *string
	SetUserData(v string) *StartRtcRobotInstanceRequest
	GetUserData() *string
	SetUserId(v string) *StartRtcRobotInstanceRequest
	GetUserId() *string
}

type StartRtcRobotInstanceRequest struct {
	// The RTC access token, which you must generate by using the RTC AppKey.
	//
	// This parameter is required.
	//
	// example:
	//
	// abc***123
	AuthToken *string `json:"AuthToken,omitempty" xml:"AuthToken,omitempty"`
	// The RTC channel ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// testId
	ChannelId *string `json:"ChannelId,omitempty" xml:"ChannelId,omitempty"`
	// The advanced call configurations. If specified, these configurations override the default configurations set when the AI agent was created. Otherwise, the default configurations are used.
	Config *StartRtcRobotInstanceRequestConfig `json:"Config,omitempty" xml:"Config,omitempty" type:"Struct"`
	// The AI agent ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ca28b08ad3464ebcb42e5c0f7c6d2e89
	RobotId *string `json:"RobotId,omitempty" xml:"RobotId,omitempty"`
	// The custom user information.
	//
	// example:
	//
	// {}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// The ID of the AI agent in the channel.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-robot
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s StartRtcRobotInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s StartRtcRobotInstanceRequest) GoString() string {
	return s.String()
}

func (s *StartRtcRobotInstanceRequest) GetAuthToken() *string {
	return s.AuthToken
}

func (s *StartRtcRobotInstanceRequest) GetChannelId() *string {
	return s.ChannelId
}

func (s *StartRtcRobotInstanceRequest) GetConfig() *StartRtcRobotInstanceRequestConfig {
	return s.Config
}

func (s *StartRtcRobotInstanceRequest) GetRobotId() *string {
	return s.RobotId
}

func (s *StartRtcRobotInstanceRequest) GetUserData() *string {
	return s.UserData
}

func (s *StartRtcRobotInstanceRequest) GetUserId() *string {
	return s.UserId
}

func (s *StartRtcRobotInstanceRequest) SetAuthToken(v string) *StartRtcRobotInstanceRequest {
	s.AuthToken = &v
	return s
}

func (s *StartRtcRobotInstanceRequest) SetChannelId(v string) *StartRtcRobotInstanceRequest {
	s.ChannelId = &v
	return s
}

func (s *StartRtcRobotInstanceRequest) SetConfig(v *StartRtcRobotInstanceRequestConfig) *StartRtcRobotInstanceRequest {
	s.Config = v
	return s
}

func (s *StartRtcRobotInstanceRequest) SetRobotId(v string) *StartRtcRobotInstanceRequest {
	s.RobotId = &v
	return s
}

func (s *StartRtcRobotInstanceRequest) SetUserData(v string) *StartRtcRobotInstanceRequest {
	s.UserData = &v
	return s
}

func (s *StartRtcRobotInstanceRequest) SetUserId(v string) *StartRtcRobotInstanceRequest {
	s.UserId = &v
	return s
}

func (s *StartRtcRobotInstanceRequest) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartRtcRobotInstanceRequestConfig struct {
	// The maximum silence threshold at the end of an Automatic Speech Recognition (ASR) sentence, in milliseconds. When the user stops speaking and the silence duration reaches this threshold, the speech recognition service determines that the current sentence has ended. A smaller value enables faster responses, while a larger value helps preserve pauses within a sentence. This is not the timeout for hanging up due to user unresponsiveness. The default value for standard engines is `400`. The actual behavior may vary based on the specific ASR model and sentence segmentation strategy.
	//
	// example:
	//
	// 400
	AsrMaxSilence *int32 `json:"AsrMaxSilence,omitempty" xml:"AsrMaxSilence,omitempty"`
	// Specifies whether voice interruption is allowed.
	//
	// example:
	//
	// true
	EnableVoiceInterrupt *bool `json:"EnableVoiceInterrupt,omitempty" xml:"EnableVoiceInterrupt,omitempty"`
	// The greeting message, which is the first sentence the AI agent proactively speaks after the user joins the call.
	//
	// example:
	//
	// Hello, how can I help you?
	Greeting *string `json:"Greeting,omitempty" xml:"Greeting,omitempty"`
	// Specifies whether to enable voiceprint recognition and primary speaker identification to help distinguish the primary speaker from other speakers and reduce interference from non-primary speakers. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// Default value: false. The effectiveness depends on the voiceprint registration status and the recognition results of the engine. This parameter does not act as an authentication switch.
	//
	// example:
	//
	// true
	UseVoiceprint *bool `json:"UseVoiceprint,omitempty" xml:"UseVoiceprint,omitempty"`
	// The tolerance duration after a remote user leaves the call, in seconds. If the user does not reconnect within this duration, the agent instance automatically stops. This parameter can be used to tolerate brief disconnections. The default value for standard engines is `5`.
	//
	// example:
	//
	// 5
	UserOfflineTimeout *int32 `json:"UserOfflineTimeout,omitempty" xml:"UserOfflineTimeout,omitempty"`
	// The timeout duration for waiting for the remote user to be ready after the agent successfully joins the call, in seconds. If the user does not become ready within this duration, the instance automatically stops. The default value for standard engines is `60`. This applies only to the initial wait for the user to be ready and does not represent the maximum duration of the entire call.
	//
	// example:
	//
	// 60
	UserOnlineTimeout *int32 `json:"UserOnlineTimeout,omitempty" xml:"UserOnlineTimeout,omitempty"`
	// The voice ID.
	//
	// example:
	//
	// zhixiaoxia
	VoiceId *string `json:"VoiceId,omitempty" xml:"VoiceId,omitempty"`
	// The voiceprint profile identifier, used to locate voiceprint storage within the same account and support subsequent read or update operations. This parameter is typically used with `UseVoiceprint=true`. It is not a text-to-speech (TTS) voice ID or voiceprint vector content. There is no fixed default ID. Use a stable business identifier that does not contain sensitive plaintext information.
	//
	// example:
	//
	// vp-user-001
	VoiceprintId *string `json:"VoiceprintId,omitempty" xml:"VoiceprintId,omitempty"`
	// The audio volume parameter for the audio published by the agent to the RTC channel. This parameter adjusts the volume of the agent\"s voice heard by remote users. It does not control the microphone capture volume or the device system volume. The default value for the RTC transmission node is `100`, but the actual value depends on the workflow configuration. Use `100` as the recommended example value. Do not interpret `0` as the default value.
	//
	// example:
	//
	// 100
	Volume *int64 `json:"Volume,omitempty" xml:"Volume,omitempty"`
}

func (s StartRtcRobotInstanceRequestConfig) String() string {
	return dara.Prettify(s)
}

func (s StartRtcRobotInstanceRequestConfig) GoString() string {
	return s.String()
}

func (s *StartRtcRobotInstanceRequestConfig) GetAsrMaxSilence() *int32 {
	return s.AsrMaxSilence
}

func (s *StartRtcRobotInstanceRequestConfig) GetEnableVoiceInterrupt() *bool {
	return s.EnableVoiceInterrupt
}

func (s *StartRtcRobotInstanceRequestConfig) GetGreeting() *string {
	return s.Greeting
}

func (s *StartRtcRobotInstanceRequestConfig) GetUseVoiceprint() *bool {
	return s.UseVoiceprint
}

func (s *StartRtcRobotInstanceRequestConfig) GetUserOfflineTimeout() *int32 {
	return s.UserOfflineTimeout
}

func (s *StartRtcRobotInstanceRequestConfig) GetUserOnlineTimeout() *int32 {
	return s.UserOnlineTimeout
}

func (s *StartRtcRobotInstanceRequestConfig) GetVoiceId() *string {
	return s.VoiceId
}

func (s *StartRtcRobotInstanceRequestConfig) GetVoiceprintId() *string {
	return s.VoiceprintId
}

func (s *StartRtcRobotInstanceRequestConfig) GetVolume() *int64 {
	return s.Volume
}

func (s *StartRtcRobotInstanceRequestConfig) SetAsrMaxSilence(v int32) *StartRtcRobotInstanceRequestConfig {
	s.AsrMaxSilence = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) SetEnableVoiceInterrupt(v bool) *StartRtcRobotInstanceRequestConfig {
	s.EnableVoiceInterrupt = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) SetGreeting(v string) *StartRtcRobotInstanceRequestConfig {
	s.Greeting = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) SetUseVoiceprint(v bool) *StartRtcRobotInstanceRequestConfig {
	s.UseVoiceprint = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) SetUserOfflineTimeout(v int32) *StartRtcRobotInstanceRequestConfig {
	s.UserOfflineTimeout = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) SetUserOnlineTimeout(v int32) *StartRtcRobotInstanceRequestConfig {
	s.UserOnlineTimeout = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) SetVoiceId(v string) *StartRtcRobotInstanceRequestConfig {
	s.VoiceId = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) SetVoiceprintId(v string) *StartRtcRobotInstanceRequestConfig {
	s.VoiceprintId = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) SetVolume(v int64) *StartRtcRobotInstanceRequestConfig {
	s.Volume = &v
	return s
}

func (s *StartRtcRobotInstanceRequestConfig) Validate() error {
	return dara.Validate(s)
}
