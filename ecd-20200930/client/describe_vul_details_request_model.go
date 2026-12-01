// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulDetailsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliasName(v string) *DescribeVulDetailsRequest
	GetAliasName() *string
	SetLang(v string) *DescribeVulDetailsRequest
	GetLang() *string
	SetName(v string) *DescribeVulDetailsRequest
	GetName() *string
	SetRegionId(v string) *DescribeVulDetailsRequest
	GetRegionId() *string
	SetType(v string) *DescribeVulDetailsRequest
	GetType() *string
}

type DescribeVulDetailsRequest struct {
	// The alias of the vulnerability.
	//
	// example:
	//
	// RHSA-2020:1176: avahi security update
	AliasName *string `json:"AliasName,omitempty" xml:"AliasName,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - zh: Chinese
	//
	// - en: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The RPM name. You can call the [DescribeVulList](https://help.aliyun.com/document_detail/223907.html) operation to obtain the value.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5003243
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The vulnerability type. Valid values:
	//
	// - cve: Linux software vulnerability
	//
	// - sys: Windows system vulnerability
	//
	// This parameter is required.
	//
	// example:
	//
	// sys
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeVulDetailsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulDetailsRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulDetailsRequest) GetAliasName() *string {
	return s.AliasName
}

func (s *DescribeVulDetailsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeVulDetailsRequest) GetName() *string {
	return s.Name
}

func (s *DescribeVulDetailsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeVulDetailsRequest) GetType() *string {
	return s.Type
}

func (s *DescribeVulDetailsRequest) SetAliasName(v string) *DescribeVulDetailsRequest {
	s.AliasName = &v
	return s
}

func (s *DescribeVulDetailsRequest) SetLang(v string) *DescribeVulDetailsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeVulDetailsRequest) SetName(v string) *DescribeVulDetailsRequest {
	s.Name = &v
	return s
}

func (s *DescribeVulDetailsRequest) SetRegionId(v string) *DescribeVulDetailsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeVulDetailsRequest) SetType(v string) *DescribeVulDetailsRequest {
	s.Type = &v
	return s
}

func (s *DescribeVulDetailsRequest) Validate() error {
	return dara.Validate(s)
}
