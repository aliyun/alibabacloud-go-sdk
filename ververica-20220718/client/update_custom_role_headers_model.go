// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCustomRoleHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *UpdateCustomRoleHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *UpdateCustomRoleHeaders
	GetWorkspace() *string
}

type UpdateCustomRoleHeaders struct {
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

func (s UpdateCustomRoleHeaders) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomRoleHeaders) GoString() string {
	return s.String()
}

func (s *UpdateCustomRoleHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *UpdateCustomRoleHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateCustomRoleHeaders) SetCommonHeaders(v map[string]*string) *UpdateCustomRoleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *UpdateCustomRoleHeaders) SetWorkspace(v string) *UpdateCustomRoleHeaders {
	s.Workspace = &v
	return s
}

func (s *UpdateCustomRoleHeaders) Validate() error {
	return dara.Validate(s)
}
