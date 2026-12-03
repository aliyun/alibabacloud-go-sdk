// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitStatusAsyncHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *GetGitStatusAsyncHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *GetGitStatusAsyncHeaders
	GetWorkspace() *string
}

type GetGitStatusAsyncHeaders struct {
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

func (s GetGitStatusAsyncHeaders) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusAsyncHeaders) GoString() string {
	return s.String()
}

func (s *GetGitStatusAsyncHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *GetGitStatusAsyncHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetGitStatusAsyncHeaders) SetCommonHeaders(v map[string]*string) *GetGitStatusAsyncHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetGitStatusAsyncHeaders) SetWorkspace(v string) *GetGitStatusAsyncHeaders {
	s.Workspace = &v
	return s
}

func (s *GetGitStatusAsyncHeaders) Validate() error {
	return dara.Validate(s)
}
