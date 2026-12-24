// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iContextualAnswerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFiles(v []*ContextualFile) *ContextualAnswerRequest
	GetFiles() []*ContextualFile
	SetMessages(v []*ContextualMessage) *ContextualAnswerRequest
	GetMessages() []*ContextualMessage
	SetProjectName(v string) *ContextualAnswerRequest
	GetProjectName() *string
}

type ContextualAnswerRequest struct {
	// The file content involved in the current Q&A. Use the response of the ContextualRetrieval operation as the input parameter.
	Files []*ContextualFile `json:"Files,omitempty" xml:"Files,omitempty" type:"Repeated"`
	// The conversation history and tool calling history. The latest message is at the end (index n-1), and the oldest message is at the beginning (index 0). The messages must be in user-assistant pairs, with a total of 2*n+1 messages, and the length of the latest question cannot exceed 1,000 characters. The conversation history is limited to 100 messages.
	//
	// This parameter is required.
	Messages []*ContextualMessage `json:"Messages,omitempty" xml:"Messages,omitempty" type:"Repeated"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://www.alibabacloud.com/help/en/imm/getting-started/create-a-project-1).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
}

func (s ContextualAnswerRequest) String() string {
	return dara.Prettify(s)
}

func (s ContextualAnswerRequest) GoString() string {
	return s.String()
}

func (s *ContextualAnswerRequest) GetFiles() []*ContextualFile {
	return s.Files
}

func (s *ContextualAnswerRequest) GetMessages() []*ContextualMessage {
	return s.Messages
}

func (s *ContextualAnswerRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ContextualAnswerRequest) SetFiles(v []*ContextualFile) *ContextualAnswerRequest {
	s.Files = v
	return s
}

func (s *ContextualAnswerRequest) SetMessages(v []*ContextualMessage) *ContextualAnswerRequest {
	s.Messages = v
	return s
}

func (s *ContextualAnswerRequest) SetProjectName(v string) *ContextualAnswerRequest {
	s.ProjectName = &v
	return s
}

func (s *ContextualAnswerRequest) Validate() error {
	if s.Files != nil {
		for _, item := range s.Files {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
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
