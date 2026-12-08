// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateAgentFileDownloadLinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSessionId(v string) *GenerateAgentFileDownloadLinkRequest
	GetSessionId() *string
}

type GenerateAgentFileDownloadLinkRequest struct {
	// The session ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// sess_00***i62s
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s GenerateAgentFileDownloadLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateAgentFileDownloadLinkRequest) GoString() string {
	return s.String()
}

func (s *GenerateAgentFileDownloadLinkRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *GenerateAgentFileDownloadLinkRequest) SetSessionId(v string) *GenerateAgentFileDownloadLinkRequest {
	s.SessionId = &v
	return s
}

func (s *GenerateAgentFileDownloadLinkRequest) Validate() error {
	return dara.Validate(s)
}
