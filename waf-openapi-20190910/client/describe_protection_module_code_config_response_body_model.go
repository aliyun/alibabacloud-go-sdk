// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleCodeConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCodeConfigs(v string) *DescribeProtectionModuleCodeConfigResponseBody
	GetCodeConfigs() *string
	SetRequestId(v string) *DescribeProtectionModuleCodeConfigResponseBody
	GetRequestId() *string
}

type DescribeProtectionModuleCodeConfigResponseBody struct {
	// The specific configurations of region codes, represented as a string converted from a JSON array. Each element in the JSON array represents a type of region code and contains the following fields:
	//
	// - **code**: Integer | The type of the region code. Valid values: **0*	- (region codes for regions inside the Chinese mainland) and **1*	- (region codes for regions outside the Chinese mainland).
	//
	// - **name**: String | All region codes of this type. Multiple region codes are separated by commas (,). For more information about the specific meanings of region codes, see the descriptions below the **Response parameters*	- table.
	//
	// - **env**: String | Indicates whether the region code is available. Valid values: **online*	- (available) and **offline*	- (unavailable).
	//
	// example:
	//
	// [{"code":0,"name":"310000,530000,150000,110000,TW_01,220000,510000,120000,640000,340000,370000,140000,440000,450000,650000,320000,360000,130000,410000,330000,460000,420000,430000,MO_01,620000,350000,540000,520000,210000,500000,610000,630000,HK_01,230000","env":"online"}]
	CodeConfigs *string `json:"CodeConfigs,omitempty" xml:"CodeConfigs,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// BE3911B8-9D96-5B39-8875-503BBC9DA4BF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeProtectionModuleCodeConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleCodeConfigResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleCodeConfigResponseBody) GetCodeConfigs() *string {
	return s.CodeConfigs
}

func (s *DescribeProtectionModuleCodeConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeProtectionModuleCodeConfigResponseBody) SetCodeConfigs(v string) *DescribeProtectionModuleCodeConfigResponseBody {
	s.CodeConfigs = &v
	return s
}

func (s *DescribeProtectionModuleCodeConfigResponseBody) SetRequestId(v string) *DescribeProtectionModuleCodeConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeProtectionModuleCodeConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
