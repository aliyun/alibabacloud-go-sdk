// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveGitConflictAsyncHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ResolveGitConflictAsyncHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *ResolveGitConflictAsyncHeaders
	GetWorkspace() *string
}

type ResolveGitConflictAsyncHeaders struct {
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

func (s ResolveGitConflictAsyncHeaders) String() string {
	return dara.Prettify(s)
}

func (s ResolveGitConflictAsyncHeaders) GoString() string {
	return s.String()
}

func (s *ResolveGitConflictAsyncHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ResolveGitConflictAsyncHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *ResolveGitConflictAsyncHeaders) SetCommonHeaders(v map[string]*string) *ResolveGitConflictAsyncHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ResolveGitConflictAsyncHeaders) SetWorkspace(v string) *ResolveGitConflictAsyncHeaders {
	s.Workspace = &v
	return s
}

func (s *ResolveGitConflictAsyncHeaders) Validate() error {
	return dara.Validate(s)
}
