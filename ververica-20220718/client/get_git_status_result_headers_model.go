// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitStatusResultHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *GetGitStatusResultHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *GetGitStatusResultHeaders
	GetWorkspace() *string
}

type GetGitStatusResultHeaders struct {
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

func (s GetGitStatusResultHeaders) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusResultHeaders) GoString() string {
	return s.String()
}

func (s *GetGitStatusResultHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *GetGitStatusResultHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetGitStatusResultHeaders) SetCommonHeaders(v map[string]*string) *GetGitStatusResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetGitStatusResultHeaders) SetWorkspace(v string) *GetGitStatusResultHeaders {
	s.Workspace = &v
	return s
}

func (s *GetGitStatusResultHeaders) Validate() error {
	return dara.Validate(s)
}
