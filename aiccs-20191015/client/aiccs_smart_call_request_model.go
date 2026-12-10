// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAiccsSmartCallRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActionCodeBreak(v bool) *AiccsSmartCallRequest
	GetActionCodeBreak() *bool
	SetActionCodeTimeBreak(v int32) *AiccsSmartCallRequest
	GetActionCodeTimeBreak() *int32
	SetAsrAlsAmId(v string) *AiccsSmartCallRequest
	GetAsrAlsAmId() *string
	SetAsrBaseId(v string) *AiccsSmartCallRequest
	GetAsrBaseId() *string
	SetAsrModelId(v string) *AiccsSmartCallRequest
	GetAsrModelId() *string
	SetAsrVocabularyId(v string) *AiccsSmartCallRequest
	GetAsrVocabularyId() *string
	SetBackgroundFileCode(v string) *AiccsSmartCallRequest
	GetBackgroundFileCode() *string
	SetBackgroundSpeed(v int32) *AiccsSmartCallRequest
	GetBackgroundSpeed() *int32
	SetBackgroundVolume(v int32) *AiccsSmartCallRequest
	GetBackgroundVolume() *int32
	SetCalledNumber(v string) *AiccsSmartCallRequest
	GetCalledNumber() *string
	SetCalledShowNumber(v string) *AiccsSmartCallRequest
	GetCalledShowNumber() *string
	SetDynamicId(v string) *AiccsSmartCallRequest
	GetDynamicId() *string
	SetEarlyMediaAsr(v bool) *AiccsSmartCallRequest
	GetEarlyMediaAsr() *bool
	SetEnableITN(v bool) *AiccsSmartCallRequest
	GetEnableITN() *bool
	SetMuteTime(v int32) *AiccsSmartCallRequest
	GetMuteTime() *int32
	SetOutId(v string) *AiccsSmartCallRequest
	GetOutId() *string
	SetOwnerId(v int64) *AiccsSmartCallRequest
	GetOwnerId() *int64
	SetPauseTime(v int32) *AiccsSmartCallRequest
	GetPauseTime() *int32
	SetPlayTimes(v int32) *AiccsSmartCallRequest
	GetPlayTimes() *int32
	SetProdCode(v string) *AiccsSmartCallRequest
	GetProdCode() *string
	SetRecordFlag(v bool) *AiccsSmartCallRequest
	GetRecordFlag() *bool
	SetResourceOwnerAccount(v string) *AiccsSmartCallRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *AiccsSmartCallRequest
	GetResourceOwnerId() *int64
	SetSessionTimeout(v int32) *AiccsSmartCallRequest
	GetSessionTimeout() *int32
	SetSpeed(v int32) *AiccsSmartCallRequest
	GetSpeed() *int32
	SetTtsConf(v bool) *AiccsSmartCallRequest
	GetTtsConf() *bool
	SetTtsSpeed(v int32) *AiccsSmartCallRequest
	GetTtsSpeed() *int32
	SetTtsStyle(v string) *AiccsSmartCallRequest
	GetTtsStyle() *string
	SetTtsVolume(v int32) *AiccsSmartCallRequest
	GetTtsVolume() *int32
	SetVoiceCode(v string) *AiccsSmartCallRequest
	GetVoiceCode() *string
	SetVoiceCodeParam(v string) *AiccsSmartCallRequest
	GetVoiceCodeParam() *string
	SetVolume(v int32) *AiccsSmartCallRequest
	GetVolume() *int32
}

