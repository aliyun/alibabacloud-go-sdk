// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetResolveGitConflictResultHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *GetResolveGitConflictResultHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *GetResolveGitConflictResultHeaders
	GetWorkspace() *string
}

type GetResolveGitConflictResultHeaders struct {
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

func (s GetResolveGitConflictResultHeaders) String() string {
	return dara.Prettify(s)
}

func (s GetResolveGitConflictResultHeaders) GoString() string {
	return s.String()
}

func (s *GetResolveGitConflictResultHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *GetResolveGitConflictResultHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetResolveGitConflictResultHeaders) SetCommonHeaders(v map[string]*string) *GetResolveGitConflictResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetResolveGitConflictResultHeaders) SetWorkspace(v string) *GetResolveGitConflictResultHeaders {
	s.Workspace = &v
	return s
}

func (s *GetResolveGitConflictResultHeaders) Validate() error {
	return dara.Validate(s)
}
