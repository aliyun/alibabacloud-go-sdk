// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAudioAppAndBindingShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *UpdateAudioAppAndBindingShrinkRequest
	GetAppId() *string
	SetAppName(v string) *UpdateAudioAppAndBindingShrinkRequest
	GetAppName() *string
	SetModelConfigShrink(v string) *UpdateAudioAppAndBindingShrinkRequest
	GetModelConfigShrink() *string
	SetPrompt(v string) *UpdateAudioAppAndBindingShrinkRequest
	GetPrompt() *string
	SetWorkspaceId(v string) *UpdateAudioAppAndBindingShrinkRequest
	GetWorkspaceId() *string
}

type UpdateAudioAppAndBindingShrinkRequest struct {
	AppId             *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	AppName           *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	ModelConfigShrink *string `json:"ModelConfig,omitempty" xml:"ModelConfig,omitempty"`
	Prompt            *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	WorkspaceId       *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s UpdateAudioAppAndBindingShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingShrinkRequest) GetAppId() *string {
	return s.AppId
}

func (s *UpdateAudioAppAndBindingShrinkRequest) GetAppName() *string {
	return s.AppName
}

func (s *UpdateAudioAppAndBindingShrinkRequest) GetModelConfigShrink() *string {
	return s.ModelConfigShrink
}

func (s *UpdateAudioAppAndBindingShrinkRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *UpdateAudioAppAndBindingShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateAudioAppAndBindingShrinkRequest) SetAppId(v string) *UpdateAudioAppAndBindingShrinkRequest {
	s.AppId = &v
	return s
}

func (s *UpdateAudioAppAndBindingShrinkRequest) SetAppName(v string) *UpdateAudioAppAndBindingShrinkRequest {
	s.AppName = &v
	return s
}

func (s *UpdateAudioAppAndBindingShrinkRequest) SetModelConfigShrink(v string) *UpdateAudioAppAndBindingShrinkRequest {
	s.ModelConfigShrink = &v
	return s
}

func (s *UpdateAudioAppAndBindingShrinkRequest) SetPrompt(v string) *UpdateAudioAppAndBindingShrinkRequest {
	s.Prompt = &v
	return s
}

func (s *UpdateAudioAppAndBindingShrinkRequest) SetWorkspaceId(v string) *UpdateAudioAppAndBindingShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateAudioAppAndBindingShrinkRequest) Validate() error {
	return dara.Validate(s)
}