type AiccsSmartCallRequest struct {
	// Specifies whether the opening audio file can be interrupted. Default value: **true**, which indicates that the opening audio file can be interrupted.
	//
	// example:
	//
	// true
	ActionCodeBreak *bool `json:"ActionCodeBreak,omitempty" xml:"ActionCodeBreak,omitempty"`
	// The continuous speaking duration of the user that triggers an interruption. This parameter takes effect only when ActionCodeBreak is set to **true**. Unit: milliseconds.
	//
	// example:
	//
	// 120
	ActionCodeTimeBreak *int32 `json:"ActionCodeTimeBreak,omitempty" xml:"ActionCodeTimeBreak,omitempty"`
	// The ID of the acoustic model.
	//
	// example:
	//
	// 23387****
	AsrAlsAmId *string `json:"AsrAlsAmId,omitempty" xml:"AsrAlsAmId,omitempty"`
	// The ASR foundation model. Valid values:
	//
	// - **customer_service_8k**: Mandarin.
	//
	// - **dialect_customer_service_8k**: Heavy accent.
	//
	// > - When you call the **SendCcoSmartCall*	- operation, you must specify the ASR model to use. We recommend that you specify either **asrModelId*	- or **AsrBaseId**.
	//
	// - If you specify only **asrModelId**, the specified ASR model is used.
	//
	// - If you specify only **AsrBaseId**, the specified ASR foundation model is used.
	//
	// - If you specify neither, the default ASR foundation model is used. The default value of **AsrBaseId*	- is **customer_service_8k**, which indicates the ASR Mandarin foundation model.
	//
	// - If you specify both, make sure that they correctly correspond to each other.
	//
	// example:
	//
	// customer_service_8k
	AsrBaseId *string `json:"AsrBaseId,omitempty" xml:"AsrBaseId,omitempty"`
	// The ID of the automatic speech recognition (ASR) model. You can view the ASR model ID on the [ASR Model Management page](https://aiccs.console.aliyun.com/sentence/model/private?spm=a2c4g.11186623.0.0.7f9b2964fYSGv4).
	//
	// example:
	//
	// bf71664d30d2478fb8cb8c39c6b6****
	AsrModelId *string `json:"AsrModelId,omitempty" xml:"AsrModelId,omitempty"`
	// The ID of the hot word. You can view the ASR hot word ID on the [ASR Hot Word Management page](https://aiccs.console.aliyun.com/sentence/vocab?spm=a2c4g.11186623.0.0.7f9bf965IKBpsi).
	//
	// example:
	//
	// 6689****
	AsrVocabularyId *string `json:"AsrVocabularyId,omitempty" xml:"AsrVocabularyId,omitempty"`
	// The ID of the background audio file played when the user talks to the robot.
	//
	// You can log on to the [Artificial Intelligence Cloud Call Service console](https://aiccs.console.aliyun.com/overview), choose **Intelligent Interaction > Voice File Management**, and click **Details*	- to view the corresponding voice ID.
	//
	// example:
	//
	// 2d4c-4e78-8d2a-afbb06cf****.wav
	BackgroundFileCode *string `json:"BackgroundFileCode,omitempty" xml:"BackgroundFileCode,omitempty"`
	// This parameter is not supported.
	//
	// example:
	//
	// 1
	BackgroundSpeed *int32 `json:"BackgroundSpeed,omitempty" xml:"BackgroundSpeed,omitempty"`
	// This parameter is not supported.
	//
	// example:
	//
	// 1
	BackgroundVolume *int32 `json:"BackgroundVolume,omitempty" xml:"BackgroundVolume,omitempty"`
	// The called number. Only phone numbers in the Chinese mainland are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1862222****
	CalledNumber *string `json:"CalledNumber,omitempty" xml:"CalledNumber,omitempty"`
	// The caller ID displayed to the called party. It must be a purchased phone number.
	//
	// You can log on to the [Contact Center console](https://aiccs.console.aliyun.com/overview?spm=a2c4g.11186623.0.0.7f9bf9658X6jte) to view purchased phone numbers.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0571000****
	CalledShowNumber *string `json:"CalledShowNumber,omitempty" xml:"CalledShowNumber,omitempty"`
	// The dynamic extension ID reserved for the caller. This ID is returned in the callback URL and used as a development identifier for the customer.
	//
	// example:
	//
	// 2234****
	DynamicId *string `json:"DynamicId,omitempty" xml:"DynamicId,omitempty"`
	// The early media speech recognition identifier. If you set this parameter to **true**, the reason why the call is not answered is recorded. Default value: **false**, which indicates that this feature is disabled.
	//
	// > To enable the early media speech recognition identifier, manually set this parameter to **true**.
	//
	// example:
	//
	// false
	EarlyMediaAsr *bool `json:"EarlyMediaAsr,omitempty" xml:"EarlyMediaAsr,omitempty"`
	// Specifies whether to perform inverse text normalization (ITN) in post-processing.
	//
	// > If you set this parameter to **true**, Chinese numerals are converted to Arabic numerals in the output. Default value: **false**.
	//
	// example:
	//
	// true
	EnableITN *bool `json:"EnableITN,omitempty" xml:"EnableITN,omitempty"`
	// The mute duration. This parameter specifies how long a user remains silent before the call ends. Unit: milliseconds. Valid values: **1000*	- to **20000**.
	//
	// - If the specified value is out of the valid range, the default value **10000*	- is used.
	//
	// - This parameter can be dynamically set during the call. The last setting takes effect.
	//
	// example:
	//
	// 10000
	MuteTime *int32 `json:"MuteTime,omitempty" xml:"MuteTime,omitempty"`
	// The ID reserved for the caller. This ID is returned to the caller in the receipt message. The value must be a string and 1 to 15 bytes in length.
	//
	// example:
	//
	// 222356****
	OutId   *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	OwnerId *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The pause duration. This parameter specifies how long a user pauses to indicate the end of a sentence. Unit: milliseconds. Valid values: **300*	- to **1200**.
	//
	// - If the specified value is out of the valid range, the default value **800*	- is used.
	//
	// - Only the first setting takes effect. Subsequent settings are invalid.
	//
	// example:
	//
	// 800
	PauseTime *int32 `json:"PauseTime,omitempty" xml:"PauseTime,omitempty"`
	// This parameter is not supported.
	//
	// example:
	//
	// 1
	PlayTimes *int32 `json:"PlayTimes,omitempty" xml:"PlayTimes,omitempty"`
	// The product name. Default value: **aiccs**.
	//
	// example:
	//
	// aiccs
	ProdCode *string `json:"ProdCode,omitempty" xml:"ProdCode,omitempty"`
	// Specifies whether to record the call.
	//
	// example:
	//
	// true
	RecordFlag           *bool   `json:"RecordFlag,omitempty" xml:"RecordFlag,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The maximum call duration. Unit: seconds. The call is automatically hung up after the timeout.
	//
	// example:
	//
	// 120
	SessionTimeout *int32 `json:"SessionTimeout,omitempty" xml:"SessionTimeout,omitempty"`
	// This parameter is not supported.
	//
	// example:
	//
	// 1
	Speed *int32 `json:"Speed,omitempty" xml:"Speed,omitempty"`
	// Specifies whether to set TTS voice parameters.
	//
	// - If you set this parameter to **true**, you must set the voice style by using the TtsStyle, TtsVolume, and TtsSpeed parameters.
	//
	// - If you set this parameter to **false**, you do not need to set the related parameters. Even if you set them, they do not take effect.
	//
	// example:
	//
	// true
	TtsConf *bool `json:"TtsConf,omitempty" xml:"TtsConf,omitempty"`
	// The speech rate used when TTS variables are played. Valid values: **-200*	- to **200**. Default value: **0**.
	//
	// example:
	//
	// 100
	TtsSpeed *int32 `json:"TtsSpeed,omitempty" xml:"TtsSpeed,omitempty"`
	// The voice style used when TTS variables are played. Default value: **xiaoyun**. For more information about specific styles, see the voice style list.
	//
	// example:
	//
	// xiaoyun
	TtsStyle *string `json:"TtsStyle,omitempty" xml:"TtsStyle,omitempty"`
	// The volume used when TTS variables are played. Valid values: **0*	- to **100**. Default value: **0**.
	//
	// example:
	//
	// 10
	TtsVolume *int32 `json:"TtsVolume,omitempty" xml:"TtsVolume,omitempty"`
	// The audio file played during intelligent outbound calls. Network files and text-to-speech (TTS) are supported. You can mix multiple files and TTS parameters, separated by commas (,). The replacement values for TTS parameters are specified in **VoiceCodeParam**.
	//
	// - If the audio file is a network file: Set VoiceCode to the URL of an audio file that allows public network access. We recommend that you use audio files in WAV format with a sampling frequency of 8,000 Hz or 16,000 Hz.
	//
	// - If the audio file is TTS: Set VoiceCode to a variable name such as $name$, and specify the Settings for the content corresponding to the variable in VoiceCodeParam.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2d4c-4e78-8d2a-afbb06cf****.wav,$name$
	VoiceCode *string `json:"VoiceCode,omitempty" xml:"VoiceCode,omitempty"`
	// The string passed for TTS parameters in JSON format. It must correspond to the TTS parameters in VoiceCode.
	//
	// example:
	//
	// "{\"name\":\"Hello\"}"
	VoiceCodeParam *string `json:"VoiceCodeParam,omitempty" xml:"VoiceCodeParam,omitempty"`
	// The volume of the user audio played. Valid values: **-4*	- to **4**. We recommend that you set this parameter to **1**.
	//
	// example:
	//
	// 1
	Volume *int32 `json:"Volume,omitempty" xml:"Volume,omitempty"`
}

func (s AiccsSmartCallRequest) String() string {
	return dara.Prettify(s)
}

func (s AiccsSmartCallRequest) GoString() string {
	return s.String()
}

func (s *AiccsSmartCallRequest) GetActionCodeBreak() *bool {
	return s.ActionCodeBreak
}

func (s *AiccsSmartCallRequest) GetActionCodeTimeBreak() *int32 {
	return s.ActionCodeTimeBreak
}

func (s *AiccsSmartCallRequest) GetAsrAlsAmId() *string {
	return s.AsrAlsAmId
}

func (s *AiccsSmartCallRequest) GetAsrBaseId() *string {
	return s.AsrBaseId
}

func (s *AiccsSmartCallRequest) GetAsrModelId() *string {
	return s.AsrModelId
}

func (s *AiccsSmartCallRequest) GetAsrVocabularyId() *string {
	return s.AsrVocabularyId
}

func (s *AiccsSmartCallRequest) GetBackgroundFileCode() *string {
	return s.BackgroundFileCode
}

func (s *AiccsSmartCallRequest) GetBackgroundSpeed() *int32 {
	return s.BackgroundSpeed
}

func (s *AiccsSmartCallRequest) GetBackgroundVolume() *int32 {
	return s.BackgroundVolume
}

func (s *AiccsSmartCallRequest) GetCalledNumber() *string {
	return s.CalledNumber
}

func (s *AiccsSmartCallRequest) GetCalledShowNumber() *string {
	return s.CalledShowNumber
}

func (s *AiccsSmartCallRequest) GetDynamicId() *string {
	return s.DynamicId
}

func (s *AiccsSmartCallRequest) GetEarlyMediaAsr() *bool {
	return s.EarlyMediaAsr
}

func (s *AiccsSmartCallRequest) GetEnableITN() *bool {
	return s.EnableITN
}

func (s *AiccsSmartCallRequest) GetMuteTime() *int32 {
	return s.MuteTime
}

func (s *AiccsSmartCallRequest) GetOutId() *string {
	return s.OutId
}

func (s *AiccsSmartCallRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *AiccsSmartCallRequest) GetPauseTime() *int32 {
	return s.PauseTime
}

func (s *AiccsSmartCallRequest) GetPlayTimes() *int32 {
	return s.PlayTimes
}

func (s *AiccsSmartCallRequest) GetProdCode() *string {
	return s.ProdCode
}

func (s *AiccsSmartCallRequest) GetRecordFlag() *bool {
	return s.RecordFlag
}

func (s *AiccsSmartCallRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *AiccsSmartCallRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *AiccsSmartCallRequest) GetSessionTimeout() *int32 {
	return s.SessionTimeout
}

func (s *AiccsSmartCallRequest) GetSpeed() *int32 {
	return s.Speed
}

func (s *AiccsSmartCallRequest) GetTtsConf() *bool {
	return s.TtsConf
}

func (s *AiccsSmartCallRequest) GetTtsSpeed() *int32 {
	return s.TtsSpeed
}

func (s *AiccsSmartCallRequest) GetTtsStyle() *string {
	return s.TtsStyle
}

func (s *AiccsSmartCallRequest) GetTtsVolume() *int32 {
	return s.TtsVolume
}

func (s *AiccsSmartCallRequest) GetVoiceCode() *string {
	return s.VoiceCode
}

func (s *AiccsSmartCallRequest) GetVoiceCodeParam() *string {
	return s.VoiceCodeParam
}

func (s *AiccsSmartCallRequest) GetVolume() *int32 {
	return s.Volume
}

func (s *AiccsSmartCallRequest) SetActionCodeBreak(v bool) *AiccsSmartCallRequest {
	s.ActionCodeBreak = &v
	return s
}

func (s *AiccsSmartCallRequest) SetActionCodeTimeBreak(v int32) *AiccsSmartCallRequest {
	s.ActionCodeTimeBreak = &v
	return s
}

func (s *AiccsSmartCallRequest) SetAsrAlsAmId(v string) *AiccsSmartCallRequest {
	s.AsrAlsAmId = &v
	return s
}

func (s *AiccsSmartCallRequest) SetAsrBaseId(v string) *AiccsSmartCallRequest {
	s.AsrBaseId = &v
	return s
}

func (s *AiccsSmartCallRequest) SetAsrModelId(v string) *AiccsSmartCallRequest {
	s.AsrModelId = &v
	return s
}

func (s *AiccsSmartCallRequest) SetAsrVocabularyId(v string) *AiccsSmartCallRequest {
	s.AsrVocabularyId = &v
	return s
}

func (s *AiccsSmartCallRequest) SetBackgroundFileCode(v string) *AiccsSmartCallRequest {
	s.BackgroundFileCode = &v
	return s
}

func (s *AiccsSmartCallRequest) SetBackgroundSpeed(v int32) *AiccsSmartCallRequest {
	s.BackgroundSpeed = &v
	return s
}

func (s *AiccsSmartCallRequest) SetBackgroundVolume(v int32) *AiccsSmartCallRequest {
	s.BackgroundVolume = &v
	return s
}

func (s *AiccsSmartCallRequest) SetCalledNumber(v string) *AiccsSmartCallRequest {
	s.CalledNumber = &v
	return s
}

func (s *AiccsSmartCallRequest) SetCalledShowNumber(v string) *AiccsSmartCallRequest {
	s.CalledShowNumber = &v
	return s
}

func (s *AiccsSmartCallRequest) SetDynamicId(v string) *AiccsSmartCallRequest {
	s.DynamicId = &v
	return s
}

func (s *AiccsSmartCallRequest) SetEarlyMediaAsr(v bool) *AiccsSmartCallRequest {
	s.EarlyMediaAsr = &v
	return s
}

func (s *AiccsSmartCallRequest) SetEnableITN(v bool) *AiccsSmartCallRequest {
	s.EnableITN = &v
	return s
}

func (s *AiccsSmartCallRequest) SetMuteTime(v int32) *AiccsSmartCallRequest {
	s.MuteTime = &v
	return s
}

func (s *AiccsSmartCallRequest) SetOutId(v string) *AiccsSmartCallRequest {
	s.OutId = &v
	return s
}

func (s *AiccsSmartCallRequest) SetOwnerId(v int64) *AiccsSmartCallRequest {
	s.OwnerId = &v
	return s
}

func (s *AiccsSmartCallRequest) SetPauseTime(v int32) *AiccsSmartCallRequest {
	s.PauseTime = &v
	return s
}

func (s *AiccsSmartCallRequest) SetPlayTimes(v int32) *AiccsSmartCallRequest {
	s.PlayTimes = &v
	return s
}

func (s *AiccsSmartCallRequest) SetProdCode(v string) *AiccsSmartCallRequest {
	s.ProdCode = &v
	return s
}

func (s *AiccsSmartCallRequest) SetRecordFlag(v bool) *AiccsSmartCallRequest {
	s.RecordFlag = &v
	return s
}

func (s *AiccsSmartCallRequest) SetResourceOwnerAccount(v string) *AiccsSmartCallRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *AiccsSmartCallRequest) SetResourceOwnerId(v int64) *AiccsSmartCallRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *AiccsSmartCallRequest) SetSessionTimeout(v int32) *AiccsSmartCallRequest {
	s.SessionTimeout = &v
	return s
}

func (s *AiccsSmartCallRequest) SetSpeed(v int32) *AiccsSmartCallRequest {
	s.Speed = &v
	return s
}

func (s *AiccsSmartCallRequest) SetTtsConf(v bool) *AiccsSmartCallRequest {
	s.TtsConf = &v
	return s
}

func (s *AiccsSmartCallRequest) SetTtsSpeed(v int32) *AiccsSmartCallRequest {
	s.TtsSpeed = &v
	return s
}

func (s *AiccsSmartCallRequest) SetTtsStyle(v string) *AiccsSmartCallRequest {
	s.TtsStyle = &v
	return s
}

func (s *AiccsSmartCallRequest) SetTtsVolume(v int32) *AiccsSmartCallRequest {
	s.TtsVolume = &v
	return s
}

func (s *AiccsSmartCallRequest) SetVoiceCode(v string) *AiccsSmartCallRequest {
	s.VoiceCode = &v
	return s
}

func (s *AiccsSmartCallRequest) SetVoiceCodeParam(v string) *AiccsSmartCallRequest {
	s.VoiceCodeParam = &v
	return s
}

func (s *AiccsSmartCallRequest) SetVolume(v int32) *AiccsSmartCallRequest {
	s.Volume = &v
	return s
}

func (s *AiccsSmartCallRequest) Validate() error {
	return dara.Validate(s)
}
