// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomRoleHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *DescribeCustomRoleHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *DescribeCustomRoleHeaders
	GetWorkspace() *string
}

type DescribeCustomRoleHeaders struct {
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

func (s DescribeCustomRoleHeaders) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomRoleHeaders) GoString() string {
	return s.String()
}

func (s *DescribeCustomRoleHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *DescribeCustomRoleHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *DescribeCustomRoleHeaders) SetCommonHeaders(v map[string]*string) *DescribeCustomRoleHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DescribeCustomRoleHeaders) SetWorkspace(v string) *DescribeCustomRoleHeaders {
	s.Workspace = &v
	return s
}

func (s *DescribeCustomRoleHeaders) Validate() error {
	return dara.Validate(s)
}
