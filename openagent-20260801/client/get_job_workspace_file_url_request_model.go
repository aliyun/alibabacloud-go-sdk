// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobWorkspaceFileUrlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPath(v string) *GetJobWorkspaceFileUrlRequest
	GetPath() *string
}

type GetJobWorkspaceFileUrlRequest struct {
	// The relative path of the artifact file to be downloaded in the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// output/report.md
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s GetJobWorkspaceFileUrlRequest) String() string {
	return dara.Prettify(s)
}

func (s GetJobWorkspaceFileUrlRequest) GoString() string {
	return s.String()
}

func (s *GetJobWorkspaceFileUrlRequest) GetPath() *string {
	return s.Path
}

func (s *GetJobWorkspaceFileUrlRequest) SetPath(v string) *GetJobWorkspaceFileUrlRequest {
	s.Path = &v
	return s
}

func (s *GetJobWorkspaceFileUrlRequest) Validate() error {
	return dara.Validate(s)
}
