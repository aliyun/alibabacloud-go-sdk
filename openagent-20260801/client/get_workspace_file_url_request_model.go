// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceFileUrlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPath(v string) *GetWorkspaceFileUrlRequest
	GetPath() *string
}

type GetWorkspaceFileUrlRequest struct {
	// The relative path of the file to download in the workspace. This value is obtained from the files[].path field returned by the file list API operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// output/report.md
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s GetWorkspaceFileUrlRequest) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceFileUrlRequest) GoString() string {
	return s.String()
}

func (s *GetWorkspaceFileUrlRequest) GetPath() *string {
	return s.Path
}

func (s *GetWorkspaceFileUrlRequest) SetPath(v string) *GetWorkspaceFileUrlRequest {
	s.Path = &v
	return s
}

func (s *GetWorkspaceFileUrlRequest) Validate() error {
	return dara.Validate(s)
}
