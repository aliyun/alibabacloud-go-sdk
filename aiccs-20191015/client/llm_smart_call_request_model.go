// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLlmSmartCallRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationCode(v string) *LlmSmartCallRequest
	GetApplicationCode() *string
	SetBizParam(v map[string]interface{}) *LlmSmartCallRequest
	GetBizParam() map[string]interface{}
	SetCalledNumber(v string) *LlmSmartCallRequest
	GetCalledNumber() *string
	SetCallerNumber(v string) *LlmSmartCallRequest
	GetCallerNumber() *string
	SetCustomerLineCode(v string) *LlmSmartCallRequest
	GetCustomerLineCode() *string
	SetExtension(v string) *LlmSmartCallRequest
	GetExtension() *string
	SetOutId(v string) *LlmSmartCallRequest
	GetOutId() *string
	SetPromptParam(v map[string]interface{}) *LlmSmartCallRequest
	GetPromptParam() map[string]interface{}
	SetSessionTimeout(v int32) *LlmSmartCallRequest
	GetSessionTimeout() *int32
	SetStartWordParam(v map[string]interface{}) *LlmSmartCallRequest
	GetStartWordParam() map[string]interface{}
	SetTtsSpeed(v int32) *LlmSmartCallRequest
	GetTtsSpeed() *int32
	SetTtsVoiceCode(v string) *LlmSmartCallRequest
	GetTtsVoiceCode() *string
	SetTtsVolume(v int32) *LlmSmartCallRequest
	GetTtsVolume() *int32
}

