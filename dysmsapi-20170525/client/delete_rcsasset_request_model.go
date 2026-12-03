// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRCSAssetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetCode(v string) *DeleteRCSAssetRequest
	GetAssetCode() *string
	SetSignName(v string) *DeleteRCSAssetRequest
	GetSignName() *string
}

type DeleteRCSAssetRequest struct {
	// The asset code. This parameter is required and can be up to 64 characters in length. The asset code is returned when you call the CreateRCSAsset operation to create an asset.
	//
	// This parameter is required.
	//
	// example:
	//
	// ASSET_1721932656000a1b2c3
	AssetCode *string `json:"AssetCode,omitempty" xml:"AssetCode,omitempty"`
	// The signature name. This parameter is required and can be up to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
}

func (s DeleteRCSAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteRCSAssetRequest) GoString() string {
	return s.String()
}

func (s *DeleteRCSAssetRequest) GetAssetCode() *string {
	return s.AssetCode
}

func (s *DeleteRCSAssetRequest) GetSignName() *string {
	return s.SignName
}

func (s *DeleteRCSAssetRequest) SetAssetCode(v string) *DeleteRCSAssetRequest {
	s.AssetCode = &v
	return s
}

func (s *DeleteRCSAssetRequest) SetSignName(v string) *DeleteRCSAssetRequest {
	s.SignName = &v
	return s
}

func (s *DeleteRCSAssetRequest) Validate() error {
	return dara.Validate(s)
}
