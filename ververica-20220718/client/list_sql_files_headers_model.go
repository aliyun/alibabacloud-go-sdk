// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSqlFilesHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ListSqlFilesHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *ListSqlFilesHeaders
	GetWorkspace() *string
}

type ListSqlFilesHeaders struct {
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

func (s ListSqlFilesHeaders) String() string {
	return dara.Prettify(s)
}

func (s ListSqlFilesHeaders) GoString() string {
	return s.String()
}

func (s *ListSqlFilesHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ListSqlFilesHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListSqlFilesHeaders) SetCommonHeaders(v map[string]*string) *ListSqlFilesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListSqlFilesHeaders) SetWorkspace(v string) *ListSqlFilesHeaders {
	s.Workspace = &v
	return s
}

func (s *ListSqlFilesHeaders) Validate() error {
	return dara.Validate(s)
}
