// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetArtifactRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArtifactPath(v string) *GetArtifactRequest
	GetArtifactPath() *string
}

type GetArtifactRequest struct {
	// The path of the artifact file to download relative to the root directory of the digital worker files, including the file name. Use a forward slash (/) to separate multiple directory levels. The path cannot start with a forward slash (/) or contain two consecutive periods (..).
	//
	// This parameter is required.
	//
	// example:
	//
	// reports/a.txt
	ArtifactPath *string `json:"artifactPath,omitempty" xml:"artifactPath,omitempty"`
}

func (s GetArtifactRequest) String() string {
	return dara.Prettify(s)
}

func (s GetArtifactRequest) GoString() string {
	return s.String()
}

func (s *GetArtifactRequest) GetArtifactPath() *string {
	return s.ArtifactPath
}

func (s *GetArtifactRequest) SetArtifactPath(v string) *GetArtifactRequest {
	s.ArtifactPath = &v
	return s
}

func (s *GetArtifactRequest) Validate() error {
	return dara.Validate(s)
}
