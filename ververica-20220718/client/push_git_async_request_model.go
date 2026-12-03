// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPushGitAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommitMessage(v string) *PushGitAsyncRequest
	GetCommitMessage() *string
}

type PushGitAsyncRequest struct {
	// The commit message.
	//
	// This parameter is required.
	//
	// example:
	//
	// Update job SQL script
	CommitMessage *string `json:"commitMessage,omitempty" xml:"commitMessage,omitempty"`
}

func (s PushGitAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s PushGitAsyncRequest) GoString() string {
	return s.String()
}

func (s *PushGitAsyncRequest) GetCommitMessage() *string {
	return s.CommitMessage
}

func (s *PushGitAsyncRequest) SetCommitMessage(v string) *PushGitAsyncRequest {
	s.CommitMessage = &v
	return s
}

func (s *PushGitAsyncRequest) Validate() error {
	return dara.Validate(s)
}
