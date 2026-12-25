// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCloudVendorRegionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *ListCloudVendorRegionsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ListCloudVendorRegionsRequest
	GetResourceDirectoryAccountId() *int64
	SetVendor(v string) *ListCloudVendorRegionsRequest
	GetVendor() *string
}

type ListCloudVendorRegionsRequest struct {
	// Specifies the language type for requests and responses. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The cloud asset provider. Valid values:
	//
	// - **Tencent**, **HUAWEICLOUD**, **Azure**, and **AWS**: other cloud assets.
	//
	// This parameter is required. If it is not provided, the service returns HTTP 400, error code -101, and the error message "illegal parameter, param is vendor".
	//
	// example:
	//
	// Tencent
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListCloudVendorRegionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCloudVendorRegionsRequest) GoString() string {
	return s.String()
}

func (s *ListCloudVendorRegionsRequest) GetLang() *string {
	return s.Lang
}

func (s *ListCloudVendorRegionsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCloudVendorRegionsRequest) GetVendor() *string {
	return s.Vendor
}

func (s *ListCloudVendorRegionsRequest) SetLang(v string) *ListCloudVendorRegionsRequest {
	s.Lang = &v
	return s
}

func (s *ListCloudVendorRegionsRequest) SetResourceDirectoryAccountId(v int64) *ListCloudVendorRegionsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCloudVendorRegionsRequest) SetVendor(v string) *ListCloudVendorRegionsRequest {
	s.Vendor = &v
	return s
}

func (s *ListCloudVendorRegionsRequest) Validate() error {
	return dara.Validate(s)
}
