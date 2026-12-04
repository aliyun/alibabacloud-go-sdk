// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDataSetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataSetDescription(v string) *UpdateDataSetRequest
	GetDataSetDescription() *string
	SetDataSetFileName(v string) *UpdateDataSetRequest
	GetDataSetFileName() *string
	SetDataSetId(v string) *UpdateDataSetRequest
	GetDataSetId() *string
	SetDataSetName(v string) *UpdateDataSetRequest
	GetDataSetName() *string
	SetDataSetStatus(v int32) *UpdateDataSetRequest
	GetDataSetStatus() *int32
	SetIpWhitelistRecognizers(v []*UpdateDataSetRequestIpWhitelistRecognizers) *UpdateDataSetRequest
	GetIpWhitelistRecognizers() []*UpdateDataSetRequestIpWhitelistRecognizers
	SetLang(v string) *UpdateDataSetRequest
	GetLang() *string
	SetRegionId(v string) *UpdateDataSetRequest
	GetRegionId() *string
	SetRoleFor(v int64) *UpdateDataSetRequest
	GetRoleFor() *int64
}

type UpdateDataSetRequest struct {
	// The dataset description.
	//
	// example:
	//
	// lmftest desc
	DataSetDescription *string `json:"DataSetDescription,omitempty" xml:"DataSetDescription,omitempty"`
	// The name of the uploaded dataset file.
	//
	// example:
	//
	// cloudsiem-dataset/1358117679873357_1743387731614.csv
	DataSetFileName *string `json:"DataSetFileName,omitempty" xml:"DataSetFileName,omitempty"`
	// The dataset ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dataset-10iy8mbifnb4gniv****
	DataSetId *string `json:"DataSetId,omitempty" xml:"DataSetId,omitempty"`
	// The dataset name.
	//
	// example:
	//
	// lmftest
	DataSetName *string `json:"DataSetName,omitempty" xml:"DataSetName,omitempty"`
	// The dataset status. Valid values:
	//
	// - 0: deleted
	//
	// - 1: enabled
	//
	// example:
	//
	// 1
	DataSetStatus *int32 `json:"DataSetStatus,omitempty" xml:"DataSetStatus,omitempty"`
	// The types of IP addresses recognized by the recognizer.
	IpWhitelistRecognizers []*UpdateDataSetRequestIpWhitelistRecognizers `json:"IpWhitelistRecognizers,omitempty" xml:"IpWhitelistRecognizers,omitempty" type:"Repeated"`
	// The language of the response message. Valid values:
	//
	// - **zh*	- (default): Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region of the data management center for threat analysis. Select the region of the management center based on the region where your assets are located. Valid values:
	//
	// - cn-hangzhou: Assets are located in the Chinese mainland.
	//
	// - ap-southeast-1: Assets are located outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the member whose perspective the administrator assumes.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s UpdateDataSetRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataSetRequest) GoString() string {
	return s.String()
}

func (s *UpdateDataSetRequest) GetDataSetDescription() *string {
	return s.DataSetDescription
}

func (s *UpdateDataSetRequest) GetDataSetFileName() *string {
	return s.DataSetFileName
}

func (s *UpdateDataSetRequest) GetDataSetId() *string {
	return s.DataSetId
}

func (s *UpdateDataSetRequest) GetDataSetName() *string {
	return s.DataSetName
}

func (s *UpdateDataSetRequest) GetDataSetStatus() *int32 {
	return s.DataSetStatus
}

func (s *UpdateDataSetRequest) GetIpWhitelistRecognizers() []*UpdateDataSetRequestIpWhitelistRecognizers {
	return s.IpWhitelistRecognizers
}

func (s *UpdateDataSetRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateDataSetRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateDataSetRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *UpdateDataSetRequest) SetDataSetDescription(v string) *UpdateDataSetRequest {
	s.DataSetDescription = &v
	return s
}

func (s *UpdateDataSetRequest) SetDataSetFileName(v string) *UpdateDataSetRequest {
	s.DataSetFileName = &v
	return s
}

func (s *UpdateDataSetRequest) SetDataSetId(v string) *UpdateDataSetRequest {
	s.DataSetId = &v
	return s
}

func (s *UpdateDataSetRequest) SetDataSetName(v string) *UpdateDataSetRequest {
	s.DataSetName = &v
	return s
}

