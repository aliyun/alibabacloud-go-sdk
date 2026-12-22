// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationType(v int32) *DescribeRulesRequest
	GetApplicationType() *int32
	SetCveIdKey(v string) *DescribeRulesRequest
	GetCveIdKey() *string
	SetInstanceId(v string) *DescribeRulesRequest
	GetInstanceId() *string
	SetLang(v string) *DescribeRulesRequest
	GetLang() *string
	SetPageNumber(v int32) *DescribeRulesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeRulesRequest
	GetPageSize() *int32
	SetProtectionType(v int32) *DescribeRulesRequest
	GetProtectionType() *int32
	SetRegion(v string) *DescribeRulesRequest
	GetRegion() *string
	SetRegionId(v string) *DescribeRulesRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeRulesRequest
	GetResourceGroupId() *string
	SetRiskLevel(v int32) *DescribeRulesRequest
	GetRiskLevel() *int32
	SetRuleGroupId(v int64) *DescribeRulesRequest
	GetRuleGroupId() *int64
	SetRuleIdKey(v string) *DescribeRulesRequest
	GetRuleIdKey() *string
	SetSourceIp(v string) *DescribeRulesRequest
	GetSourceIp() *string
}

type DescribeRulesRequest struct {
	// The application type. Valid values:
	//
	// -  **0**: general
	//
	// -  **1**: WordPress
	//
	// -  **2**: DedeCMS
	//
	// -  **3**: Discuz
	//
	// -  **4**: phpCMS
	//
	// -  **5**: ECShop
	//
	// -  **6**: ShopEx
	//
	// -  **7**: Drupal
	//
	// -  **8**: Joomla
	//
	// -  **9**: MetInfo
	//
	// -  **10**: Struts2
	//
	// -  **11**: SpringBoot
	//
	// -  **12**: JBoss
	//
	// -  **13**: WebLogic
	//
	// -  **14**: WebSphere
	//
	// -  **15**: Tomcat
	//
	// -  **16**: ES
	//
	// -  **17**: ThinkPHP
	//
	// -  **18**: Fastjson
	//
	// -  **19**: ImageMagick
	//
	// -  **20**: PHPWind
	//
	// -  **21**: PHPAdmin
	//
	// -  **99**: other
	//
	// example:
	//
	// 0
	ApplicationType *int32 `json:"ApplicationType,omitempty" xml:"ApplicationType,omitempty"`
	// CVE ID
	//
	// example:
	//
	// CVE-*-*5
	CveIdKey *string `json:"CveIdKey,omitempty" xml:"CveIdKey,omitempty"`
	// Instance ID of the Web Application Firewall (WAF) instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-*
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The language of the rule name. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The page number. Default value: **1**.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page during paging for a paged query. Default value: **10**.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The protection type. Valid values:
	//
	// -  **11**: SQL injection
	//
	// -  **12**: cross-site scripting (XSS)
	//
	// -  **13**: code execute
	//
	// -  **14**: CRLF
	//
	// -  **15**: local file inclusion (LFI)
	//
	// -  **16**: remote file inclusion (RFI)
	//
	// -  **17**: webshell
	//
	// -  **19**: cross-site request forgery
	//
	// -  **20**: other
	//
	// -  **21**: SEMA
	//
	// example:
	//
	// 11
	ProtectionType *int32 `json:"ProtectionType,omitempty" xml:"ProtectionType,omitempty"`
	// The region ID. Valid values:
	//
	// - **cn**: Chinese mainland (default)
	//
	// - **cn-hongkong**: outside the Chinese mainland
	//
	// example:
	//
	// cn
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: Chinese mainland
	//
	// - **ap-southeast-1**: outside the Chinese mainland
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the WAF instance belongs in Resource Management. Default value: empty, which indicates the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-*
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The risk level of the check item to query. Valid values:
	//
	// - **0**: high risk
	//
	// - **1**: medium risk
	//
	// - **2**: low risk
	//
	// example:
	//
	// 0
	RiskLevel *int32 `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The ID of the regular expression rule group.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1012
	RuleGroupId *int64 `json:"RuleGroupId,omitempty" xml:"RuleGroupId,omitempty"`
	// The ID of the rule. Fuzzy search is supported.
	//
	// example:
	//
	// 1131*0
	RuleIdKey *string `json:"RuleIdKey,omitempty" xml:"RuleIdKey,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically obtains the value.
	//
	// example:
	//
	// 42.84.*.*
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRulesRequest) GoString() string {
	return s.String()
}

func (s *DescribeRulesRequest) GetApplicationType() *int32 {
	return s.ApplicationType
}

func (s *DescribeRulesRequest) GetCveIdKey() *string {
	return s.CveIdKey
}

func (s *DescribeRulesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeRulesRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeRulesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeRulesRequest) GetProtectionType() *int32 {
	return s.ProtectionType
}

func (s *DescribeRulesRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeRulesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeRulesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeRulesRequest) GetRiskLevel() *int32 {
	return s.RiskLevel
}

func (s *DescribeRulesRequest) GetRuleGroupId() *int64 {
	return s.RuleGroupId
}

func (s *DescribeRulesRequest) GetRuleIdKey() *string {
	return s.RuleIdKey
}

func (s *DescribeRulesRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeRulesRequest) SetApplicationType(v int32) *DescribeRulesRequest {
	s.ApplicationType = &v
	return s
}

func (s *DescribeRulesRequest) SetCveIdKey(v string) *DescribeRulesRequest {
	s.CveIdKey = &v
	return s
}

func (s *DescribeRulesRequest) SetInstanceId(v string) *DescribeRulesRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeRulesRequest) SetLang(v string) *DescribeRulesRequest {
	s.Lang = &v
	return s
}

func (s *DescribeRulesRequest) SetPageNumber(v int32) *DescribeRulesRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeRulesRequest) SetPageSize(v int32) *DescribeRulesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeRulesRequest) SetProtectionType(v int32) *DescribeRulesRequest {
	s.ProtectionType = &v
	return s
}

func (s *DescribeRulesRequest) SetRegion(v string) *DescribeRulesRequest {
	s.Region = &v
	return s
}

func (s *DescribeRulesRequest) SetRegionId(v string) *DescribeRulesRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeRulesRequest) SetResourceGroupId(v string) *DescribeRulesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeRulesRequest) SetRiskLevel(v int32) *DescribeRulesRequest {
	s.RiskLevel = &v
	return s
}

func (s *DescribeRulesRequest) SetRuleGroupId(v int64) *DescribeRulesRequest {
	s.RuleGroupId = &v
	return s
}

func (s *DescribeRulesRequest) SetRuleIdKey(v string) *DescribeRulesRequest {
	s.RuleIdKey = &v
	return s
}

func (s *DescribeRulesRequest) SetSourceIp(v string) *DescribeRulesRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeRulesRequest) Validate() error {
	return dara.Validate(s)
}
