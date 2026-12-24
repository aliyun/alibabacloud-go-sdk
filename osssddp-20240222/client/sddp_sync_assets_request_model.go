// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpSyncAssetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *SddpSyncAssetsRequest
	GetLang() *string
}

type SddpSyncAssetsRequest struct {
	// The language of the localized text in the response. Common values are zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpSyncAssetsRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpSyncAssetsRequest) GoString() string {
	return s.String()
}

func (s *SddpSyncAssetsRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpSyncAssetsRequest) SetLang(v string) *SddpSyncAssetsRequest {
	s.Lang = &v
	return s
}

func (s *SddpSyncAssetsRequest) Validate() error {
	return dara.Validate(s)
}
