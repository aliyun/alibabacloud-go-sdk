// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAudioAppShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppName(v string) *CreateAudioAppShrinkRequest
	GetAppName() *string
	SetModelConfigShrink(v string) *CreateAudioAppShrinkRequest
	GetModelConfigShrink() *string
	SetPrompt(v string) *CreateAudioAppShrinkRequest
	GetPrompt() *string
	SetWorkspaceId(v string) *CreateAudioAppShrinkRequest
	GetWorkspaceId() *string
}

type CreateAudioAppShrinkRequest struct {
	AppName           *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	ModelConfigShrink *string `json:"ModelConfig,omitempty" xml:"ModelConfig,omitempty"`
	Prompt            *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// example:
	//
	// llm-xxx
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CreateAudioAppShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAudioAppShrinkRequest) GetAppName() *string {
	return s.AppName
}

func (s *CreateAudioAppShrinkRequest) GetModelConfigShrink() *string {
	return s.ModelConfigShrink
}

func (s *CreateAudioAppShrinkRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateAudioAppShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateAudioAppShrinkRequest) SetAppName(v string) *CreateAudioAppShrinkRequest {
	s.AppName = &v
	return s
}

func (s *CreateAudioAppShrinkRequest) SetModelConfigShrink(v string) *CreateAudioAppShrinkRequest {
	s.ModelConfigShrink = &v
	return s
}

func (s *CreateAudioAppShrinkRequest) SetPrompt(v string) *CreateAudioAppShrinkRequest {
	s.Prompt = &v
	return s
}

func (s *CreateAudioAppShrinkRequest) SetWorkspaceId(v string) *CreateAudioAppShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateAudioAppShrinkRequest) Validate() error {
	return dara.Validate(s)
}
