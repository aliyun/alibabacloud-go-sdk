// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyNoticeConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizType(v string) *ModifyNoticeConfigRequest
	GetBizType() *string
	SetClientToken(v string) *ModifyNoticeConfigRequest
	GetClientToken() *string
	SetDryRun(v bool) *ModifyNoticeConfigRequest
	GetDryRun() *bool
	SetFocusLevel(v string) *ModifyNoticeConfigRequest
	GetFocusLevel() *string
	SetProject(v string) *ModifyNoticeConfigRequest
	GetProject() *string
	SetResourceDirectoryAccountId(v int64) *ModifyNoticeConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetRoute(v int32) *ModifyNoticeConfigRequest
	GetRoute() *int32
	SetSourceIp(v string) *ModifyNoticeConfigRequest
	GetSourceIp() *string
	SetTimeLimit(v int32) *ModifyNoticeConfigRequest
	GetTimeLimit() *int32
}

type ModifyNoticeConfigRequest struct {
	// The notification configuration type. Default value: SMS, email, and internal message. Valid values:
	//
	// - **cms**: CloudMonitor push notification.
	//
	// example:
	//
	// cms
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The client token that is used to ensure the idempotence of the request. Use different tokens for different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - true: Only prechecks the request without performing the actual operation.
	//
	// - false: Performs the actual operation.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The focus level. Separate multiple levels with commas.
	//
	// When Project is **yundun_soar_incident_generate*	- or **yundun_soar_incident_update**, valid values:
	//
	// - **CRITICAL**: Critical.
	//
	// - **HIGH**: High.
	//
	// - **MEDIUM**: Medium.
	//
	// - **LOW**: Low.
	//
	// - **INFO**: Info.
	//
	// When Project is **yundun_sas_antiransomware_task**, valid values:
	//
	// - **Success**: Execution succeeded.
	//
	// - **Failed**: Execution failed.
	//
	// example:
	//
	// CRITICAL,HIGH
	FocusLevel *string `json:"FocusLevel,omitempty" xml:"FocusLevel,omitempty"`
	// ### Project identity
	//
	// #### When the BizType field is empty: Valid values
	//
	// - **yundun_security_Weekreport**: Security weekly report (email only).
	//
	// - **sas_healthcheck**: Baseline check.
	//
	// - **yundun_defennce_antiRansomware_overflow**: Anti-ransomware storage quota exceeded.
	//
	// - **yundun_sas_cloudsiem_log**: Threat analysis log quota exceeded reminder.
	//
	// - **sas_suspicious**: Security alert.
	//
	// - **yundun_aegis_AV_true**: Precision defense.
	//
	// - **yundun_sas_ak_leakage AccessKey**: AccessKey leak intelligence.
	//
	// - **yundun_sas_config_alert**: Cloud platform configuration check.
	//
	// - **yundun_sas_vul_Emergency**: Emergency vulnerability intelligence.
	//
	// - **yundun_webguard_event**: Web tamper-proofing.
	//
	// - **yundun_sas_cloud_native_firewall**: Container firewall anomaly alert notification (email only).
	//
	// - **yundun_sas_cloud_native_firewall_Defense**: Container firewall proactive defense notification (email only).
	//
	// - **yundun_IP_Blocking**: Malicious IP blocking alerting notification.
	//
	// - **yundun_sas_anti_virus_config**: Virus scan notification.
	//
	// - **yundun_sas_log**: Log quota exceeded.
	//
	// - **yundun_honeypot_alarm**: Cloud honeypot alerting.
	//
	// - **aliyun_rasp_alarm**: Application protection alerting.
	//
	// - **yundun_soar_incident_generate**: New security event.
	//
	// - **yundun_soar_incident_update**: Updated security event.
	//
	// > **yundun_security_Weekreport*	- is used to send a weekly report to notify you of unhandled vulnerabilities.
	//
	// ---
	//
	// #### When the BizType field is cms: Valid values
	//
	// - **Vul_event**: Vulnerability result details.
	//
	// - **Hc_summary**: Baseline check result summary.
	//
	// - **Cspm_summary**: Cloud Security Posture Management (CSPM) result summary.
	//
	// - **Vul_summary**: Vulnerability result summary.
	//
	// - **Agentless_event**: Agentless detection result details.
	//
	// - **Filedetect_event**: Malicious file SDK result details.
	//
	// - **Rasp_event**: Application protection result details.
	//
	// example:
	//
	// yundun_webguard_event
	Project *string `json:"Project,omitempty" xml:"Project,omitempty"`
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// ### Notification methods
	//
	// #### When BizType is empty
	//
	// - 0: Disabled.
	//
	// - 1: SMS notifications enabled.
	//
	// - 2: Email notifications enabled.
	//
	// - 4: Internal message notifications enabled.
	//
	// - 3: SMS and email notifications enabled.
	//
	// - 5: SMS and internal message notifications enabled.
	//
	// - 6: Email and internal message notifications enabled.
	//
	// - 7: SMS, email, and internal message notifications enabled.
	//
	// #### When BizType is cms
	//
	// - 0: cms push notifications disabled.
	//
	// - 1: cms push notifications enabled.
	//
	// example:
	//
	// 4
	Route *int32 `json:"Route,omitempty" xml:"Route,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 42.178.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// ### Notification time limit
	//
	// #### When the BizType field is empty: Valid values
	//
	// - **0**: No limit.
	//
	// - **1**: Send notifications between 08:00 and 22:00.
	//
	// #### When the BizType field is cms: Description
	//
	// Specifies the push frequency limit in seconds. The minimum value is **60**.
	//
	// example:
	//
	// 1
	TimeLimit *int32 `json:"TimeLimit,omitempty" xml:"TimeLimit,omitempty"`
}

func (s ModifyNoticeConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyNoticeConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyNoticeConfigRequest) GetBizType() *string {
	return s.BizType
}

func (s *ModifyNoticeConfigRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyNoticeConfigRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyNoticeConfigRequest) GetFocusLevel() *string {
	return s.FocusLevel
}

func (s *ModifyNoticeConfigRequest) GetProject() *string {
	return s.Project
}

func (s *ModifyNoticeConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyNoticeConfigRequest) GetRoute() *int32 {
	return s.Route
}

func (s *ModifyNoticeConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ModifyNoticeConfigRequest) GetTimeLimit() *int32 {
	return s.TimeLimit
}

func (s *ModifyNoticeConfigRequest) SetBizType(v string) *ModifyNoticeConfigRequest {
	s.BizType = &v
	return s
}

func (s *ModifyNoticeConfigRequest) SetClientToken(v string) *ModifyNoticeConfigRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyNoticeConfigRequest) SetDryRun(v bool) *ModifyNoticeConfigRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyNoticeConfigRequest) SetFocusLevel(v string) *ModifyNoticeConfigRequest {
	s.FocusLevel = &v
	return s
}

func (s *ModifyNoticeConfigRequest) SetProject(v string) *ModifyNoticeConfigRequest {
	s.Project = &v
	return s
}

func (s *ModifyNoticeConfigRequest) SetResourceDirectoryAccountId(v int64) *ModifyNoticeConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyNoticeConfigRequest) SetRoute(v int32) *ModifyNoticeConfigRequest {
	s.Route = &v
	return s
}

func (s *ModifyNoticeConfigRequest) SetSourceIp(v string) *ModifyNoticeConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *ModifyNoticeConfigRequest) SetTimeLimit(v int32) *ModifyNoticeConfigRequest {
	s.TimeLimit = &v
	return s
}

func (s *ModifyNoticeConfigRequest) Validate() error {
	return dara.Validate(s)
}
