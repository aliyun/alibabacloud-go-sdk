// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAIAgentVideoAuditTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAIAgentId(v string) *SubmitAIAgentVideoAuditTaskRequest
	GetAIAgentId() *string
	SetAuditInterval(v int32) *SubmitAIAgentVideoAuditTaskRequest
	GetAuditInterval() *int32
	SetCallbackConfig(v *SubmitAIAgentVideoAuditTaskRequestCallbackConfig) *SubmitAIAgentVideoAuditTaskRequest
	GetCallbackConfig() *SubmitAIAgentVideoAuditTaskRequestCallbackConfig
	SetCapturePolicies(v []*SubmitAIAgentVideoAuditTaskRequestCapturePolicies) *SubmitAIAgentVideoAuditTaskRequest
	GetCapturePolicies() []*SubmitAIAgentVideoAuditTaskRequestCapturePolicies
	SetInput(v *SubmitAIAgentVideoAuditTaskRequestInput) *SubmitAIAgentVideoAuditTaskRequest
	GetInput() *SubmitAIAgentVideoAuditTaskRequestInput
	SetUserData(v string) *SubmitAIAgentVideoAuditTaskRequest
	GetUserData() *string
}

type SubmitAIAgentVideoAuditTaskRequest struct {
	// The ID of the AI agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// *******3b3d94abda22******
	AIAgentId *string `json:"AIAgentId,omitempty" xml:"AIAgentId,omitempty"`
	// The moderation interval, in milliseconds. Valid values: 0 to 5000. Default value: 3000. If you set this parameter to 0, all captured frame data specified in CapturePolicies is sent to the large model in the corresponding agent at a time. If you set this parameter to a non-zero value, such as 3000, all captured frame data is sent to the large model in sequence at an interval of 3,000 milliseconds.
	//
	// example:
	//
	// 3000
	AuditInterval *int32 `json:"AuditInterval,omitempty" xml:"AuditInterval,omitempty"`
	// The callback configuration.
	//
	// example:
	//
	// {"Url":"https://yourcallback","Token":"yourtoken"}
	CallbackConfig *SubmitAIAgentVideoAuditTaskRequestCallbackConfig `json:"CallbackConfig,omitempty" xml:"CallbackConfig,omitempty" type:"Struct"`
	// The array of moderation policies. Each policy generates a model result.
	//
	// This parameter is required.
	CapturePolicies []*SubmitAIAgentVideoAuditTaskRequestCapturePolicies `json:"CapturePolicies,omitempty" xml:"CapturePolicies,omitempty" type:"Repeated"`
	// The input file.
	//
	// This parameter is required.
	Input *SubmitAIAgentVideoAuditTaskRequestInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
	// The custom user data.
	//
	// example:
	//
	// {"Custom":"hello"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitAIAgentVideoAuditTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAIAgentVideoAuditTaskRequest) GoString() string {
	return s.String()
}

func (s *SubmitAIAgentVideoAuditTaskRequest) GetAIAgentId() *string {
	return s.AIAgentId
}

func (s *SubmitAIAgentVideoAuditTaskRequest) GetAuditInterval() *int32 {
	return s.AuditInterval
}

func (s *SubmitAIAgentVideoAuditTaskRequest) GetCallbackConfig() *SubmitAIAgentVideoAuditTaskRequestCallbackConfig {
	return s.CallbackConfig
}

func (s *SubmitAIAgentVideoAuditTaskRequest) GetCapturePolicies() []*SubmitAIAgentVideoAuditTaskRequestCapturePolicies {
	return s.CapturePolicies
}

func (s *SubmitAIAgentVideoAuditTaskRequest) GetInput() *SubmitAIAgentVideoAuditTaskRequestInput {
	return s.Input
}

