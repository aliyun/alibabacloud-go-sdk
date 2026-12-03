// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSAssetListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetCode(v string) *QueryRCSAssetListRequest
	GetAssetCode() *string
	SetExpireStatus(v int64) *QueryRCSAssetListRequest
	GetExpireStatus() *int64
	SetPageNo(v int64) *QueryRCSAssetListRequest
	GetPageNo() *int64
	SetPageSize(v int64) *QueryRCSAssetListRequest
	GetPageSize() *int64
	SetSignName(v string) *QueryRCSAssetListRequest
	GetSignName() *string
}

type QueryRCSAssetListRequest struct {
	// The asset code. This parameter is required and can be up to 64 characters in length. This code is returned when you create an asset by calling the [CreateRCSAsset](~~CreateRCSAsset~~) operation.
	//
	// example:
	//
	// ASSET_1721932656000a1b2c3
	AssetCode *string `json:"AssetCode,omitempty" xml:"AssetCode,omitempty"`
	// The expiration status filter. If this parameter is not specified, all assets are returned. Valid values:
	//
	// - **0**: not expired.
	//
	// - **1**: expired.
	//
	// example:
	//
	// 0
	ExpireStatus *int64 `json:"ExpireStatus,omitempty" xml:"ExpireStatus,omitempty"`
	// The current page number, starting from 1. The value must be greater than 0.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNo *int64 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Valid values: 1 to 50.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The signature name. This parameter is required and can be up to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Chinese_Signature
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
}

func (s QueryRCSAssetListRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetListRequest) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetListRequest) GetAssetCode() *string {
	return s.AssetCode
}

func (s *QueryRCSAssetListRequest) GetExpireStatus() *int64 {
	return s.ExpireStatus
}

func (s *QueryRCSAssetListRequest) GetPageNo() *int64 {
	return s.PageNo
}

func (s *QueryRCSAssetListRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *QueryRCSAssetListRequest) GetSignName() *string {
	return s.SignName
}

func (s *QueryRCSAssetListRequest) SetAssetCode(v string) *QueryRCSAssetListRequest {
	s.AssetCode = &v
	return s
}

func (s *QueryRCSAssetListRequest) SetExpireStatus(v int64) *QueryRCSAssetListRequest {
	s.ExpireStatus = &v
	return s
}

func (s *QueryRCSAssetListRequest) SetPageNo(v int64) *QueryRCSAssetListRequest {
	s.PageNo = &v
	return s
}

func (s *QueryRCSAssetListRequest) SetPageSize(v int64) *QueryRCSAssetListRequest {
	s.PageSize = &v
	return s
}

func (s *QueryRCSAssetListRequest) SetSignName(v string) *QueryRCSAssetListRequest {
	s.SignName = &v
	return s
}

func (s *QueryRCSAssetListRequest) Validate() error {
	return dara.Validate(s)
}
