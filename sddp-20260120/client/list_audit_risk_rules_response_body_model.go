// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAuditRiskRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListAuditRiskRulesResponseBody
	GetCurrentPage() *int32
	SetItems(v []*ListAuditRiskRulesResponseBodyItems) *ListAuditRiskRulesResponseBody
	GetItems() []*ListAuditRiskRulesResponseBodyItems
	SetPageSize(v int32) *ListAuditRiskRulesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListAuditRiskRulesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListAuditRiskRulesResponseBody
	GetTotalCount() *int32
}

type ListAuditRiskRulesResponseBody struct {
	// The page number of the returned results.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The list of audit risk rule records on the current page.
	Items []*ListAuditRiskRulesResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the API request.
	//
	// example:
	//
	// B0A9109F-3413-4C7C-8E56-16C3EF8159A2
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of rule records that meet the query conditions.
	//
	// example:
	//
	// 65
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAuditRiskRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAuditRiskRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAuditRiskRulesResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListAuditRiskRulesResponseBody) GetItems() []*ListAuditRiskRulesResponseBodyItems {
	return s.Items
}

func (s *ListAuditRiskRulesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAuditRiskRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAuditRiskRulesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAuditRiskRulesResponseBody) SetCurrentPage(v int32) *ListAuditRiskRulesResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *ListAuditRiskRulesResponseBody) SetItems(v []*ListAuditRiskRulesResponseBodyItems) *ListAuditRiskRulesResponseBody {
	s.Items = v
	return s
}

