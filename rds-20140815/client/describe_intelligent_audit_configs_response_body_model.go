// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntelligentAuditConfigsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEnabledCount(v int32) *DescribeIntelligentAuditConfigsResponseBody
	GetEnabledCount() *int32
	SetFailedCount(v int32) *DescribeIntelligentAuditConfigsResponseBody
	GetFailedCount() *int32
	SetItems(v []*DescribeIntelligentAuditConfigsResponseBodyItems) *DescribeIntelligentAuditConfigsResponseBody
	GetItems() []*DescribeIntelligentAuditConfigsResponseBodyItems
	SetNextToken(v string) *DescribeIntelligentAuditConfigsResponseBody
	GetNextToken() *string
	SetPageCount(v int32) *DescribeIntelligentAuditConfigsResponseBody
	GetPageCount() *int32
	SetPendingCount(v int32) *DescribeIntelligentAuditConfigsResponseBody
	GetPendingCount() *int32
	SetRequestId(v string) *DescribeIntelligentAuditConfigsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeIntelligentAuditConfigsResponseBody
	GetTotalCount() *int32
}

type DescribeIntelligentAuditConfigsResponseBody struct {
	// The number of instances for which SQL analysis is enabled.
	//
	// example:
	//
	// 1
	EnabledCount *int32 `json:"EnabledCount,omitempty" xml:"EnabledCount,omitempty"`
	// The number of instances that failed to be queried or configured.
	//
	// example:
	//
	// 1
	FailedCount *int32 `json:"FailedCount,omitempty" xml:"FailedCount,omitempty"`
	// The list of SQL analysis configurations for instances.
	//
	// example:
	//
	// [{"AuditEnabled":false,"AuditRetentionDays":7,"AuditStatus":"ACTIVE","ConfigUpdatedAt":1796083200000,"DBInstanceName":"rm-example","DeliveryMode":"delivery-mode-from-response","Engine":"mysql","ErrorCode":"example","ErrorMessage":"example","KeepOldAudit":false,"LastTaskId":1,"PendingReason":"example","RegionId":"cn-beijing","RetentionCleanupEnabled":false}]
	Items []*DescribeIntelligentAuditConfigsResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The cursor for the next page. An empty value indicates that the last page is reached.
	//
	// example:
	//
	// opaque-token-from-previous-response
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The number of instances returned on the current page.
	//
	// example:
	//
	// 1
	PageCount *int32 `json:"PageCount,omitempty" xml:"PageCount,omitempty"`
	// The number of instances whose configurations are being changed.
	//
	// example:
	//
	// 1
	PendingCount *int32 `json:"PendingCount,omitempty" xml:"PendingCount,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 4C467B38-3910-447D-87BC-AC049166F216
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of returned instances in specified instance mode. This field is not returned in discovery mode.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeIntelligentAuditConfigsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentAuditConfigsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentAuditConfigsResponseBody) GetEnabledCount() *int32 {
	return s.EnabledCount
}

func (s *DescribeIntelligentAuditConfigsResponseBody) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *DescribeIntelligentAuditConfigsResponseBody) GetItems() []*DescribeIntelligentAuditConfigsResponseBodyItems {
	return s.Items
}

func (s *DescribeIntelligentAuditConfigsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeIntelligentAuditConfigsResponseBody) GetPageCount() *int32 {
	return s.PageCount
}

func (s *DescribeIntelligentAuditConfigsResponseBody) GetPendingCount() *int32 {
	return s.PendingCount
}

func (s *DescribeIntelligentAuditConfigsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeIntelligentAuditConfigsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeIntelligentAuditConfigsResponseBody) SetEnabledCount(v int32) *DescribeIntelligentAuditConfigsResponseBody {
	s.EnabledCount = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBody) SetFailedCount(v int32) *DescribeIntelligentAuditConfigsResponseBody {
	s.FailedCount = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBody) SetItems(v []*DescribeIntelligentAuditConfigsResponseBodyItems) *DescribeIntelligentAuditConfigsResponseBody {
	s.Items = v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBody) SetNextToken(v string) *DescribeIntelligentAuditConfigsResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBody) SetPageCount(v int32) *DescribeIntelligentAuditConfigsResponseBody {
	s.PageCount = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBody) SetPendingCount(v int32) *DescribeIntelligentAuditConfigsResponseBody {
	s.PendingCount = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBody) SetRequestId(v string) *DescribeIntelligentAuditConfigsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBody) SetTotalCount(v int32) *DescribeIntelligentAuditConfigsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBody) Validate() error {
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

type DescribeIntelligentAuditConfigsResponseBodyItems struct {
	// The SQL analysis switch flag. This field is read separately from AuditStatus. Do not infer that SQL analysis is enabled based solely on a successful request.
	//
	// example:
	//
	// false
	AuditEnabled *bool `json:"AuditEnabled,omitempty" xml:"AuditEnabled,omitempty"`
	// The retention period of SQL analysis details for the instance, in days. Valid values: 7, 30, 90, 180, and 365. If this parameter is omitted, the existing configuration is retained. The default value for the first configuration is 7.
	//
	// example:
	//
	// 7
	AuditRetentionDays *int32 `json:"AuditRetentionDays,omitempty" xml:"AuditRetentionDays,omitempty"`
	// The current status of SQL analysis. Valid values: DISABLED, PENDING, ACTIVE, FAILED, UNKNOWN, and UNSUPPORTED. PENDING indicates that the configuration is not complete.
	//
	// example:
	//
	// ACTIVE
	AuditStatus *string `json:"AuditStatus,omitempty" xml:"AuditStatus,omitempty"`
	// The time when the configuration was updated. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1796083200000
	ConfigUpdatedAt *int64 `json:"ConfigUpdatedAt,omitempty" xml:"ConfigUpdatedAt,omitempty"`
	// The ID of the ApsaraDB RDS instance. The instance must belong to the current caller account.
	//
	// example:
	//
	// rm-example
	DBInstanceName *string `json:"DBInstanceName,omitempty" xml:"DBInstanceName,omitempty"`
	// The SQL analysis delivery mode returned by the current service. The value is displayed as actually returned. Do not infer billing or completeness based on the name.
	//
	// example:
	//
	// delivery-mode-from-response
	DeliveryMode *string `json:"DeliveryMode,omitempty" xml:"DeliveryMode,omitempty"`
	// The database DPI engine identifier, such as mysql. Do not infer the availability of a specific DPI engine version based on this field.
	//
	// example:
	//
	// mysql
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The error code of the current failed item or task. The actual returned value prevails.
	//
	// example:
	//
	// example
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message of the current failed item or task. Retain the RequestId for troubleshooting.
	//
	// example:
	//
	// example
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Specifies whether to retain the original audit log delivery configuration. If this parameter is omitted, the existing configuration is retained. The default value for the first configuration is true.
	//
	// example:
	//
	// false
	KeepOldAudit *bool `json:"KeepOldAudit,omitempty" xml:"KeepOldAudit,omitempty"`
	// The ID of the most recent SQL analysis change task for the instance. You can use this ID to query the task by calling the DescribeTaskInfo operation.
	//
	// example:
	//
	// 1
	LastTaskId *int64 `json:"LastTaskId,omitempty" xml:"LastTaskId,omitempty"`
	// The current pending or exception reason. An empty value does not independently prove that the task is complete.
	//
	// example:
	//
	// example
	PendingReason *string `json:"PendingReason,omitempty" xml:"PendingReason,omitempty"`
	// The region ID of the instance. The request uses the ApsaraDB RDS endpoint of this region.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The retention period cleanup switch returned by the service. Do not infer that cleanup is enabled based solely on the retention period.
	//
	// example:
	//
	// false
	RetentionCleanupEnabled *bool `json:"RetentionCleanupEnabled,omitempty" xml:"RetentionCleanupEnabled,omitempty"`
}

func (s DescribeIntelligentAuditConfigsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentAuditConfigsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetAuditEnabled() *bool {
	return s.AuditEnabled
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetAuditRetentionDays() *int32 {
	return s.AuditRetentionDays
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetAuditStatus() *string {
	return s.AuditStatus
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetConfigUpdatedAt() *int64 {
	return s.ConfigUpdatedAt
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetDeliveryMode() *string {
	return s.DeliveryMode
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetEngine() *string {
	return s.Engine
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetKeepOldAudit() *bool {
	return s.KeepOldAudit
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetLastTaskId() *int64 {
	return s.LastTaskId
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetPendingReason() *string {
	return s.PendingReason
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) GetRetentionCleanupEnabled() *bool {
	return s.RetentionCleanupEnabled
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetAuditEnabled(v bool) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.AuditEnabled = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetAuditRetentionDays(v int32) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.AuditRetentionDays = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetAuditStatus(v string) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.AuditStatus = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetConfigUpdatedAt(v int64) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.ConfigUpdatedAt = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetDBInstanceName(v string) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.DBInstanceName = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetDeliveryMode(v string) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.DeliveryMode = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetEngine(v string) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.Engine = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetErrorCode(v string) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.ErrorCode = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetErrorMessage(v string) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.ErrorMessage = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetKeepOldAudit(v bool) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.KeepOldAudit = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetLastTaskId(v int64) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.LastTaskId = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetPendingReason(v string) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.PendingReason = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetRegionId(v string) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.RegionId = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) SetRetentionCleanupEnabled(v bool) *DescribeIntelligentAuditConfigsResponseBodyItems {
	s.RetentionCleanupEnabled = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
