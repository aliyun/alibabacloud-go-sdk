// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPushGitAsyncHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *PushGitAsyncHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *PushGitAsyncHeaders
	GetWorkspace() *string
}

type PushGitAsyncHeaders struct {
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

func (s PushGitAsyncHeaders) String() string {
	return dara.Prettify(s)
}

func (s PushGitAsyncHeaders) GoString() string {
	return s.String()
}

func (s *PushGitAsyncHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *PushGitAsyncHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *PushGitAsyncHeaders) SetCommonHeaders(v map[string]*string) *PushGitAsyncHeaders {
	s.CommonHeaders = v
	return s
}

func (s *PushGitAsyncHeaders) SetWorkspace(v string) *PushGitAsyncHeaders {
	s.Workspace = &v
	return s
}

func (s *PushGitAsyncHeaders) Validate() error {
	return dara.Validate(s)
}
