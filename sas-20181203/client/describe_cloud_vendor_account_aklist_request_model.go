// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCloudVendorAccountAKListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthIds(v string) *DescribeCloudVendorAccountAKListRequest
	GetAuthIds() *string
	SetCurrentPage(v int32) *DescribeCloudVendorAccountAKListRequest
	GetCurrentPage() *int32
	SetLang(v string) *DescribeCloudVendorAccountAKListRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeCloudVendorAccountAKListRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeCloudVendorAccountAKListRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v int32) *DescribeCloudVendorAccountAKListRequest
	GetStatus() *int32
	SetSubAccountName(v string) *DescribeCloudVendorAccountAKListRequest
	GetSubAccountName() *string
	SetVendor(v string) *DescribeCloudVendorAccountAKListRequest
	GetVendor() *string
	SetVendorAuthAlias(v string) *DescribeCloudVendorAccountAKListRequest
	GetVendorAuthAlias() *string
}

type DescribeCloudVendorAccountAKListRequest struct {
	// The unique ID of the AK.
	//
	// example:
	//
	// 2624
	AuthIds *string `json:"AuthIds,omitempty" xml:"AuthIds,omitempty"`
	// The page number of the current page in a paging query. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page in a paging query. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The status of the AK. Valid values:
	//
	// - **0**: Enabled.
	//
	// - **1**: Disabled.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The username of the sub-account of the cloud vendor to which the AK belongs.
	//
	// example:
	//
	// AlibabaCloud_***
	SubAccountName *string `json:"SubAccountName,omitempty" xml:"SubAccountName,omitempty"`
	// The cloud asset vendor. Valid values:
	//
	// - **Tencent**: Tencent Cloud.
	//
	// - **HUAWEICLOUD**: Huawei Cloud.
	//
	// - **Azure**: Azure.
	//
	// - **AWS**: AWS.
	//
	// - **VOLCENGINE**: Volcengine.
	//
	// - **google**: Google Cloud.
	//
	// - **CHAITIN**: Chaitin Tech.
	//
	// - **FORTINET**: Fortinet.
	//
	// - **THREATBOOK**: ThreatBook.
	//
	// - **KingsoftCloud**: Kingsoft Cloud.
	//
	// - **UCloud**: UCloud.
	//
	// - **BaiduCloud**: Baidu AI Cloud.
	//
	// - **WIZ**: Wiz.
	//
	// - **OracleCloud**: Oracle Cloud.
	//
	// - **StateCloud**: e-Surfing Cloud.
	//
	// example:
	//
	// VOLCENGINE
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
	// The name of the AK account.
	//
	// example:
	//
	// test
	VendorAuthAlias *string `json:"VendorAuthAlias,omitempty" xml:"VendorAuthAlias,omitempty"`
}

func (s DescribeCloudVendorAccountAKListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloudVendorAccountAKListRequest) GoString() string {
	return s.String()
}

func (s *DescribeCloudVendorAccountAKListRequest) GetAuthIds() *string {
	return s.AuthIds
}

func (s *DescribeCloudVendorAccountAKListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeCloudVendorAccountAKListRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeCloudVendorAccountAKListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeCloudVendorAccountAKListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCloudVendorAccountAKListRequest) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeCloudVendorAccountAKListRequest) GetSubAccountName() *string {
	return s.SubAccountName
}

func (s *DescribeCloudVendorAccountAKListRequest) GetVendor() *string {
	return s.Vendor
}

func (s *DescribeCloudVendorAccountAKListRequest) GetVendorAuthAlias() *string {
	return s.VendorAuthAlias
}

func (s *DescribeCloudVendorAccountAKListRequest) SetAuthIds(v string) *DescribeCloudVendorAccountAKListRequest {
	s.AuthIds = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) SetCurrentPage(v int32) *DescribeCloudVendorAccountAKListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) SetLang(v string) *DescribeCloudVendorAccountAKListRequest {
	s.Lang = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) SetPageSize(v int32) *DescribeCloudVendorAccountAKListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) SetResourceDirectoryAccountId(v int64) *DescribeCloudVendorAccountAKListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) SetStatus(v int32) *DescribeCloudVendorAccountAKListRequest {
	s.Status = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) SetSubAccountName(v string) *DescribeCloudVendorAccountAKListRequest {
	s.SubAccountName = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) SetVendor(v string) *DescribeCloudVendorAccountAKListRequest {
	s.Vendor = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) SetVendorAuthAlias(v string) *DescribeCloudVendorAccountAKListRequest {
	s.VendorAuthAlias = &v
	return s
}

func (s *DescribeCloudVendorAccountAKListRequest) Validate() error {
	return dara.Validate(s)
}
