// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPullGitResultHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *GetPullGitResultHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *GetPullGitResultHeaders
	GetWorkspace() *string
}

type GetPullGitResultHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// a14bd5d90a****
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetPullGitResultHeaders) String() string {
	return dara.Prettify(s)
}

func (s GetPullGitResultHeaders) GoString() string {
	return s.String()
}

func (s *GetPullGitResultHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *GetPullGitResultHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetPullGitResultHeaders) SetCommonHeaders(v map[string]*string) *GetPullGitResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetPullGitResultHeaders) SetWorkspace(v string) *GetPullGitResultHeaders {
	s.Workspace = &v
	return s
}

func (s *GetPullGitResultHeaders) Validate() error {
	return dara.Validate(s)
}
