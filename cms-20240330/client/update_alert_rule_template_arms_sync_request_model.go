// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertRuleTemplateArmsSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *UpdateAlertRuleTemplateArmsSyncRequest
	GetLang() *string
	SetSyncRegionId(v string) *UpdateAlertRuleTemplateArmsSyncRequest
	GetSyncRegionId() *string
}

type UpdateAlertRuleTemplateArmsSyncRequest struct {
	// The business source (monitoring type). Valid values:
	//
	// - CI: CloudInsight.
	//
	// - CMS_ENT: Hybrid Cloud Monitoring.
	//
	// example:
	//
	// CMS_ENT
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The region ID used to synchronize ARMS alert rule templates.
	//
	// example:
	//
	// cn-hangzhou
	SyncRegionId *string `json:"syncRegionId,omitempty" xml:"syncRegionId,omitempty"`
}

func (s UpdateAlertRuleTemplateArmsSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleTemplateArmsSyncRequest) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleTemplateArmsSyncRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateAlertRuleTemplateArmsSyncRequest) GetSyncRegionId() *string {
	return s.SyncRegionId
}

func (s *UpdateAlertRuleTemplateArmsSyncRequest) SetLang(v string) *UpdateAlertRuleTemplateArmsSyncRequest {
	s.Lang = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncRequest) SetSyncRegionId(v string) *UpdateAlertRuleTemplateArmsSyncRequest {
	s.SyncRegionId = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncRequest) Validate() error {
	return dara.Validate(s)
}
