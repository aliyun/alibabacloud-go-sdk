// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *SddpListRegionRequest
	GetLang() *string
}

type SddpListRegionRequest struct {
	// The language of the localizable text in the response. Common values are zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpListRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpListRegionRequest) GoString() string {
	return s.String()
}

func (s *SddpListRegionRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpListRegionRequest) SetLang(v string) *SddpListRegionRequest {
	s.Lang = &v
	return s
}

func (s *SddpListRegionRequest) Validate() error {
	return dara.Validate(s)
}
