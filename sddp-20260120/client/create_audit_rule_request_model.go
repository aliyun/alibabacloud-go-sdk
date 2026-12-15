// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAuditRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v int32) *CreateAuditRuleRequest
	GetCategory() *int32
	SetContent(v string) *CreateAuditRuleRequest
	GetContent() *string
	SetContentCategory(v int32) *CreateAuditRuleRequest
	GetContentCategory() *int32
	SetDescription(v string) *CreateAuditRuleRequest
	GetDescription() *string
	SetLang(v string) *CreateAuditRuleRequest
	GetLang() *string
	SetMatchType(v int32) *CreateAuditRuleRequest
	GetMatchType() *int32
	SetModelRuleIds(v string) *CreateAuditRuleRequest
	GetModelRuleIds() *string
	SetName(v string) *CreateAuditRuleRequest
	GetName() *string
	SetProductCode(v string) *CreateAuditRuleRequest
	GetProductCode() *string
	SetProductId(v int64) *CreateAuditRuleRequest
	GetProductId() *int64
	SetRiskLevelId(v int64) *CreateAuditRuleRequest
	GetRiskLevelId() *int64
	SetRuleType(v int32) *CreateAuditRuleRequest
	GetRuleType() *int32
	SetSourceIp(v string) *CreateAuditRuleRequest
	GetSourceIp() *string
	SetStatExpress(v string) *CreateAuditRuleRequest
	GetStatExpress() *string
	SetStatus(v int32) *CreateAuditRuleRequest
	GetStatus() *int32
	SetSupportForm(v int32) *CreateAuditRuleRequest
	GetSupportForm() *int32
	SetTarget(v string) *CreateAuditRuleRequest
	GetTarget() *string
	SetTemplateRuleIds(v string) *CreateAuditRuleRequest
	GetTemplateRuleIds() *string
	SetWarnLevel(v int32) *CreateAuditRuleRequest
	GetWarnLevel() *int32
}

