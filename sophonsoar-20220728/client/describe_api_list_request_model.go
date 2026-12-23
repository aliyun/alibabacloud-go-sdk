// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeApiListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeApiListRequest
	GetLang() *string
	SetRoleFor(v string) *DescribeApiListRequest
	GetRoleFor() *string
	SetRoleType(v string) *DescribeApiListRequest
	GetRoleType() *string
}

type DescribeApiListRequest struct {
	// The language of the content within the response. Valid values:
	//
	// 	- **zh**: Chinese (default)
	//
	// 	- **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// example:
	//
	// 113091674488****
	RoleFor *string `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// example:
	//
	// 0
	RoleType *string `json:"RoleType,omitempty" xml:"RoleType,omitempty"`
}

func (s DescribeApiListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeApiListRequest) GoString() string {
	return s.String()
}

func (s *DescribeApiListRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeApiListRequest) GetRoleFor() *string {
	return s.RoleFor
}

func (s *DescribeApiListRequest) GetRoleType() *string {
	return s.RoleType
}

func (s *DescribeApiListRequest) SetLang(v string) *DescribeApiListRequest {
	s.Lang = &v
	return s
}

func (s *DescribeApiListRequest) SetRoleFor(v string) *DescribeApiListRequest {
	s.RoleFor = &v
	return s
}

func (s *DescribeApiListRequest) SetRoleType(v string) *DescribeApiListRequest {
	s.RoleType = &v
	return s
}

func (s *DescribeApiListRequest) Validate() error {
	return dara.Validate(s)
}
