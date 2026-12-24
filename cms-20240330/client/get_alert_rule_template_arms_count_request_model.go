// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertRuleTemplateArmsCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetAlertRuleTemplateArmsCountRequest
	GetLang() *string
	SetSyncRegionId(v string) *GetAlertRuleTemplateArmsCountRequest
	GetSyncRegionId() *string
}

type GetAlertRuleTemplateArmsCountRequest struct {
	// The optional language identifier. The number of templates is calculated based on the current account and the ARMS source region.
	//
	// example:
	//
	// zh
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The ID of the source region where the ARMS alert rule templates to be queried are located. If this parameter is not specified, `cn-hangzhou` is used.
	//
	// example:
	//
	// cn-hangzhou
	SyncRegionId *string `json:"syncRegionId,omitempty" xml:"syncRegionId,omitempty"`
}

func (s GetAlertRuleTemplateArmsCountRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAlertRuleTemplateArmsCountRequest) GoString() string {
	return s.String()
}

func (s *GetAlertRuleTemplateArmsCountRequest) GetLang() *string {
	return s.Lang
}

func (s *GetAlertRuleTemplateArmsCountRequest) GetSyncRegionId() *string {
	return s.SyncRegionId
}

func (s *GetAlertRuleTemplateArmsCountRequest) SetLang(v string) *GetAlertRuleTemplateArmsCountRequest {
	s.Lang = &v
	return s
}

func (s *GetAlertRuleTemplateArmsCountRequest) SetSyncRegionId(v string) *GetAlertRuleTemplateArmsCountRequest {
	s.SyncRegionId = &v
	return s
}

func (s *GetAlertRuleTemplateArmsCountRequest) Validate() error {
	return dara.Validate(s)
}
