// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomRolesHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ListCustomRolesHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *ListCustomRolesHeaders
	GetWorkspace() *string
}

type ListCustomRolesHeaders struct {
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

func (s ListCustomRolesHeaders) String() string {
	return dara.Prettify(s)
}

func (s ListCustomRolesHeaders) GoString() string {
	return s.String()
}

func (s *ListCustomRolesHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ListCustomRolesHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListCustomRolesHeaders) SetCommonHeaders(v map[string]*string) *ListCustomRolesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListCustomRolesHeaders) SetWorkspace(v string) *ListCustomRolesHeaders {
	s.Workspace = &v
	return s
}

func (s *ListCustomRolesHeaders) Validate() error {
	return dara.Validate(s)
}
