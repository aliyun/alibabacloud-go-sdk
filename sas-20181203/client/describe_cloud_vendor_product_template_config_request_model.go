// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCloudVendorProductTemplateConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeCloudVendorProductTemplateConfigRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeCloudVendorProductTemplateConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetVendor(v string) *DescribeCloudVendorProductTemplateConfigRequest
	GetVendor() *string
}

type DescribeCloudVendorProductTemplateConfigRequest struct {
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The cloud asset vendor. Valid values:
	//
	// - **CHAITIN**: Chaitin
	//
	// - **FORTINET**: Fortinet
	//
	// - **THREATBOOK**: ThreatBook
	//
	// example:
	//
	// CHAITIN
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s DescribeCloudVendorProductTemplateConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloudVendorProductTemplateConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeCloudVendorProductTemplateConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeCloudVendorProductTemplateConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCloudVendorProductTemplateConfigRequest) GetVendor() *string {
	return s.Vendor
}

func (s *DescribeCloudVendorProductTemplateConfigRequest) SetLang(v string) *DescribeCloudVendorProductTemplateConfigRequest {
	s.Lang = &v
	return s
}

func (s *DescribeCloudVendorProductTemplateConfigRequest) SetResourceDirectoryAccountId(v int64) *DescribeCloudVendorProductTemplateConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCloudVendorProductTemplateConfigRequest) SetVendor(v string) *DescribeCloudVendorProductTemplateConfigRequest {
	s.Vendor = &v
	return s
}

func (s *DescribeCloudVendorProductTemplateConfigRequest) Validate() error {
	return dara.Validate(s)
}
