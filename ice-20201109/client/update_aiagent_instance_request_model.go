// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAIAgentInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentConfig(v *AIAgentConfig) *UpdateAIAgentInstanceRequest
	GetAgentConfig() *AIAgentConfig
	SetInstanceId(v string) *UpdateAIAgentInstanceRequest
	GetInstanceId() *string
	SetTemplateConfig(v *AIAgentTemplateConfig) *UpdateAIAgentInstanceRequest
	GetTemplateConfig() *AIAgentTemplateConfig
	SetUserData(v string) *UpdateAIAgentInstanceRequest
	GetUserData() *string
}

type UpdateAIAgentInstanceRequest struct {
	// The agent configuration to be updated. This configuration is merged with the configuration used to start the instance. For more information, see the AIAgentConfig definition. The following parameters in AIAgentTemplateConfig can be updated:
	//
	// - VoiceId
	//
	// - EnableVoiceInterrupt
	//
	// - Greeting
	//
	// - Volume
	//
	// - EnablePushToTalk
	//
	// - UseVoiceprint
	//
	// - BailianAppParams
	AgentConfig *AIAgentConfig `json:"AgentConfig,omitempty" xml:"AgentConfig,omitempty"`
	// The agent instance ID.
	//
	// > The InstanceId is the unique ID returned after the agent instance is successfully started. For more information about the API operations used to start an agent, see [StartAIAgentInstance](https://help.aliyun.com/document_detail/2846201.html) and [GenerateAIAgentCall](https://help.aliyun.com/document_detail/2846209.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 39f8e0bc005e4f309379701645f4****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// Deprecated
	//
	// > **[Deprecated]*	- Agent template configuration. Use the AgentConfig field instead.
	//
	// The agent configuration to be updated. This configuration is merged with the configuration used to start the instance. For more information, see the [AIAgentTemplateConfig](https://help.aliyun.com/document_detail/2846193.html) definition.
	//
	// The following parameters in AIAgentTemplateConfig can be updated:
	//
	// - VoiceId (Voice ID)
	//
	// - EnableVoiceInterrupt (Voice interruption)
	//
	// - Greeting (Greeting)
	//
	// - Volume (Volume)
	//
	// - EnablePushToTalk (Push-to-talk)
	//
	// - UseVoiceprint (Voiceprint)
	//
	// - AsrMaxSilence (Maximum ASR silence duration)
	TemplateConfig *AIAgentTemplateConfig `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// The custom user data.
	//
	// example:
	//
	// {"VoiceId":"xiaoxia"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s UpdateAIAgentInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAIAgentInstanceRequest) GoString() string {
	return s.String()
}

func (s *UpdateAIAgentInstanceRequest) GetAgentConfig() *AIAgentConfig {
	return s.AgentConfig
}

func (s *UpdateAIAgentInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateAIAgentInstanceRequest) GetTemplateConfig() *AIAgentTemplateConfig {
	return s.TemplateConfig
}

func (s *UpdateAIAgentInstanceRequest) GetUserData() *string {
	return s.UserData
}

func (s *UpdateAIAgentInstanceRequest) SetAgentConfig(v *AIAgentConfig) *UpdateAIAgentInstanceRequest {
	s.AgentConfig = v
	return s
}

func (s *UpdateAIAgentInstanceRequest) SetInstanceId(v string) *UpdateAIAgentInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateAIAgentInstanceRequest) SetTemplateConfig(v *AIAgentTemplateConfig) *UpdateAIAgentInstanceRequest {
	s.TemplateConfig = v
	return s
}

func (s *UpdateAIAgentInstanceRequest) SetUserData(v string) *UpdateAIAgentInstanceRequest {
	s.UserData = &v
	return s
}

func (s *UpdateAIAgentInstanceRequest) Validate() error {
	if s.AgentConfig != nil {
		if err := s.AgentConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TemplateConfig != nil {
		if err := s.TemplateConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}
