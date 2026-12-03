// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPushGitResultHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *GetPushGitResultHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *GetPushGitResultHeaders
	GetWorkspace() *string
}

type GetPushGitResultHeaders struct {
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

func (s GetPushGitResultHeaders) String() string {
	return dara.Prettify(s)
}

func (s GetPushGitResultHeaders) GoString() string {
	return s.String()
}

func (s *GetPushGitResultHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *GetPushGitResultHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetPushGitResultHeaders) SetCommonHeaders(v map[string]*string) *GetPushGitResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetPushGitResultHeaders) SetWorkspace(v string) *GetPushGitResultHeaders {
	s.Workspace = &v
	return s
}

func (s *GetPushGitResultHeaders) Validate() error {
	return dara.Validate(s)
}
