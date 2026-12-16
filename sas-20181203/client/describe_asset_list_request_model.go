// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAssetListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeAssetListRequest
	GetCurrentPage() *int32
	SetFilterConditions(v string) *DescribeAssetListRequest
	GetFilterConditions() *string
	SetLang(v string) *DescribeAssetListRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeAssetListRequest
	GetPageSize() *int32
	SetSourceIp(v string) *DescribeAssetListRequest
	GetSourceIp() *string
}

type DescribeAssetListRequest struct {
	// The page number of the current page. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The advanced filter conditions. The value is a JSON string. Supported keys: **assetType*	- (the machine_type encoding of the asset type, multiple values separated by commas), **tag*	- (the tag ID, multiple values separated by commas), **safeStatus*	- (healthCheck for baseline risks, vul for vulnerabilities, or suspicious for alerts, used to filter risky assets), **region*	- (the region, multiple values separated by commas), **clientStatus*	- (online, offline, or pause, multiple values separated by commas), **groupId*	- (the group ID, multiple values separated by commas), **os*	- (linux or windows, multiple values separated by commas), **remark*	- (fuzzy match for public or private IP addresses or instance names), **status*	- (the running status of the instance, such as Running), and **importentAssetName*	- (the enumeration constant name for importance: IMPORTANTASSETCODE, GENERALASSETCODE, or TESTASSETCODE).
	//
	// example:
	//
	// {"assetType":"0","clientStatus":"online"}
	FilterConditions *string `json:"FilterConditions,omitempty" xml:"FilterConditions,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of entries to return on each page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically obtains the value.
	//
	// example:
	//
	// 1.2.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeAssetListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAssetListRequest) GoString() string {
	return s.String()
}

func (s *DescribeAssetListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeAssetListRequest) GetFilterConditions() *string {
	return s.FilterConditions
}

func (s *DescribeAssetListRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeAssetListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeAssetListRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeAssetListRequest) SetCurrentPage(v int32) *DescribeAssetListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeAssetListRequest) SetFilterConditions(v string) *DescribeAssetListRequest {
	s.FilterConditions = &v
	return s
}

func (s *DescribeAssetListRequest) SetLang(v string) *DescribeAssetListRequest {
	s.Lang = &v
	return s
}

func (s *DescribeAssetListRequest) SetPageSize(v int32) *DescribeAssetListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAssetListRequest) SetSourceIp(v string) *DescribeAssetListRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeAssetListRequest) Validate() error {
	return dara.Validate(s)
}
