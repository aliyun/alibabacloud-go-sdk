// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieArtifactDownloadUrlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArtifactPath(v string) *GetLoopieArtifactDownloadUrlRequest
	GetArtifactPath() *string
	SetName(v string) *GetLoopieArtifactDownloadUrlRequest
	GetName() *string
}

type GetLoopieArtifactDownloadUrlRequest struct {
	// The path of the artifact file. Specify a file under threads/{threadId}/ or upload/. The maximum length of the path is 1,024 bytes.
	//
	// This parameter is required.
	//
	// example:
	//
	// threads/thread-abc123/report.md
	ArtifactPath *string `json:"artifactPath,omitempty" xml:"artifactPath,omitempty"`
	// The service name of the Loopie assistant. Set this parameter to agentloop_bot.
	//
	// This parameter is required.
	//
	// example:
	//
	// agentloop_bot
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetLoopieArtifactDownloadUrlRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieArtifactDownloadUrlRequest) GoString() string {
	return s.String()
}

func (s *GetLoopieArtifactDownloadUrlRequest) GetArtifactPath() *string {
	return s.ArtifactPath
}

func (s *GetLoopieArtifactDownloadUrlRequest) GetName() *string {
	return s.Name
}

func (s *GetLoopieArtifactDownloadUrlRequest) SetArtifactPath(v string) *GetLoopieArtifactDownloadUrlRequest {
	s.ArtifactPath = &v
	return s
}

func (s *GetLoopieArtifactDownloadUrlRequest) SetName(v string) *GetLoopieArtifactDownloadUrlRequest {
	s.Name = &v
	return s
}

func (s *GetLoopieArtifactDownloadUrlRequest) Validate() error {
	return dara.Validate(s)
}
