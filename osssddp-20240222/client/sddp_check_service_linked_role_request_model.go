// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpCheckServiceLinkedRoleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *SddpCheckServiceLinkedRoleRequest
	GetLang() *string
}

type SddpCheckServiceLinkedRoleRequest struct {
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpCheckServiceLinkedRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpCheckServiceLinkedRoleRequest) GoString() string {
	return s.String()
}

func (s *SddpCheckServiceLinkedRoleRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpCheckServiceLinkedRoleRequest) SetLang(v string) *SddpCheckServiceLinkedRoleRequest {
	s.Lang = &v
	return s
}

func (s *SddpCheckServiceLinkedRoleRequest) Validate() error {
	return dara.Validate(s)
}
