// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomRoleHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *CreateCustomRoleHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *CreateCustomRoleHeaders
	GetWorkspace() *string
}

type CreateCustomRoleHeaders struct {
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

func (s CreateCustomRoleHeaders) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomRoleHeaders) GoString() string {
	return s.String()
}

func (s *CreateCustomRoleHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *CreateCustomRoleHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateCustomRoleHeaders) SetCommonHeaders(v map[string]*string) *CreateCustomRoleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *CreateCustomRoleHeaders) SetWorkspace(v string) *CreateCustomRoleHeaders {
	s.Workspace = &v
	return s
}

func (s *CreateCustomRoleHeaders) Validate() error {
	return dara.Validate(s)
}
