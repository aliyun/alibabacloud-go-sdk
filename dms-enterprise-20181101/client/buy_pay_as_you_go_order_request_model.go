// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBuyPayAsYouGoOrderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommodityType(v string) *BuyPayAsYouGoOrderRequest
	GetCommodityType() *string
	SetInsNum(v int32) *BuyPayAsYouGoOrderRequest
	GetInsNum() *int32
	SetTid(v int64) *BuyPayAsYouGoOrderRequest
	GetTid() *int64
	SetVersionType(v string) *BuyPayAsYouGoOrderRequest
	GetVersionType() *string
}

type BuyPayAsYouGoOrderRequest struct {
	// The commodity type. Valid values:
	//
	// - **versionType**: control mode
	//
	// - **SensitiveDataProtection**: sensitive data protection
	//
	// This parameter is required.
	//
	// example:
	//
	// SensitiveDataProtection
	CommodityType *string `json:"CommodityType,omitempty" xml:"CommodityType,omitempty"`
	// The usage quota for the control mode or sensitive data protection.
	//
	// > One quota can be used for only one database instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7
	InsNum *int32 `json:"InsNum,omitempty" xml:"InsNum,omitempty"`
	// The tenant ID.
	//
	// > You can obtain the tenant ID by moving the pointer over the profile picture in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
	// The type of the control mode. This parameter is required when the commodity type is set to control mode. Valid values:
	//
	// - **stand**: stable change
	//
	// - **safety**: security collaboration
	//
	// example:
	//
	// stand
	VersionType *string `json:"VersionType,omitempty" xml:"VersionType,omitempty"`
}

func (s BuyPayAsYouGoOrderRequest) String() string {
	return dara.Prettify(s)
}

func (s BuyPayAsYouGoOrderRequest) GoString() string {
	return s.String()
}

func (s *BuyPayAsYouGoOrderRequest) GetCommodityType() *string {
	return s.CommodityType
}

func (s *BuyPayAsYouGoOrderRequest) GetInsNum() *int32 {
	return s.InsNum
}

func (s *BuyPayAsYouGoOrderRequest) GetTid() *int64 {
	return s.Tid
}

func (s *BuyPayAsYouGoOrderRequest) GetVersionType() *string {
	return s.VersionType
}

func (s *BuyPayAsYouGoOrderRequest) SetCommodityType(v string) *BuyPayAsYouGoOrderRequest {
	s.CommodityType = &v
	return s
}

func (s *BuyPayAsYouGoOrderRequest) SetInsNum(v int32) *BuyPayAsYouGoOrderRequest {
	s.InsNum = &v
	return s
}

func (s *BuyPayAsYouGoOrderRequest) SetTid(v int64) *BuyPayAsYouGoOrderRequest {
	s.Tid = &v
	return s
}

func (s *BuyPayAsYouGoOrderRequest) SetVersionType(v string) *BuyPayAsYouGoOrderRequest {
	s.VersionType = &v
	return s
}

func (s *BuyPayAsYouGoOrderRequest) Validate() error {
	return dara.Validate(s)
}