func (s *UpdateDataSetRequest) SetDataSetStatus(v int32) *UpdateDataSetRequest {
	s.DataSetStatus = &v
	return s
}

func (s *UpdateDataSetRequest) SetIpWhitelistRecognizers(v []*UpdateDataSetRequestIpWhitelistRecognizers) *UpdateDataSetRequest {
	s.IpWhitelistRecognizers = v
	return s
}

func (s *UpdateDataSetRequest) SetLang(v string) *UpdateDataSetRequest {
	s.Lang = &v
	return s
}

func (s *UpdateDataSetRequest) SetRegionId(v string) *UpdateDataSetRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateDataSetRequest) SetRoleFor(v int64) *UpdateDataSetRequest {
	s.RoleFor = &v
	return s
}

func (s *UpdateDataSetRequest) Validate() error {
	if s.IpWhitelistRecognizers != nil {
		for _, item := range s.IpWhitelistRecognizers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateDataSetRequestIpWhitelistRecognizers struct {
	// The automatic recognition status. Valid values:
	//
	// - enabled: enabled
	//
	// - disabled: disabled
	//
	// example:
	//
	// enabled
	AutoRecognizeStatus *string `json:"AutoRecognizeStatus,omitempty" xml:"AutoRecognizeStatus,omitempty"`
	// The type of IP address recognized by the recognizer. Valid values:
	//
	// - sas_vulnerability_scanner_ip: the IP address of the Security Center web vulnerability scanner
	//
	// - waf_back_source_ip: the back-to-origin IP addresses of Web Application Firewall (WAF)
	//
	// - ddos_back_source_ip: the back-to-origin IP addresses of Anti-DDoS
	//
	// - esa_back_source_ip: the back-to-origin node IP addresses of Edge Security Acceleration (ESA)
	//
	// - ecs_public_ip: the public IP addresses of Elastic Computing Service (ECS) servers
	//
	// - slb_public_ip: the public IP addresses of load balancing SLB instances
	//
	// - vpc_eip: the elastic IP address (EIP)
	//
	// - cdn_back_source_ip: the back-to-origin IP addresses of Content Delivery Network (CDN)
	//
	// - ga_back_source_ip: the back-to-origin IP addresses of Global Accelerator (GA)
	//
	// example:
	//
	// cdn_back_source_ip
	IpWhitelistRecognizerType *string `json:"IpWhitelistRecognizerType,omitempty" xml:"IpWhitelistRecognizerType,omitempty"`
	// The recognition scope. Valid values:
	//
	// - current_account: the current account only
	//
	// - rd_accounts: accounts in the resource directory
	//
	// example:
	//
	// current_account
	RecognizeScope *string `json:"RecognizeScope,omitempty" xml:"RecognizeScope,omitempty"`
}

func (s UpdateDataSetRequestIpWhitelistRecognizers) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataSetRequestIpWhitelistRecognizers) GoString() string {
	return s.String()
}

func (s *UpdateDataSetRequestIpWhitelistRecognizers) GetAutoRecognizeStatus() *string {
	return s.AutoRecognizeStatus
}

func (s *UpdateDataSetRequestIpWhitelistRecognizers) GetIpWhitelistRecognizerType() *string {
	return s.IpWhitelistRecognizerType
}

func (s *UpdateDataSetRequestIpWhitelistRecognizers) GetRecognizeScope() *string {
	return s.RecognizeScope
}

func (s *UpdateDataSetRequestIpWhitelistRecognizers) SetAutoRecognizeStatus(v string) *UpdateDataSetRequestIpWhitelistRecognizers {
	s.AutoRecognizeStatus = &v
	return s
}

func (s *UpdateDataSetRequestIpWhitelistRecognizers) SetIpWhitelistRecognizerType(v string) *UpdateDataSetRequestIpWhitelistRecognizers {
	s.IpWhitelistRecognizerType = &v
	return s
}

func (s *UpdateDataSetRequestIpWhitelistRecognizers) SetRecognizeScope(v string) *UpdateDataSetRequestIpWhitelistRecognizers {
	s.RecognizeScope = &v
	return s
}

func (s *UpdateDataSetRequestIpWhitelistRecognizers) Validate() error {
	return dara.Validate(s)
}
