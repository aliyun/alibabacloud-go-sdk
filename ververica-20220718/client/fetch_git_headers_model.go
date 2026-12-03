// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFetchGitHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *FetchGitHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *FetchGitHeaders
	GetWorkspace() *string
}

type FetchGitHeaders struct {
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

func (s FetchGitHeaders) String() string {
	return dara.Prettify(s)
}

func (s FetchGitHeaders) GoString() string {
	return s.String()
}

func (s *FetchGitHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *FetchGitHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *FetchGitHeaders) SetCommonHeaders(v map[string]*string) *FetchGitHeaders {
	s.CommonHeaders = v
	return s
}

func (s *FetchGitHeaders) SetWorkspace(v string) *FetchGitHeaders {
	s.Workspace = &v
	return s
}

func (s *FetchGitHeaders) Validate() error {
	return dara.Validate(s)
}
