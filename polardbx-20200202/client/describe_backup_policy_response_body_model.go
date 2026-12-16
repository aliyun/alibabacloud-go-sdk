// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeBackupPolicyResponseBodyData) *DescribeBackupPolicyResponseBody
	GetData() *DescribeBackupPolicyResponseBodyData
	SetMessage(v string) *DescribeBackupPolicyResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeBackupPolicyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeBackupPolicyResponseBody
	GetSuccess() *bool
}

type DescribeBackupPolicyResponseBody struct {
	// The response body.
	Data *DescribeBackupPolicyResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The returned message. If the request is successful, success is returned. If an error occurs, the corresponding error code is returned.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// B87E2AB3-B7C9-4394-9160-7F639F732031
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeBackupPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeBackupPolicyResponseBody) GetData() *DescribeBackupPolicyResponseBodyData {
	return s.Data
}

func (s *DescribeBackupPolicyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeBackupPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeBackupPolicyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeBackupPolicyResponseBody) SetData(v *DescribeBackupPolicyResponseBodyData) *DescribeBackupPolicyResponseBody {
	s.Data = v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetMessage(v string) *DescribeBackupPolicyResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetRequestId(v string) *DescribeBackupPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetSuccess(v bool) *DescribeBackupPolicyResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeBackupPolicyResponseBodyData struct {
	// The backup cycle. You must specify at least 2 days. The value is a 7-digit number. Each digit from left to right indicates whether backup is enabled from Monday to Sunday. A value of 0 indicates that backup is disabled, and a value of 1 indicates that backup is enabled:
	//
	// - First digit: Monday
	//
	// - Second digit: Tuesday
	//
	// - Third digit: Wednesday
	//
	// - Fourth digit: Thursday
	//
	// - Fifth digit: Friday
	//
	// - Sixth digit: Saturday
	//
	// - Seventh digit: Sunday
	//
	// example:
	//
	// 1001000
	BackupPeriod *string `json:"BackupPeriod,omitempty" xml:"BackupPeriod,omitempty"`
	// The start time of the daily backup, in UTC.
	//
	// example:
	//
	// 03:00Z
	BackupPlanBegin *string `json:"BackupPlanBegin,omitempty" xml:"BackupPlanBegin,omitempty"`
	// The retention period of backup sets, in days.
	//
	// example:
	//
	// 30
	BackupSetRetention *int32 `json:"BackupSetRetention,omitempty" xml:"BackupSetRetention,omitempty"`
	// The backup type. A value of 0 indicates quick backup.
	//
	// example:
	//
	// 0
	BackupType *string `json:"BackupType,omitempty" xml:"BackupType,omitempty"`
	// The backup method. Valid values:
	//
	// - **P**: physical backup
	//
	// - **L**: logical backup
	//
	// example:
	//
	// P
	BackupWay *string `json:"BackupWay,omitempty" xml:"BackupWay,omitempty"`
	// The interval for cold data backups, in days. Valid values: 1 to 59.
	//
	// example:
	//
	// 30
	ColdDataBackupInterval *int32 `json:"ColdDataBackupInterval,omitempty" xml:"ColdDataBackupInterval,omitempty"`
	// The retention period of cold data backups, in days.
	//
	// example:
	//
	// 30
	ColdDataBackupRetention *int32 `json:"ColdDataBackupRetention,omitempty" xml:"ColdDataBackupRetention,omitempty"`
	// The retention period of cross-region data backups, in days.
	//
	// example:
	//
	// 30
	CrossRegionDataBackupRetention *int32 `json:"CrossRegionDataBackupRetention,omitempty" xml:"CrossRegionDataBackupRetention,omitempty"`
	// The number of days selected for cross-region backups.
	//
	// example:
	//
	// 3,7,1,5,6,2,4
	CrossRegionFilterValue *string `json:"CrossRegionFilterValue,omitempty" xml:"CrossRegionFilterValue,omitempty"`
	// The retention period of cross-region log backups, in days.
	//
	// example:
	//
	// 30
	CrossRegionLogBackupRetention *int32 `json:"CrossRegionLogBackupRetention,omitempty" xml:"CrossRegionLogBackupRetention,omitempty"`
	// The name of the instance.
	//
	// example:
	//
	// pxc-hzjasdyuoo
	DBInstanceName *string `json:"DBInstanceName,omitempty" xml:"DBInstanceName,omitempty"`
	// The destination region for cross-region backups.
	//
	// example:
	//
	// cn-shanghai
	DestCrossRegion *string `json:"DestCrossRegion,omitempty" xml:"DestCrossRegion,omitempty"`
	// Indicates whether immutable backup is enabled. A value of true indicates that immutable backup is enabled, and a value of false indicates that immutable backup is disabled. After immutable backup is enabled, it cannot be disabled.
	EnableImmutableBackup *bool `json:"EnableImmutableBackup,omitempty" xml:"EnableImmutableBackup,omitempty"`
	// Indicates whether binary logs are forcibly cleared when the instance space usage is excessively high. A value of 1 indicates yes, and a value of 0 indicates no.
	//
	// example:
	//
	// 1
	ForceCleanOnHighSpaceUsage *int32 `json:"ForceCleanOnHighSpaceUsage,omitempty" xml:"ForceCleanOnHighSpaceUsage,omitempty"`
	// Indicates whether cross-region data backup is enabled. Default value: false.
	IsCrossRegionDataBackupEnabled *bool `json:"IsCrossRegionDataBackupEnabled,omitempty" xml:"IsCrossRegionDataBackupEnabled,omitempty"`
	// Indicates whether cross-region log backup is enabled. Default value: false.
	IsCrossRegionLogBackupEnabled *bool `json:"IsCrossRegionLogBackupEnabled,omitempty" xml:"IsCrossRegionLogBackupEnabled,omitempty"`
	// Indicates whether backup is enabled. The value is fixed to 1, which indicates that backup is enabled.
	//
	// example:
	//
	// 1
	IsEnabled *int32 `json:"IsEnabled,omitempty" xml:"IsEnabled,omitempty"`
	// The retention period of local log backups, in hours. Valid values: 0 to 168 (7 × 24). A value of 0 indicates that log backups are not retained. Default value: 7.
	//
	// example:
	//
	// 7
	LocalLogRetention *int32 `json:"LocalLogRetention,omitempty" xml:"LocalLogRetention,omitempty"`
	// The number of local binary logs to retain. Valid values: 6 to 100. Default value: 60.
	//
	// example:
	//
	// 60
	LocalLogRetentionNumber *int32 `json:"LocalLogRetentionNumber,omitempty" xml:"LocalLogRetentionNumber,omitempty"`
	// The maximum space usage for binary logs. The parameter value ranges from 0 to 50. This is a loop space. Default value: 30.
	//
	// example:
	//
	// 30
	LogLocalRetentionSpace *int32 `json:"LogLocalRetentionSpace,omitempty" xml:"LogLocalRetentionSpace,omitempty"`
	// The retention period of remote log backups, in days. Valid values: 7 to 730. Default value: 7.
	//
	// example:
	//
	// 7
	RemoveLogRetention *int32 `json:"RemoveLogRetention,omitempty" xml:"RemoveLogRetention,omitempty"`
}

func (s DescribeBackupPolicyResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPolicyResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeBackupPolicyResponseBodyData) GetBackupPeriod() *string {
	return s.BackupPeriod
}

func (s *DescribeBackupPolicyResponseBodyData) GetBackupPlanBegin() *string {
	return s.BackupPlanBegin
}

func (s *DescribeBackupPolicyResponseBodyData) GetBackupSetRetention() *int32 {
	return s.BackupSetRetention
}

func (s *DescribeBackupPolicyResponseBodyData) GetBackupType() *string {
	return s.BackupType
}

func (s *DescribeBackupPolicyResponseBodyData) GetBackupWay() *string {
	return s.BackupWay
}

func (s *DescribeBackupPolicyResponseBodyData) GetColdDataBackupInterval() *int32 {
	return s.ColdDataBackupInterval
}

func (s *DescribeBackupPolicyResponseBodyData) GetColdDataBackupRetention() *int32 {
	return s.ColdDataBackupRetention
}

func (s *DescribeBackupPolicyResponseBodyData) GetCrossRegionDataBackupRetention() *int32 {
	return s.CrossRegionDataBackupRetention
}

func (s *DescribeBackupPolicyResponseBodyData) GetCrossRegionFilterValue() *string {
	return s.CrossRegionFilterValue
}

func (s *DescribeBackupPolicyResponseBodyData) GetCrossRegionLogBackupRetention() *int32 {
	return s.CrossRegionLogBackupRetention
}

func (s *DescribeBackupPolicyResponseBodyData) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *DescribeBackupPolicyResponseBodyData) GetDestCrossRegion() *string {
	return s.DestCrossRegion
}

