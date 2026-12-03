// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPoliciesHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ListPoliciesHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *ListPoliciesHeaders
	GetWorkspace() *string
}

type ListPoliciesHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// a14bd5d90a****
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListPoliciesHeaders) String() string {
	return dara.Prettify(s)
}

func (s ListPoliciesHeaders) GoString() string {
	return s.String()
}

func (s *ListPoliciesHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ListPoliciesHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListPoliciesHeaders) SetCommonHeaders(v map[string]*string) *ListPoliciesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListPoliciesHeaders) SetWorkspace(v string) *ListPoliciesHeaders {
	s.Workspace = &v
	return s
}

func (s *ListPoliciesHeaders) Validate() error {
	return dara.Validate(s)
}
