// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyIntelligentAuditRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuditRetentionDays(v int32) *ModifyIntelligentAuditRequest
	GetAuditRetentionDays() *int32
	SetAuditSwitch(v string) *ModifyIntelligentAuditRequest
	GetAuditSwitch() *string
	SetDBInstanceName(v string) *ModifyIntelligentAuditRequest
	GetDBInstanceName() *string
	SetKeepOldAudit(v bool) *ModifyIntelligentAuditRequest
	GetKeepOldAudit() *bool
	SetRegionId(v string) *ModifyIntelligentAuditRequest
	GetRegionId() *string
}

type ModifyIntelligentAuditRequest struct {
	// The retention period of SQL analysis logs, in days. When you enable the feature through the API for the first time, the default value is 7 days. When you modify an existing configuration, omitting this parameter retains the original setting.
	//
	// example:
	//
	// 30
	AuditRetentionDays *int32 `json:"AuditRetentionDays,omitempty" xml:"AuditRetentionDays,omitempty"`
	// The SQL analysis switch. Valid values:
	//
	// - **enable**: enables SQL analysis.
	//
	// - **disable**: disables SQL analysis.
	//
	// This parameter is required.
	//
	// example:
	//
	// enable
	AuditSwitch *string `json:"AuditSwitch,omitempty" xml:"AuditSwitch,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-uf6wjk5xxxxxxx
	DBInstanceName *string `json:"DBInstanceName,omitempty" xml:"DBInstanceName,omitempty"`
	// Specifies whether to retain the legacy Simple Log Service (SLS) audit log delivery. If this parameter is omitted, the existing configuration is retained. Default value for first-time enabling: **true**. Valid values:
	//
	// - **true**: retains the legacy SLS audit log delivery.
	//
	// - **false**: does not retain the legacy SLS audit log delivery.
	//
	// example:
	//
	// true
	KeepOldAudit *bool `json:"KeepOldAudit,omitempty" xml:"KeepOldAudit,omitempty"`
	// The region ID. You can call DescribeRegions to query the region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyIntelligentAuditRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyIntelligentAuditRequest) GoString() string {
	return s.String()
}

func (s *ModifyIntelligentAuditRequest) GetAuditRetentionDays() *int32 {
	return s.AuditRetentionDays
}

func (s *ModifyIntelligentAuditRequest) GetAuditSwitch() *string {
	return s.AuditSwitch
}

func (s *ModifyIntelligentAuditRequest) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *ModifyIntelligentAuditRequest) GetKeepOldAudit() *bool {
	return s.KeepOldAudit
}

func (s *ModifyIntelligentAuditRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyIntelligentAuditRequest) SetAuditRetentionDays(v int32) *ModifyIntelligentAuditRequest {
	s.AuditRetentionDays = &v
	return s
}

func (s *ModifyIntelligentAuditRequest) SetAuditSwitch(v string) *ModifyIntelligentAuditRequest {
	s.AuditSwitch = &v
	return s
}

func (s *ModifyIntelligentAuditRequest) SetDBInstanceName(v string) *ModifyIntelligentAuditRequest {
	s.DBInstanceName = &v
	return s
}

func (s *ModifyIntelligentAuditRequest) SetKeepOldAudit(v bool) *ModifyIntelligentAuditRequest {
	s.KeepOldAudit = &v
	return s
}

func (s *ModifyIntelligentAuditRequest) SetRegionId(v string) *ModifyIntelligentAuditRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyIntelligentAuditRequest) Validate() error {
	return dara.Validate(s)
}