func (s *SubmitAIAgentVideoAuditTaskRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitAIAgentVideoAuditTaskRequest) SetAIAgentId(v string) *SubmitAIAgentVideoAuditTaskRequest {
	s.AIAgentId = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequest) SetAuditInterval(v int32) *SubmitAIAgentVideoAuditTaskRequest {
	s.AuditInterval = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequest) SetCallbackConfig(v *SubmitAIAgentVideoAuditTaskRequestCallbackConfig) *SubmitAIAgentVideoAuditTaskRequest {
	s.CallbackConfig = v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequest) SetCapturePolicies(v []*SubmitAIAgentVideoAuditTaskRequestCapturePolicies) *SubmitAIAgentVideoAuditTaskRequest {
	s.CapturePolicies = v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequest) SetInput(v *SubmitAIAgentVideoAuditTaskRequestInput) *SubmitAIAgentVideoAuditTaskRequest {
	s.Input = v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequest) SetUserData(v string) *SubmitAIAgentVideoAuditTaskRequest {
	s.UserData = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequest) Validate() error {
	if s.CallbackConfig != nil {
		if err := s.CallbackConfig.Validate(); err != nil {
			return err
		}
	}
	if s.CapturePolicies != nil {
		for _, item := range s.CapturePolicies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitAIAgentVideoAuditTaskRequestCallbackConfig struct {
	// The authentication token for the callback.
	//
	// example:
	//
	// Bearer Token
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
	// The URL where you want to receive callback notifications.
	//
	// example:
	//
	// https://yourcallback
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s SubmitAIAgentVideoAuditTaskRequestCallbackConfig) String() string {
	return dara.Prettify(s)
}

func (s SubmitAIAgentVideoAuditTaskRequestCallbackConfig) GoString() string {
	return s.String()
}

func (s *SubmitAIAgentVideoAuditTaskRequestCallbackConfig) GetToken() *string {
	return s.Token
}

func (s *SubmitAIAgentVideoAuditTaskRequestCallbackConfig) GetUrl() *string {
	return s.Url
}

func (s *SubmitAIAgentVideoAuditTaskRequestCallbackConfig) SetToken(v string) *SubmitAIAgentVideoAuditTaskRequestCallbackConfig {
	s.Token = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequestCallbackConfig) SetUrl(v string) *SubmitAIAgentVideoAuditTaskRequestCallbackConfig {
	s.Url = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequestCallbackConfig) Validate() error {
	return dara.Validate(s)
}

type SubmitAIAgentVideoAuditTaskRequestCapturePolicies struct {
	// The duration of a single frame capture, in seconds.
	//
	// example:
	//
	// 10
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The number of frames to capture.
	//
	// example:
	//
	// 2
	FrameCount *int32 `json:"FrameCount,omitempty" xml:"FrameCount,omitempty"`
	// The text parameter used when you call the multimodal large model.
	//
	// example:
	//
	// Please analyze the scene in the video
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// The time when frame capture is triggered, in seconds.
	//
	// example:
	//
	// 0
	StartTime *int32 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s SubmitAIAgentVideoAuditTaskRequestCapturePolicies) String() string {
	return dara.Prettify(s)
}

func (s SubmitAIAgentVideoAuditTaskRequestCapturePolicies) GoString() string {
	return s.String()
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) GetDuration() *int32 {
	return s.Duration
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) GetFrameCount() *int32 {
	return s.FrameCount
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) GetPrompt() *string {
	return s.Prompt
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) GetStartTime() *int32 {
	return s.StartTime
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) SetDuration(v int32) *SubmitAIAgentVideoAuditTaskRequestCapturePolicies {
	s.Duration = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) SetFrameCount(v int32) *SubmitAIAgentVideoAuditTaskRequestCapturePolicies {
	s.FrameCount = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) SetPrompt(v string) *SubmitAIAgentVideoAuditTaskRequestCapturePolicies {
	s.Prompt = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) SetStartTime(v int32) *SubmitAIAgentVideoAuditTaskRequestCapturePolicies {
	s.StartTime = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequestCapturePolicies) Validate() error {
	return dara.Validate(s)
}

type SubmitAIAgentVideoAuditTaskRequestInput struct {
	// The information about the input file. OSS URLs are supported. The URL format is as follows:
	//
	// http(s)://{BucketName}.{Endpoint}/{ObjectName}
	//
	// Only OSS buckets in the same region as the service are supported. For example, the API service in the China (Shanghai) region supports only OSS buckets in the China (Shanghai) region.
	//
	// example:
	//
	// http://my-bucket.oss-cn-shanghai.aliyuncs.com/object-id.mp4
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The input type. Valid values:
	//
	// - OSS: the URL of an OSS file.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitAIAgentVideoAuditTaskRequestInput) String() string {
	return dara.Prettify(s)
}

func (s SubmitAIAgentVideoAuditTaskRequestInput) GoString() string {
	return s.String()
}

func (s *SubmitAIAgentVideoAuditTaskRequestInput) GetMedia() *string {
	return s.Media
}

func (s *SubmitAIAgentVideoAuditTaskRequestInput) GetType() *string {
	return s.Type
}

func (s *SubmitAIAgentVideoAuditTaskRequestInput) SetMedia(v string) *SubmitAIAgentVideoAuditTaskRequestInput {
	s.Media = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequestInput) SetType(v string) *SubmitAIAgentVideoAuditTaskRequestInput {
	s.Type = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskRequestInput) Validate() error {
	return dara.Validate(s)
}