func (s *DescribeBackupPolicyResponseBodyData) GetEnableImmutableBackup() *bool {
	return s.EnableImmutableBackup
}

func (s *DescribeBackupPolicyResponseBodyData) GetForceCleanOnHighSpaceUsage() *int32 {
	return s.ForceCleanOnHighSpaceUsage
}

func (s *DescribeBackupPolicyResponseBodyData) GetIsCrossRegionDataBackupEnabled() *bool {
	return s.IsCrossRegionDataBackupEnabled
}

func (s *DescribeBackupPolicyResponseBodyData) GetIsCrossRegionLogBackupEnabled() *bool {
	return s.IsCrossRegionLogBackupEnabled
}

func (s *DescribeBackupPolicyResponseBodyData) GetIsEnabled() *int32 {
	return s.IsEnabled
}

func (s *DescribeBackupPolicyResponseBodyData) GetLocalLogRetention() *int32 {
	return s.LocalLogRetention
}

func (s *DescribeBackupPolicyResponseBodyData) GetLocalLogRetentionNumber() *int32 {
	return s.LocalLogRetentionNumber
}

func (s *DescribeBackupPolicyResponseBodyData) GetLogLocalRetentionSpace() *int32 {
	return s.LogLocalRetentionSpace
}

func (s *DescribeBackupPolicyResponseBodyData) GetRemoveLogRetention() *int32 {
	return s.RemoveLogRetention
}

