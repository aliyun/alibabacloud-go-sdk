// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iContextualAnswerShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilesShrink(v string) *ContextualAnswerShrinkRequest
	GetFilesShrink() *string
	SetMessagesShrink(v string) *ContextualAnswerShrinkRequest
	GetMessagesShrink() *string
	SetProjectName(v string) *ContextualAnswerShrinkRequest
	GetProjectName() *string
}

type ContextualAnswerShrinkRequest struct {
	// The file content involved in the current Q&A. Use the response of the ContextualRetrieval operation as the input parameter.
	FilesShrink *string `json:"Files,omitempty" xml:"Files,omitempty"`
	// The conversation history and tool calling history. The latest message is at the end (index n-1), and the oldest message is at the beginning (index 0). The messages must be in user-assistant pairs, with a total of 2*n+1 messages, and the length of the latest question cannot exceed 1,000 characters. The conversation history is limited to 100 messages.
	//
	// This parameter is required.
	MessagesShrink *string `json:"Messages,omitempty" xml:"Messages,omitempty"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://www.alibabacloud.com/help/en/imm/getting-started/create-a-project-1).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
}

func (s ContextualAnswerShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ContextualAnswerShrinkRequest) GoString() string {
	return s.String()
}

func (s *ContextualAnswerShrinkRequest) GetFilesShrink() *string {
	return s.FilesShrink
}

func (s *ContextualAnswerShrinkRequest) GetMessagesShrink() *string {
	return s.MessagesShrink
}

func (s *ContextualAnswerShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ContextualAnswerShrinkRequest) SetFilesShrink(v string) *ContextualAnswerShrinkRequest {
	s.FilesShrink = &v
	return s
}

func (s *ContextualAnswerShrinkRequest) SetMessagesShrink(v string) *ContextualAnswerShrinkRequest {
	s.MessagesShrink = &v
	return s
}

func (s *ContextualAnswerShrinkRequest) SetProjectName(v string) *ContextualAnswerShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *ContextualAnswerShrinkRequest) Validate() error {
	return dara.Validate(s)
}
