// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpCreateServiceLinkedRoleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *SddpCreateServiceLinkedRoleRequest
	GetLang() *string
}

type SddpCreateServiceLinkedRoleRequest struct {
	// The language of the localizable text in the response. Common values include zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpCreateServiceLinkedRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpCreateServiceLinkedRoleRequest) GoString() string {
	return s.String()
}

func (s *SddpCreateServiceLinkedRoleRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpCreateServiceLinkedRoleRequest) SetLang(v string) *SddpCreateServiceLinkedRoleRequest {
	s.Lang = &v
	return s
}

func (s *SddpCreateServiceLinkedRoleRequest) Validate() error {
	return dara.Validate(s)
}
