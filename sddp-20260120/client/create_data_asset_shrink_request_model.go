// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataAssetShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataAssetListShrink(v string) *CreateDataAssetShrinkRequest
	GetDataAssetListShrink() *string
	SetLang(v string) *CreateDataAssetShrinkRequest
	GetLang() *string
}

type CreateDataAssetShrinkRequest struct {
	// The list of data assets to be authorized. The list must contain at least one item. Each item must provide `InstanceId` and specify the asset type by using `ProductCode` or `ProductId`.
	DataAssetListShrink *string `json:"DataAssetList,omitempty" xml:"DataAssetList,omitempty"`
	// The language code used in the request. Example for Simplified Chinese: `zh_cn`.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s CreateDataAssetShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDataAssetShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateDataAssetShrinkRequest) GetDataAssetListShrink() *string {
	return s.DataAssetListShrink
}

func (s *CreateDataAssetShrinkRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateDataAssetShrinkRequest) SetDataAssetListShrink(v string) *CreateDataAssetShrinkRequest {
	s.DataAssetListShrink = &v
	return s
}

func (s *CreateDataAssetShrinkRequest) SetLang(v string) *CreateDataAssetShrinkRequest {
	s.Lang = &v
	return s
}

func (s *CreateDataAssetShrinkRequest) Validate() error {
	return dara.Validate(s)
}
