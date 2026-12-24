// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertRuleTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *GetAlertRuleTemplateRequest
	GetId() *int64
	SetLang(v string) *GetAlertRuleTemplateRequest
	GetLang() *string
	SetUuid(v string) *GetAlertRuleTemplateRequest
	GetUuid() *string
}

type GetAlertRuleTemplateRequest struct {
	// The numeric ID of the alert rule template. The value must be an integer greater than 0. You must specify at least one of id and uuid. If both are specified and uuid is not empty, the query is performed based on uuid.
	//
	// example:
	//
	// 1234567890
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// The language identifier. This parameter is optional. The language of the returned content is based on the text stored in the template.
	//
	// example:
	//
	// zh-CN
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The unique identifier of the alert rule template, which corresponds to the returned data.uuid. You must specify at least one of id and uuid. If both are specified and uuid is not empty, the query is performed based on uuid.
	//
	// example:
	//
	// template-6f3a2d10-9c48-4b7e-8a63-5d2c0e71f924
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s GetAlertRuleTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAlertRuleTemplateRequest) GoString() string {
	return s.String()
}

func (s *GetAlertRuleTemplateRequest) GetId() *int64 {
	return s.Id
}

func (s *GetAlertRuleTemplateRequest) GetLang() *string {
	return s.Lang
}

func (s *GetAlertRuleTemplateRequest) GetUuid() *string {
	return s.Uuid
}

func (s *GetAlertRuleTemplateRequest) SetId(v int64) *GetAlertRuleTemplateRequest {
	s.Id = &v
	return s
}

func (s *GetAlertRuleTemplateRequest) SetLang(v string) *GetAlertRuleTemplateRequest {
	s.Lang = &v
	return s
}

func (s *GetAlertRuleTemplateRequest) SetUuid(v string) *GetAlertRuleTemplateRequest {
	s.Uuid = &v
	return s
}

func (s *GetAlertRuleTemplateRequest) Validate() error {
	return dara.Validate(s)
}
