// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomRoleHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *DeleteCustomRoleHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *DeleteCustomRoleHeaders
	GetWorkspace() *string
}

type DeleteCustomRoleHeaders struct {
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

func (s DeleteCustomRoleHeaders) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomRoleHeaders) GoString() string {
	return s.String()
}

func (s *DeleteCustomRoleHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *DeleteCustomRoleHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *DeleteCustomRoleHeaders) SetCommonHeaders(v map[string]*string) *DeleteCustomRoleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DeleteCustomRoleHeaders) SetWorkspace(v string) *DeleteCustomRoleHeaders {
	s.Workspace = &v
	return s
}

func (s *DeleteCustomRoleHeaders) Validate() error {
	return dara.Validate(s)
}