func (s *ListAuditRiskRulesResponseBody) SetPageSize(v int32) *ListAuditRiskRulesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListAuditRiskRulesResponseBody) SetRequestId(v string) *ListAuditRiskRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAuditRiskRulesResponseBody) SetTotalCount(v int32) *ListAuditRiskRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAuditRiskRulesResponseBodyItems struct {
	// The number of unhandled alerts in the risk record.
	//
	// example:
	//
	// 0
	AlarmCount *int64 `json:"AlarmCount,omitempty" xml:"AlarmCount,omitempty"`
	// The source of the alert. Valid values: `DSC` (audit alerts) and `DSC_SLOW_SQL` (slow query logs).
	//
	// example:
	//
	// DSC
	AlarmSource *string `json:"AlarmSource,omitempty" xml:"AlarmSource,omitempty"`
	// The alert frequency calculated over a 24-hour period, expressed as the number of alerts per day, such as `1 alert/day`.
	//
	// example:
	//
	// 1 alert/day
	AlertFrequency *string `json:"AlertFrequency,omitempty" xml:"AlertFrequency,omitempty"`
	// The number of client IP addresses involved in unhandled alerts. The IP addresses are deduplicated by client IP address (`ClientIp`).
	//
	// example:
	//
	// 0
	ClientIpCount *int64 `json:"ClientIpCount,omitempty" xml:"ClientIpCount,omitempty"`
	// The time when the first alert was triggered for the risk record. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1792482468000
	FirstAlarmTime *int64 `json:"FirstAlarmTime,omitempty" xml:"FirstAlarmTime,omitempty"`
	// The time when the risk handling status was marked. The value is a UNIX timestamp in milliseconds. If the risk is unhandled, `0` is returned.
	//
	// example:
	//
	// 1794382155179
	HandleMarkTime *int64 `json:"HandleMarkTime,omitempty" xml:"HandleMarkTime,omitempty"`
	// The risk handling status. Valid values: `UNPROCESSED` (unhandled), `PROCESSING` (processing), `PROCESSED` (handled), `PART_PROCESSED` (partially handled), and `FAIL_PROCESSED` (handling failed).
	//
	// example:
	//
	// PROCESSED
	HandleStatus *string `json:"HandleStatus,omitempty" xml:"HandleStatus,omitempty"`
	// The number of asset instances involved in unhandled alerts. The instances are deduplicated.
	//
	// example:
	//
	// 0
	InstanceCount *int64 `json:"InstanceCount,omitempty" xml:"InstanceCount,omitempty"`
	// The time when the last alert was triggered for the risk record. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1794363206000
	LastAlarmTime *int64 `json:"LastAlarmTime,omitempty" xml:"LastAlarmTime,omitempty"`
	// The IDs of the sensitive data detection models associated with the rule. Multiple IDs are separated by commas (`,`).
	//
	// example:
	//
	// 2535,2591
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The names of the sensitive data detection models associated with the rule. Multiple names are separated by commas (`,`).
	//
	// example:
	//
	// Mobile phone number (Chinese mainland), ID card number (Chinese mainland)
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The code of the cloud service associated with the risk record. Valid values: `ODPS`, `OSS`, `ADS`, `OTS`, `RDS`, `SelfDB`, `DRDS`, `POLARDB`, `GPDB`, `OB`, `MongoDB`, `PPAS`, `DataHub`, `CDP`, `DbAudit`, `DataWorks`, `Redis`, `Dataphin`, `PolarDBX2`, `SLS`, `CPFS`, `Lindorm`, `AiAgent`, and `NAS`.
	//
	// example:
	//
	// ODPS
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The ID of the risk handling record. This parameter is empty if the risk is unhandled.
	//
	// example:
	//
	// 10092
	RiskHandleId *int64 `json:"RiskHandleId,omitempty" xml:"RiskHandleId,omitempty"`
	// The ID of the risk record.
	//
	// example:
	//
	// 10000123456
	RiskId *int64 `json:"RiskId,omitempty" xml:"RiskId,omitempty"`
	// The ID of the category to which the rule belongs.
	//
	// example:
	//
	// 2
	RuleCategoryId *int64 `json:"RuleCategoryId,omitempty" xml:"RuleCategoryId,omitempty"`
	// The name of the category to which the rule belongs.
	//
	// example:
	//
	// SQL injection bypass attempt
	RuleCategoryName *string `json:"RuleCategoryName,omitempty" xml:"RuleCategoryName,omitempty"`
	// The ID of the audit risk rule.
	//
	// example:
	//
	// 10001
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The name of the audit risk rule.
	//
	// example:
	//
	// Abnormal database operation audit
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// Specifies whether AI-based analysis is supported. Valid values: `true` (supported) and `false` (not supported).
	SupportAi *bool `json:"SupportAi,omitempty" xml:"SupportAi,omitempty"`
	// The total number of historical alerts for the risk record.
	//
	// example:
	//
	// 11
	TotalAlarmCount *int64 `json:"TotalAlarmCount,omitempty" xml:"TotalAlarmCount,omitempty"`
	// The total number of client IP addresses involved in historical alerts. The IP addresses are deduplicated by client IP address (`ClientIp`).
	//
	// example:
	//
	// 7
	TotalClientIpCount *int64 `json:"TotalClientIpCount,omitempty" xml:"TotalClientIpCount,omitempty"`
	// The total number of asset instances involved in historical alerts. The instances are deduplicated.
	//
	// example:
	//
	// 3
	TotalInstanceCount *int64 `json:"TotalInstanceCount,omitempty" xml:"TotalInstanceCount,omitempty"`
	// The total number of accounts involved in historical alerts. The accounts are deduplicated by username (`userName`).
	//
	// example:
	//
	// 1
	TotalUserNameCount *int64 `json:"TotalUserNameCount,omitempty" xml:"TotalUserNameCount,omitempty"`
	// The number of accounts involved in unhandled alerts. The accounts are deduplicated by username (`userName`).
	//
	// example:
	//
	// 0
	UserNameCount *int64 `json:"UserNameCount,omitempty" xml:"UserNameCount,omitempty"`
	// The code of the risk level. Valid values: `1` (low risk), `2` (medium risk), and `3` (high risk).
	//
	// example:
	//
	// 3
	WarnLevel *int32 `json:"WarnLevel,omitempty" xml:"WarnLevel,omitempty"`
	// The name of the risk level. Valid values: `Low risk`, `Medium risk`, and `High risk`.
	//
	// example:
	//
	// High risk
	WarnLevelName *string `json:"WarnLevelName,omitempty" xml:"WarnLevelName,omitempty"`
}

func (s ListAuditRiskRulesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListAuditRiskRulesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListAuditRiskRulesResponseBodyItems) GetAlarmCount() *int64 {
	return s.AlarmCount
}

func (s *ListAuditRiskRulesResponseBodyItems) GetAlarmSource() *string {
	return s.AlarmSource
}

func (s *ListAuditRiskRulesResponseBodyItems) GetAlertFrequency() *string {
	return s.AlertFrequency
}

func (s *ListAuditRiskRulesResponseBodyItems) GetClientIpCount() *int64 {
	return s.ClientIpCount
}

func (s *ListAuditRiskRulesResponseBodyItems) GetFirstAlarmTime() *int64 {
	return s.FirstAlarmTime
}

func (s *ListAuditRiskRulesResponseBodyItems) GetHandleMarkTime() *int64 {
	return s.HandleMarkTime
}

func (s *ListAuditRiskRulesResponseBodyItems) GetHandleStatus() *string {
	return s.HandleStatus
}