func (s *DescribeBackupPolicyResponseBodyData) SetBackupPeriod(v string) *DescribeBackupPolicyResponseBodyData {
	s.BackupPeriod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetBackupPlanBegin(v string) *DescribeBackupPolicyResponseBodyData {
	s.BackupPlanBegin = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetBackupSetRetention(v int32) *DescribeBackupPolicyResponseBodyData {
	s.BackupSetRetention = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetBackupType(v string) *DescribeBackupPolicyResponseBodyData {
	s.BackupType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetBackupWay(v string) *DescribeBackupPolicyResponseBodyData {
	s.BackupWay = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetColdDataBackupInterval(v int32) *DescribeBackupPolicyResponseBodyData {
	s.ColdDataBackupInterval = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetColdDataBackupRetention(v int32) *DescribeBackupPolicyResponseBodyData {
	s.ColdDataBackupRetention = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetCrossRegionDataBackupRetention(v int32) *DescribeBackupPolicyResponseBodyData {
	s.CrossRegionDataBackupRetention = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetCrossRegionFilterValue(v string) *DescribeBackupPolicyResponseBodyData {
	s.CrossRegionFilterValue = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetCrossRegionLogBackupRetention(v int32) *DescribeBackupPolicyResponseBodyData {
	s.CrossRegionLogBackupRetention = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetDBInstanceName(v string) *DescribeBackupPolicyResponseBodyData {
	s.DBInstanceName = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetDestCrossRegion(v string) *DescribeBackupPolicyResponseBodyData {
	s.DestCrossRegion = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetEnableImmutableBackup(v bool) *DescribeBackupPolicyResponseBodyData {
	s.EnableImmutableBackup = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetForceCleanOnHighSpaceUsage(v int32) *DescribeBackupPolicyResponseBodyData {
	s.ForceCleanOnHighSpaceUsage = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetIsCrossRegionDataBackupEnabled(v bool) *DescribeBackupPolicyResponseBodyData {
	s.IsCrossRegionDataBackupEnabled = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetIsCrossRegionLogBackupEnabled(v bool) *DescribeBackupPolicyResponseBodyData {
	s.IsCrossRegionLogBackupEnabled = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetIsEnabled(v int32) *DescribeBackupPolicyResponseBodyData {
	s.IsEnabled = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetLocalLogRetention(v int32) *DescribeBackupPolicyResponseBodyData {
	s.LocalLogRetention = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetLocalLogRetentionNumber(v int32) *DescribeBackupPolicyResponseBodyData {
	s.LocalLogRetentionNumber = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetLogLocalRetentionSpace(v int32) *DescribeBackupPolicyResponseBodyData {
	s.LogLocalRetentionSpace = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) SetRemoveLogRetention(v int32) *DescribeBackupPolicyResponseBodyData {
	s.RemoveLogRetention = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyData) Validate() error {
	return dara.Validate(s)
}
