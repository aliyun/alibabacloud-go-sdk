// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyAlertRuleTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsync(v string) *ApplyAlertRuleTemplateRequest
	GetAsync() *string
	SetBizType(v string) *ApplyAlertRuleTemplateRequest
	GetBizType() *string
	SetBody(v string) *ApplyAlertRuleTemplateRequest
	GetBody() *string
	SetLang(v string) *ApplyAlertRuleTemplateRequest
	GetLang() *string
	SetSourceType(v string) *ApplyAlertRuleTemplateRequest
	GetSourceType() *string
	SetUuid(v string) *ApplyAlertRuleTemplateRequest
	GetUuid() *string
	SetWorkspace(v string) *ApplyAlertRuleTemplateRequest
	GetWorkspace() *string
}

type ApplyAlertRuleTemplateRequest struct {
	// Specifies whether to execute the task in the background. Valid values: `true`: Submits the task for background execution and immediately returns the initial processing result. `false`: Executes the task synchronously and returns the current processing result. Default value: `false`.
	//
	// example:
	//
	// false
	Async *string `json:"async,omitempty" xml:"async,omitempty"`
	// The call source for delivering the alert rule. For example, `health` indicates the health service.
	//
	// example:
	//
	// health
	BizType *string `json:"bizType,omitempty" xml:"bizType,omitempty"`
	// The location and filter conditions of the Runbook template, specified as a JSON string. `runbookSetName` is the required name of the rule set, and `runbookDomain` is the domain of the rule set. You can use `runbookTemplateName` and `runbookRuleName` to filter templates or rules. To specify multiple rules, use `runbookRuleNameList`. A single rule name takes precedence.
	//
	// example:
	//
	// {"runbookDomain":"acs","runbookSetName":"acs.cms.demo.health"}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// Specifies the language for the display name, summary, and description of the alert rule. Valid values: `zh` for Chinese and `en` for English. Default value: `zh`.
	//
	// example:
	//
	// zh
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The source type of the alert rule template. Set this parameter to `Runbook` when applying a Runbook template.
	//
	// example:
	//
	// Runbook
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The UUID of the alert rule template. Omit this parameter when applying a template through Runbook.
	//
	// example:
	//
	// template-6f3a2d10-9c48-4b7e-8a63-5d2c0e71f924
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
	// The target workspace to which the alert rule template is applied.
	//
	// example:
	//
	// example-cms-0000000000000000-cn-shanghai
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ApplyAlertRuleTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s ApplyAlertRuleTemplateRequest) GoString() string {
	return s.String()
}

func (s *ApplyAlertRuleTemplateRequest) GetAsync() *string {
	return s.Async
}

func (s *ApplyAlertRuleTemplateRequest) GetBizType() *string {
	return s.BizType
}

func (s *ApplyAlertRuleTemplateRequest) GetBody() *string {
	return s.Body
}

func (s *ApplyAlertRuleTemplateRequest) GetLang() *string {
	return s.Lang
}

func (s *ApplyAlertRuleTemplateRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *ApplyAlertRuleTemplateRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ApplyAlertRuleTemplateRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ApplyAlertRuleTemplateRequest) SetAsync(v string) *ApplyAlertRuleTemplateRequest {
	s.Async = &v
	return s
}

func (s *ApplyAlertRuleTemplateRequest) SetBizType(v string) *ApplyAlertRuleTemplateRequest {
	s.BizType = &v
	return s
}

func (s *ApplyAlertRuleTemplateRequest) SetBody(v string) *ApplyAlertRuleTemplateRequest {
	s.Body = &v
	return s
}

func (s *ApplyAlertRuleTemplateRequest) SetLang(v string) *ApplyAlertRuleTemplateRequest {
	s.Lang = &v
	return s
}

func (s *ApplyAlertRuleTemplateRequest) SetSourceType(v string) *ApplyAlertRuleTemplateRequest {
	s.SourceType = &v
	return s
}

func (s *ApplyAlertRuleTemplateRequest) SetUuid(v string) *ApplyAlertRuleTemplateRequest {
	s.Uuid = &v
	return s
}

func (s *ApplyAlertRuleTemplateRequest) SetWorkspace(v string) *ApplyAlertRuleTemplateRequest {
	s.Workspace = &v
	return s
}

func (s *ApplyAlertRuleTemplateRequest) Validate() error {
	return dara.Validate(s)
}