type CreateAuditRuleRequest struct {
	// The type of the content in the sensitive data detection rule. Valid values:
	//
	// - **0**: Keyword.
	//
	// - **2**: Regular expression.
	//
	// example:
	//
	// 2
	Category *int32 `json:"Category,omitempty" xml:"Category,omitempty"`
	// The content of the sensitive data detection rule. Regular expressions or keywords are supported to match fields or text of sensitive data.
	//
	// This parameter is required.
	//
	// example:
	//
	// (?:\\D
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The content type. Valid values:
	//
	// - **1**: SQL injection exploitation attempt.
	//
	// - **2**: SQL injection bypass attempt.
	//
	// - **3**: Stored procedure abuse.
	//
	// - **4**: Buffer overflow.
	//
	// - **5**: Error-based SQL injection.
	//
	// example:
	//
	// 1
	ContentCategory *int32 `json:"ContentCategory,omitempty" xml:"ContentCategory,omitempty"`
	// The description of the rule.
	//
	// example:
	//
	// Multiple access attempts to unauthorized resources: The current threshold is set to 10 times
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The language of the data asset. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The match type. Valid values:
	//
	// - **1**: Rule match.
	//
	// - **2**: Dictionary match.
	//
	// example:
	//
	// 1
	MatchType *int32 `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The IDs of the models corresponding to the sensitive data audit.
	//
	// example:
	//
	// 1452
	ModelRuleIds *string `json:"ModelRuleIds,omitempty" xml:"ModelRuleIds,omitempty"`
	// The name of the sensitive data detection rule. Fuzzy match is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The name of the product to which the column data in the data asset table belongs. Valid values: **MaxCompute**, **OSS**, **ADS**, **OTS**, and **RDS**.
	//
	// example:
	//
	// MaxCompute
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The ID of the product to which the data asset belongs. Valid values:
	//
	// - **1**: MaxCompute
	//
	// - **2**: OSS
	//
	// - **3**: ADS
	//
	// - **4**: OTS
	//
	// - **5**: RDS
	//
	// - **6**: SELF_DB
	//
	// example:
	//
	// 5
	ProductId *int64 `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The ID of the sensitivity level for the sensitive data detection rule. Valid values:
	//
	// - **1**: N/A: No sensitive data is detected.
	//
	// - **2**: S1: Level 1 sensitive data.
	//
	// - **3**: S2: Level 2 sensitive data.
	//
	// - **4**: S3: Level 3 sensitive data.
	//
	// - **5**: S4: Level 4 sensitive data.
	//
	// example:
	//
	// 2
	RiskLevelId *int64 `json:"RiskLevelId,omitempty" xml:"RiskLevelId,omitempty"`
	// The feature type of the rule. Valid values:
	//
	// - **1**: Data detection rule.
	//
	// - **2**: Audit policy.
	//
	// - **3**: Outlier detection rule.
	//
	// - **99**: Custom rule.
	//
	// example:
	//
	// 1
	RuleType *int32 `json:"RuleType,omitempty" xml:"RuleType,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// 106.11.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The statistical expression.
	//
	// example:
	//
	// {"time":"24","groupby":"1003","having":[{"key":"2001","value":"50"}]}
	StatExpress *string `json:"StatExpress,omitempty" xml:"StatExpress,omitempty"`
	// Specifies whether to enable or disable the detection feature of the sensitive data detection rule. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The type of assets supported by the rule. Valid values:
	//
	// - **0**: All assets.
	//
	// - **1**: Structured assets.
	//
	// - **2**: Unstructured assets.
	//
	// example:
	//
	// 1
	SupportForm *int32 `json:"SupportForm,omitempty" xml:"SupportForm,omitempty"`
	// The code of the target product. Valid values: **MaxCompute**, **OSS**, **ADS**, **OTS**, and **RDS**.
	//
	// example:
	//
	// MaxCompute
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The IDs of the templates corresponding to the sensitive data audit.
	//
	// example:
	//
	// 1
	TemplateRuleIds *string `json:"TemplateRuleIds,omitempty" xml:"TemplateRuleIds,omitempty"`
	// The risk level. Valid values:
	//
	// - **1**: Low-risk.
	//
	// - **2**: Medium-risk.
	//
	// - **3**: High-risk.
	//
	// example:
	//
	// 2
	WarnLevel *int32 `json:"WarnLevel,omitempty" xml:"WarnLevel,omitempty"`
}

func (s CreateAuditRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateAuditRuleRequest) GetCategory() *int32 {
	return s.Category
}

func (s *CreateAuditRuleRequest) GetContent() *string {
	return s.Content
}

func (s *CreateAuditRuleRequest) GetContentCategory() *int32 {
	return s.ContentCategory
}

func (s *CreateAuditRuleRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateAuditRuleRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateAuditRuleRequest) GetMatchType() *int32 {
	return s.MatchType
}

func (s *CreateAuditRuleRequest) GetModelRuleIds() *string {
	return s.ModelRuleIds
}

func (s *CreateAuditRuleRequest) GetName() *string {
	return s.Name
}

func (s *CreateAuditRuleRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *CreateAuditRuleRequest) GetProductId() *int64 {
	return s.ProductId
}

func (s *CreateAuditRuleRequest) GetRiskLevelId() *int64 {
	return s.RiskLevelId
}

func (s *CreateAuditRuleRequest) GetRuleType() *int32 {
	return s.RuleType
}

func (s *CreateAuditRuleRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *CreateAuditRuleRequest) GetStatExpress() *string {
	return s.StatExpress
}

func (s *CreateAuditRuleRequest) GetStatus() *int32 {
	return s.Status
}

func (s *CreateAuditRuleRequest) GetSupportForm() *int32 {
	return s.SupportForm
}

func (s *CreateAuditRuleRequest) GetTarget() *string {
	return s.Target
}

func (s *CreateAuditRuleRequest) GetTemplateRuleIds() *string {
	return s.TemplateRuleIds
}

func (s *CreateAuditRuleRequest) GetWarnLevel() *int32 {
	return s.WarnLevel
}

func (s *CreateAuditRuleRequest) SetCategory(v int32) *CreateAuditRuleRequest {
	s.Category = &v
	return s
}

func (s *CreateAuditRuleRequest) SetContent(v string) *CreateAuditRuleRequest {
	s.Content = &v
	return s
}

func (s *CreateAuditRuleRequest) SetContentCategory(v int32) *CreateAuditRuleRequest {
	s.ContentCategory = &v
	return s
}

func (s *CreateAuditRuleRequest) SetDescription(v string) *CreateAuditRuleRequest {
	s.Description = &v
	return s
}

func (s *CreateAuditRuleRequest) SetLang(v string) *CreateAuditRuleRequest {
	s.Lang = &v
	return s
}

func (s *CreateAuditRuleRequest) SetMatchType(v int32) *CreateAuditRuleRequest {
	s.MatchType = &v
	return s
}

func (s *CreateAuditRuleRequest) SetModelRuleIds(v string) *CreateAuditRuleRequest {
	s.ModelRuleIds = &v
	return s
}

func (s *CreateAuditRuleRequest) SetName(v string) *CreateAuditRuleRequest {
	s.Name = &v
	return s
}

func (s *CreateAuditRuleRequest) SetProductCode(v string) *CreateAuditRuleRequest {
	s.ProductCode = &v
	return s
}

func (s *CreateAuditRuleRequest) SetProductId(v int64) *CreateAuditRuleRequest {
	s.ProductId = &v
	return s
}

func (s *CreateAuditRuleRequest) SetRiskLevelId(v int64) *CreateAuditRuleRequest {
	s.RiskLevelId = &v
	return s
}

func (s *CreateAuditRuleRequest) SetRuleType(v int32) *CreateAuditRuleRequest {
	s.RuleType = &v
	return s
}

func (s *CreateAuditRuleRequest) SetSourceIp(v string) *CreateAuditRuleRequest {
	s.SourceIp = &v
	return s
}

func (s *CreateAuditRuleRequest) SetStatExpress(v string) *CreateAuditRuleRequest {
	s.StatExpress = &v
	return s
}

func (s *CreateAuditRuleRequest) SetStatus(v int32) *CreateAuditRuleRequest {
	s.Status = &v
	return s
}

func (s *CreateAuditRuleRequest) SetSupportForm(v int32) *CreateAuditRuleRequest {
	s.SupportForm = &v
	return s
}

func (s *CreateAuditRuleRequest) SetTarget(v string) *CreateAuditRuleRequest {
	s.Target = &v
	return s
}

func (s *CreateAuditRuleRequest) SetTemplateRuleIds(v string) *CreateAuditRuleRequest {
	s.TemplateRuleIds = &v
	return s
}

func (s *CreateAuditRuleRequest) SetWarnLevel(v int32) *CreateAuditRuleRequest {
	s.WarnLevel = &v
	return s
}

func (s *CreateAuditRuleRequest) Validate() error {
	return dara.Validate(s)
}