type LlmSmartCallRequest struct {
	// The application code of the large language model. You can view the code on the [Large Model Application Management](https://aiccs.console.aliyun.com/engine/llmApp) page.
	//
	// This parameter is required.
	//
	// example:
	//
	// F32******
	ApplicationCode *string `json:"ApplicationCode,omitempty" xml:"ApplicationCode,omitempty"`
	// The custom business parameters. When you call this API, you can pass custom parameters to the large language model gateway. When the large language model gateway requests the customer model, this parameter is passed to the customer model.
	//
	// - [Model Studio workflow application: Parameter passing](https://www.alibabacloud.com/help/en/model-studio/invoke-workflow-application/#6e644d5a7b3ia). Example: `biz_params = {"city": "Hangzhou"}`
	//
	// - [Model Studio agent application: Pass custom parameters](https://www.alibabacloud.com/help/en/model-studio/call-single-agent-application/#b774db7cdc0aa). Example:
	//
	// `
	//
	// biz_params = {
	//
	//   "user_prompt_params": "{\"city\":\"Beijing\"}"
	//
	// }
	//
	// `
	//
	// example:
	//
	// {"user_prompt_params":"{\"city\":\"Beijing\"}"}
	BizParam map[string]interface{} `json:"BizParam,omitempty" xml:"BizParam,omitempty"`
	// The called number that receives the intelligent outbound call.
	//
	// This parameter is required.
	//
	// example:
	//
	// 137****0000
	CalledNumber *string `json:"CalledNumber,omitempty" xml:"CalledNumber,omitempty"`
	// The caller number. This parameter is required and supports only numbers in the Chinese mainland. Go to the [Real Number Management](https://dyvmsnext.console.aliyun.com/number/list/normal) page of Voice Messaging to view the number.
	//
	// >
	//
	// > - If you use a self-owned line, you must pass the number of the self-owned line.
	//
	// example:
	//
	// 132****2054
	CallerNumber *string `json:"CallerNumber,omitempty" xml:"CallerNumber,omitempty"`
	// The code of the customer-owned line.
	//
	// >
	//
	// > - If you need to use a customer-owned line, contact operations to enable this feature. After the customer-owned line is approved, a line code is returned. If no code is returned, do not specify a value.
	//
	// example:
	//
	// SELF_xxxxx_A_NET
	CustomerLineCode *string `json:"CustomerLineCode,omitempty" xml:"CustomerLineCode,omitempty"`
	// The extension number of the X number, which cannot exceed 5 digits.
	//
	// 	Notice: This parameter is required only in AXN extension number mode. If no extension number exists, do not specify this parameter.
	//
	// example:
	//
	// 123
	Extension *string `json:"Extension,omitempty" xml:"Extension,omitempty"`
	// The ID reserved for the caller. This ID is returned to the caller in the receipt message and passed to the customer model when the large language model gateway requests the customer model. The length ranges from 1 to 15 bytes.
	//
	// example:
	//
	// 222356****
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The prompt variables. Go to the [Large Model Application Management](https://aiccs.console.aliyun.com/engine/llmApp) page and click Details to view the prompt variables that you created.
	//
	// example:
	//
	// {
	//
	//   "style": "gentle"
	//
	// }
	PromptParam map[string]interface{} `json:"PromptParam,omitempty" xml:"PromptParam,omitempty"`
	// The maximum call duration. The call is automatically disconnected after the timeout period. Unit: seconds.
	//
	// >
	//
	// >- Maximum value: 3600.
	//
	// >- Minimum value: 600.
	//
	// example:
	//
	// 1200
	SessionTimeout *int32 `json:"SessionTimeout,omitempty" xml:"SessionTimeout,omitempty"`
	// The greeting variables. Go to the [Large Model Application Management](https://aiccs.console.aliyun.com/engine/llmApp) page and click Details to view the greeting variables of the large language model that you created.
	//
	// example:
	//
	// {
	//
	//   "name": "Xiao Ming",
	//
	//   "address": "Hangzhou, Zhejiang"
	//
	// }
	StartWordParam map[string]interface{} `json:"StartWordParam,omitempty" xml:"StartWordParam,omitempty"`
	// The speech rate for TTS playback.
	//
	// >
	//
	// > - Valid values: -200 to 200. Default value: 0.
	//
	// > - If you do not specify a value, the speech rate configured for the large language model application is used by default.
	//
	// example:
	//
	// 50
	TtsSpeed *int32 `json:"TtsSpeed,omitempty" xml:"TtsSpeed,omitempty"`
	// The voice code for TTS playback.
	//
	// >
	//
	// > - If you do not specify a value, the voice code configured for the large language model application is used by default.
	//
	// > - You can call the [ListAvailableTts](https://help.aliyun.com/document_detail/2926668.html) operation to query all voice codes.
	//
	// example:
	//
	// V65******
	TtsVoiceCode *string `json:"TtsVoiceCode,omitempty" xml:"TtsVoiceCode,omitempty"`
	// The volume for TTS playback.
	//
	// >
	//
	// > - Valid values: 0 to 100. Default value: 0.
	//
	// > - If you do not specify a value, the volume configured for the large language model application is used by default.
	//
	// example:
	//
	// 10
	TtsVolume *int32 `json:"TtsVolume,omitempty" xml:"TtsVolume,omitempty"`
}

func (s LlmSmartCallRequest) String() string {
	return dara.Prettify(s)
}

func (s LlmSmartCallRequest) GoString() string {
	return s.String()
}

func (s *LlmSmartCallRequest) GetApplicationCode() *string {
	return s.ApplicationCode
}

func (s *LlmSmartCallRequest) GetBizParam() map[string]interface{} {
	return s.BizParam
}

func (s *LlmSmartCallRequest) GetCalledNumber() *string {
	return s.CalledNumber
}

func (s *LlmSmartCallRequest) GetCallerNumber() *string {
	return s.CallerNumber
}

func (s *LlmSmartCallRequest) GetCustomerLineCode() *string {
	return s.CustomerLineCode
}

func (s *LlmSmartCallRequest) GetExtension() *string {
	return s.Extension
}

func (s *LlmSmartCallRequest) GetOutId() *string {
	return s.OutId
}

func (s *LlmSmartCallRequest) GetPromptParam() map[string]interface{} {
	return s.PromptParam
}

func (s *LlmSmartCallRequest) GetSessionTimeout() *int32 {
	return s.SessionTimeout
}

func (s *LlmSmartCallRequest) GetStartWordParam() map[string]interface{} {
	return s.StartWordParam
}

func (s *LlmSmartCallRequest) GetTtsSpeed() *int32 {
	return s.TtsSpeed
}

func (s *LlmSmartCallRequest) GetTtsVoiceCode() *string {
	return s.TtsVoiceCode
}

func (s *LlmSmartCallRequest) GetTtsVolume() *int32 {
	return s.TtsVolume
}

func (s *LlmSmartCallRequest) SetApplicationCode(v string) *LlmSmartCallRequest {
	s.ApplicationCode = &v
	return s
}

func (s *LlmSmartCallRequest) SetBizParam(v map[string]interface{}) *LlmSmartCallRequest {
	s.BizParam = v
	return s
}

func (s *LlmSmartCallRequest) SetCalledNumber(v string) *LlmSmartCallRequest {
	s.CalledNumber = &v
	return s
}

func (s *LlmSmartCallRequest) SetCallerNumber(v string) *LlmSmartCallRequest {
	s.CallerNumber = &v
	return s
}

func (s *LlmSmartCallRequest) SetCustomerLineCode(v string) *LlmSmartCallRequest {
	s.CustomerLineCode = &v
	return s
}

func (s *LlmSmartCallRequest) SetExtension(v string) *LlmSmartCallRequest {
	s.Extension = &v
	return s
}

func (s *LlmSmartCallRequest) SetOutId(v string) *LlmSmartCallRequest {
	s.OutId = &v
	return s
}

func (s *LlmSmartCallRequest) SetPromptParam(v map[string]interface{}) *LlmSmartCallRequest {
	s.PromptParam = v
	return s
}

func (s *LlmSmartCallRequest) SetSessionTimeout(v int32) *LlmSmartCallRequest {
	s.SessionTimeout = &v
	return s
}

func (s *LlmSmartCallRequest) SetStartWordParam(v map[string]interface{}) *LlmSmartCallRequest {
	s.StartWordParam = v
	return s
}

func (s *LlmSmartCallRequest) SetTtsSpeed(v int32) *LlmSmartCallRequest {
	s.TtsSpeed = &v
	return s
}

func (s *LlmSmartCallRequest) SetTtsVoiceCode(v string) *LlmSmartCallRequest {
	s.TtsVoiceCode = &v
	return s
}

func (s *LlmSmartCallRequest) SetTtsVolume(v int32) *LlmSmartCallRequest {
	s.TtsVolume = &v
	return s
}

func (s *LlmSmartCallRequest) Validate() error {
	return dara.Validate(s)
}
