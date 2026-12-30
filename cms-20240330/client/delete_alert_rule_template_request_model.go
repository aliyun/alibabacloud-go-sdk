// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertRuleTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetForceDelete(v string) *DeleteAlertRuleTemplateRequest
	GetForceDelete() *string
	SetId(v int64) *DeleteAlertRuleTemplateRequest
	GetId() *int64
	SetLang(v string) *DeleteAlertRuleTemplateRequest
	GetLang() *string
	SetUuid(v string) *DeleteAlertRuleTemplateRequest
	GetUuid() *string
}

type DeleteAlertRuleTemplateRequest struct {
	// Specifies whether to force delete the custom alert rule template. If this parameter is set to `false`, the deletion is blocked if alert rule application records exist. If this parameter is set to `true`, this restriction is bypassed.
	//
	// example:
	//
	// false
	ForceDelete *string `json:"forceDelete,omitempty" xml:"forceDelete,omitempty"`
	// The primary key ID of the custom alert rule template to be deleted. The value must be a positive integer.
	//
	// example:
	//
	// 12345
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// The business source (monitoring type). Valid values:
	//
	// - CI: CloudInsight.
	//
	// - CMS_ENT: Hybrid Cloud Monitoring.
	//
	// example:
	//
	// CI
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The template UUID.
	//
	// example:
	//
	// template-12345678-1234-4abc-8def-123456789abc
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s DeleteAlertRuleTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertRuleTemplateRequest) GoString() string {
	return s.String()
}

func (s *DeleteAlertRuleTemplateRequest) GetForceDelete() *string {
	return s.ForceDelete
}

func (s *DeleteAlertRuleTemplateRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteAlertRuleTemplateRequest) GetLang() *string {
	return s.Lang
}

func (s *DeleteAlertRuleTemplateRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DeleteAlertRuleTemplateRequest) SetForceDelete(v string) *DeleteAlertRuleTemplateRequest {
	s.ForceDelete = &v
	return s
}

func (s *DeleteAlertRuleTemplateRequest) SetId(v int64) *DeleteAlertRuleTemplateRequest {
	s.Id = &v
	return s
}

func (s *DeleteAlertRuleTemplateRequest) SetLang(v string) *DeleteAlertRuleTemplateRequest {
	s.Lang = &v
	return s
}

func (s *DeleteAlertRuleTemplateRequest) SetUuid(v string) *DeleteAlertRuleTemplateRequest {
	s.Uuid = &v
	return s
}

func (s *DeleteAlertRuleTemplateRequest) Validate() error {
	return dara.Validate(s)
}
