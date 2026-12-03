// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPullGitAsyncHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *PullGitAsyncHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *PullGitAsyncHeaders
	GetWorkspace() *string
}

type PullGitAsyncHeaders struct {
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

func (s PullGitAsyncHeaders) String() string {
	return dara.Prettify(s)
}

func (s PullGitAsyncHeaders) GoString() string {
	return s.String()
}

func (s *PullGitAsyncHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *PullGitAsyncHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *PullGitAsyncHeaders) SetCommonHeaders(v map[string]*string) *PullGitAsyncHeaders {
	s.CommonHeaders = v
	return s
}

func (s *PullGitAsyncHeaders) SetWorkspace(v string) *PullGitAsyncHeaders {
	s.Workspace = &v
	return s
}

func (s *PullGitAsyncHeaders) Validate() error {
	return dara.Validate(s)
}