func (s *ListAuditRiskRulesResponseBodyItems) GetInstanceCount() *int64 {
	return s.InstanceCount
}

func (s *ListAuditRiskRulesResponseBodyItems) GetLastAlarmTime() *int64 {
	return s.LastAlarmTime
}

func (s *ListAuditRiskRulesResponseBodyItems) GetModelId() *string {
	return s.ModelId
}

func (s *ListAuditRiskRulesResponseBodyItems) GetModelName() *string {
	return s.ModelName
}

func (s *ListAuditRiskRulesResponseBodyItems) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListAuditRiskRulesResponseBodyItems) GetRiskHandleId() *int64 {
	return s.RiskHandleId
}

func (s *ListAuditRiskRulesResponseBodyItems) GetRiskId() *int64 {
	return s.RiskId
}

func (s *ListAuditRiskRulesResponseBodyItems) GetRuleCategoryId() *int64 {
	return s.RuleCategoryId
}

func (s *ListAuditRiskRulesResponseBodyItems) GetRuleCategoryName() *string {
	return s.RuleCategoryName
}

func (s *ListAuditRiskRulesResponseBodyItems) GetRuleId() *int64 {
	return s.RuleId
}

func (s *ListAuditRiskRulesResponseBodyItems) GetRuleName() *string {
	return s.RuleName
}

func (s *ListAuditRiskRulesResponseBodyItems) GetSupportAi() *bool {
	return s.SupportAi
}

func (s *ListAuditRiskRulesResponseBodyItems) GetTotalAlarmCount() *int64 {
	return s.TotalAlarmCount
}

func (s *ListAuditRiskRulesResponseBodyItems) GetTotalClientIpCount() *int64 {
	return s.TotalClientIpCount
}

func (s *ListAuditRiskRulesResponseBodyItems) GetTotalInstanceCount() *int64 {
	return s.TotalInstanceCount
}

func (s *ListAuditRiskRulesResponseBodyItems) GetTotalUserNameCount() *int64 {
	return s.TotalUserNameCount
}

func (s *ListAuditRiskRulesResponseBodyItems) GetUserNameCount() *int64 {
	return s.UserNameCount
}

func (s *ListAuditRiskRulesResponseBodyItems) GetWarnLevel() *int32 {
	return s.WarnLevel
}

func (s *ListAuditRiskRulesResponseBodyItems) GetWarnLevelName() *string {
	return s.WarnLevelName
}

func (s *ListAuditRiskRulesResponseBodyItems) SetAlarmCount(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.AlarmCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetAlarmSource(v string) *ListAuditRiskRulesResponseBodyItems {
	s.AlarmSource = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetAlertFrequency(v string) *ListAuditRiskRulesResponseBodyItems {
	s.AlertFrequency = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetClientIpCount(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.ClientIpCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetFirstAlarmTime(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.FirstAlarmTime = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetHandleMarkTime(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.HandleMarkTime = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetHandleStatus(v string) *ListAuditRiskRulesResponseBodyItems {
	s.HandleStatus = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetInstanceCount(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.InstanceCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetLastAlarmTime(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.LastAlarmTime = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetModelId(v string) *ListAuditRiskRulesResponseBodyItems {
	s.ModelId = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetModelName(v string) *ListAuditRiskRulesResponseBodyItems {
	s.ModelName = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetProductCode(v string) *ListAuditRiskRulesResponseBodyItems {
	s.ProductCode = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetRiskHandleId(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.RiskHandleId = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetRiskId(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.RiskId = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetRuleCategoryId(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.RuleCategoryId = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetRuleCategoryName(v string) *ListAuditRiskRulesResponseBodyItems {
	s.RuleCategoryName = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetRuleId(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.RuleId = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetRuleName(v string) *ListAuditRiskRulesResponseBodyItems {
	s.RuleName = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetSupportAi(v bool) *ListAuditRiskRulesResponseBodyItems {
	s.SupportAi = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetTotalAlarmCount(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.TotalAlarmCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetTotalClientIpCount(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.TotalClientIpCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetTotalInstanceCount(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.TotalInstanceCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetTotalUserNameCount(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.TotalUserNameCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetUserNameCount(v int64) *ListAuditRiskRulesResponseBodyItems {
	s.UserNameCount = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetWarnLevel(v int32) *ListAuditRiskRulesResponseBodyItems {
	s.WarnLevel = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) SetWarnLevelName(v string) *ListAuditRiskRulesResponseBodyItems {
	s.WarnLevelName = &v
	return s
}

func (s *ListAuditRiskRulesResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
