// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieArtifactUploadTokenRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArtifactPath(v string) *CreateLoopieArtifactUploadTokenRequest
	GetArtifactPath() *string
	SetName(v string) *CreateLoopieArtifactUploadTokenRequest
	GetName() *string
}

type CreateLoopieArtifactUploadTokenRequest struct {
	// The upload directory. If you leave this parameter empty, the default directory is used. If you specify a value, it must start with upload/ and end with /. The maximum length of the path is 1024 bytes.
	//
	// example:
	//
	// upload/
	ArtifactPath *string `json:"artifactPath,omitempty" xml:"artifactPath,omitempty"`
	// The business name of the Loopie assistant. Set this parameter to agentloop_bot.
	//
	// This parameter is required.
	//
	// example:
	//
	// agentloop_bot
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s CreateLoopieArtifactUploadTokenRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieArtifactUploadTokenRequest) GoString() string {
	return s.String()
}

func (s *CreateLoopieArtifactUploadTokenRequest) GetArtifactPath() *string {
	return s.ArtifactPath
}

func (s *CreateLoopieArtifactUploadTokenRequest) GetName() *string {
	return s.Name
}

func (s *CreateLoopieArtifactUploadTokenRequest) SetArtifactPath(v string) *CreateLoopieArtifactUploadTokenRequest {
	s.ArtifactPath = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenRequest) SetName(v string) *CreateLoopieArtifactUploadTokenRequest {
	s.Name = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenRequest) Validate() error {
	return dara.Validate(s)
}
