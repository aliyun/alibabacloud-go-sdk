// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSAssetDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetCode(v string) *QueryRCSAssetDetailRequest
	GetAssetCode() *string
	SetSignName(v string) *QueryRCSAssetDetailRequest
	GetSignName() *string
}

type QueryRCSAssetDetailRequest struct {
	// The asset code. This parameter is required and can be up to 64 characters in length. This code is returned when you create an asset by calling the CreateRCSAsset operation.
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
	// Chinese name example
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
}

func (s QueryRCSAssetDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetDetailRequest) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetDetailRequest) GetAssetCode() *string {
	return s.AssetCode
}

func (s *QueryRCSAssetDetailRequest) GetSignName() *string {
	return s.SignName
}

func (s *QueryRCSAssetDetailRequest) SetAssetCode(v string) *QueryRCSAssetDetailRequest {
	s.AssetCode = &v
	return s
}

func (s *QueryRCSAssetDetailRequest) SetSignName(v string) *QueryRCSAssetDetailRequest {
	s.SignName = &v
	return s
}

func (s *QueryRCSAssetDetailRequest) Validate() error {
	return dara.Validate(s)
}
