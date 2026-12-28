// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *SddpGetTemplateRequest
	GetLang() *string
}

type SddpGetTemplateRequest struct {
	// The language of the localizable text in the response. Common values include zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpGetTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpGetTemplateRequest) GoString() string {
	return s.String()
}

func (s *SddpGetTemplateRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpGetTemplateRequest) SetLang(v string) *SddpGetTemplateRequest {
	s.Lang = &v
	return s
}

func (s *SddpGetTemplateRequest) Validate() error {
	return dara.Validate(s)
}
