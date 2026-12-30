// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubtitleUploadCredentialRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAPIKey(v string) *GetSubtitleUploadCredentialRequest
	GetAPIKey() *string
	SetTaskId(v string) *GetSubtitleUploadCredentialRequest
	GetTaskId() *string
}

type GetSubtitleUploadCredentialRequest struct {
	// The API key that serves as the identity of member accounts. You can obtain it from the Ruiyibao console.
	//
	// example:
	//
	// sk-2***s
	APIKey *string `json:"APIKey,omitempty" xml:"APIKey,omitempty"`
	// The task ID.
	//
	// - TaskId is returned after you submit a SubmitTranslationTask task.
	//
	// This parameter is required.
	//
	// example:
	//
	// hNO356bunWkIigoz
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetSubtitleUploadCredentialRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSubtitleUploadCredentialRequest) GoString() string {
	return s.String()
}

func (s *GetSubtitleUploadCredentialRequest) GetAPIKey() *string {
	return s.APIKey
}

func (s *GetSubtitleUploadCredentialRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetSubtitleUploadCredentialRequest) SetAPIKey(v string) *GetSubtitleUploadCredentialRequest {
	s.APIKey = &v
	return s
}

func (s *GetSubtitleUploadCredentialRequest) SetTaskId(v string) *GetSubtitleUploadCredentialRequest {
	s.TaskId = &v
	return s
}

func (s *GetSubtitleUploadCredentialRequest) Validate() error {
	return dara.Validate(s)
}
