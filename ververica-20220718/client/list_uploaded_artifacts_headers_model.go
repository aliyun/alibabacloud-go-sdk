// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadedArtifactsHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ListUploadedArtifactsHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *ListUploadedArtifactsHeaders
	GetWorkspace() *string
}

type ListUploadedArtifactsHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// a9c3a20210af000
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListUploadedArtifactsHeaders) String() string {
	return dara.Prettify(s)
}

func (s ListUploadedArtifactsHeaders) GoString() string {
	return s.String()
}

func (s *ListUploadedArtifactsHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ListUploadedArtifactsHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListUploadedArtifactsHeaders) SetCommonHeaders(v map[string]*string) *ListUploadedArtifactsHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListUploadedArtifactsHeaders) SetWorkspace(v string) *ListUploadedArtifactsHeaders {
	s.Workspace = &v
	return s
}

func (s *ListUploadedArtifactsHeaders) Validate() error {
	return dara.Validate(s)
}
