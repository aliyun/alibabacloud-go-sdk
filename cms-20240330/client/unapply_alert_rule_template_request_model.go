// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnapplyAlertRuleTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsync(v string) *UnapplyAlertRuleTemplateRequest
	GetAsync() *string
	SetBizType(v string) *UnapplyAlertRuleTemplateRequest
	GetBizType() *string
	SetBody(v string) *UnapplyAlertRuleTemplateRequest
	GetBody() *string
	SetLang(v string) *UnapplyAlertRuleTemplateRequest
	GetLang() *string
	SetSourceType(v string) *UnapplyAlertRuleTemplateRequest
	GetSourceType() *string
	SetUuid(v string) *UnapplyAlertRuleTemplateRequest
	GetUuid() *string
	SetWorkspace(v string) *UnapplyAlertRuleTemplateRequest
	GetWorkspace() *string
}

type UnapplyAlertRuleTemplateRequest struct {
	// Specifies whether to execute the operation asynchronously. If you set this parameter to `true`, the initial result is returned immediately and the cancellation is executed in the background. If you set this parameter to `false`, the system waits for the processing to complete and returns the result.
	//
	// example:
	//
	// false
	Async *string `json:"async,omitempty" xml:"async,omitempty"`
	// The call source identifier. For the health service, pass `health`.
	//
	// example:
	//
	// health
	BizType *string `json:"bizType,omitempty" xml:"bizType,omitempty"`
	// The parameters for canceling the application of a Runbook, passed as a JSON object string. runbookSetName is a required key that indicates the Runbook set name. You can use runbookDomain, runbookTemplateName, and runbookRuleName to limit the scope. When specifying multiple rules, omit runbookRuleName and pass a string array of rule names through runbookRuleNameList.
	//
	// example:
	//
	// {"runbookSetName":"demo-runbook","runbookTemplateName":"demo-template","runbookRuleName":"demo-rule"}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The request language identifier. `zh` indicates Chinese, and `en` indicates English.
	//
	// example:
	//
	// zh
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The source type of the alert rule template. When canceling the application by Runbook, pass `Runbook` and leave uuid empty.
	//
	// example:
	//
	// Runbook
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The historical identifier of the alert rule template. The method of directly canceling the application by identifier is deprecated. The field example is only used to identify the format of the historical identifier. For current requests, omit uuid, set sourceType to `Runbook`, and specify the scope of the cancellation through body.
	//
	// example:
	//
	// template-6f3a2d10-9c48-4b7e-8a63-5d2c0e71f924
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
	// The name of the CloudMonitor workspace where the alert rules to be deleted are located.
	//
	// example:
	//
	// demo-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UnapplyAlertRuleTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s UnapplyAlertRuleTemplateRequest) GoString() string {
	return s.String()
}

func (s *UnapplyAlertRuleTemplateRequest) GetAsync() *string {
	return s.Async
}

func (s *UnapplyAlertRuleTemplateRequest) GetBizType() *string {
	return s.BizType
}

func (s *UnapplyAlertRuleTemplateRequest) GetBody() *string {
	return s.Body
}

func (s *UnapplyAlertRuleTemplateRequest) GetLang() *string {
	return s.Lang
}

func (s *UnapplyAlertRuleTemplateRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *UnapplyAlertRuleTemplateRequest) GetUuid() *string {
	return s.Uuid
}

func (s *UnapplyAlertRuleTemplateRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *UnapplyAlertRuleTemplateRequest) SetAsync(v string) *UnapplyAlertRuleTemplateRequest {
	s.Async = &v
	return s
}

func (s *UnapplyAlertRuleTemplateRequest) SetBizType(v string) *UnapplyAlertRuleTemplateRequest {
	s.BizType = &v
	return s
}

func (s *UnapplyAlertRuleTemplateRequest) SetBody(v string) *UnapplyAlertRuleTemplateRequest {
	s.Body = &v
	return s
}

func (s *UnapplyAlertRuleTemplateRequest) SetLang(v string) *UnapplyAlertRuleTemplateRequest {
	s.Lang = &v
	return s
}

func (s *UnapplyAlertRuleTemplateRequest) SetSourceType(v string) *UnapplyAlertRuleTemplateRequest {
	s.SourceType = &v
	return s
}

func (s *UnapplyAlertRuleTemplateRequest) SetUuid(v string) *UnapplyAlertRuleTemplateRequest {
	s.Uuid = &v
	return s
}

func (s *UnapplyAlertRuleTemplateRequest) SetWorkspace(v string) *UnapplyAlertRuleTemplateRequest {
	s.Workspace = &v
	return s
}

func (s *UnapplyAlertRuleTemplateRequest) Validate() error {
	return dara.Validate(s)
}
