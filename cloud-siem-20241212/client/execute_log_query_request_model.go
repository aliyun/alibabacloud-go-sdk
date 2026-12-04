// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteLogQueryRequest interface {
  dara.Model
  String() string
  GoString() string
  SetEndTime(v string) *ExecuteLogQueryRequest
  GetEndTime() *string 
  SetExtendContentPacked(v string) *ExecuteLogQueryRequest
  GetExtendContentPacked() *string 
  SetLang(v string) *ExecuteLogQueryRequest
  GetLang() *string 
  SetLogCondition(v string) *ExecuteLogQueryRequest
  GetLogCondition() *string 
  SetLogProjectName(v string) *ExecuteLogQueryRequest
  GetLogProjectName() *string 
  SetLogQuery(v string) *ExecuteLogQueryRequest
  GetLogQuery() *string 
  SetLogRegionId(v string) *ExecuteLogQueryRequest
  GetLogRegionId() *string 
  SetLogStoreName(v string) *ExecuteLogQueryRequest
  GetLogStoreName() *string 
  SetLogUserId(v int64) *ExecuteLogQueryRequest
  GetLogUserId() *int64 
  SetNormalizationSchemaId(v string) *ExecuteLogQueryRequest
  GetNormalizationSchemaId() *string 
  SetRegionId(v string) *ExecuteLogQueryRequest
  GetRegionId() *string 
  SetRoleFor(v int64) *ExecuteLogQueryRequest
  GetRoleFor() *int64 
  SetStartTime(v string) *ExecuteLogQueryRequest
  GetStartTime() *string 
}

type ExecuteLogQueryRequest struct {
  // The end time. The value is a UNIX timestamp in milliseconds.
  // 
  // example:
  // 
  // 1733269771123
  EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
  // Specifies whether to pack non-standard fields into the extend_content extension field. Valid values:
  // 
  // - enabled: Enabled.
  // 
  // - disabled: Disabled.
  // 
  // example:
  // 
  // enabled
  ExtendContentPacked *string `json:"ExtendContentPacked,omitempty" xml:"ExtendContentPacked,omitempty"`
  // The language of the response message. Valid values:
  // 
  // - **zh*	- (default): Chinese.
  // 
  // - **en**: English. This parameter is actually required. If it is not provided, the service returns a 400 error. Explicitly specify zh or en.
  // 
  // example:
  // 
  // zh
  Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
  // The log query conditions.
  // 
  // example:
  // 
  // {\"alert_level\":[\"5\",\"4\",\"3\",\"2\",\"1\"]}
  LogCondition *string `json:"LogCondition,omitempty" xml:"LogCondition,omitempty"`
  // The name of the Simple Log Service project. This parameter is actually required when you execute a log query.
  // 
  // example:
  // 
  // slsaudit-center-173326*******-cn-hangzhou
  LogProjectName *string `json:"LogProjectName,omitempty" xml:"LogProjectName,omitempty"`
  // The Simple Log Service query statement.
  // 
  // example:
  // 
  // src_ip: 192.0.2.10 and dst_ip: 198.51.100.20 | select count(*) as total
  LogQuery *string `json:"LogQuery,omitempty" xml:"LogQuery,omitempty"`
  // The ID of the log storage region. This parameter is actually required when you execute a log query.
  // 
  // example:
  // 
  // cn-hangzhou
  LogRegionId *string `json:"LogRegionId,omitempty" xml:"LogRegionId,omitempty"`
  // The name of the Simple Log Service project. This parameter is actually required when you execute a log query.
  // 
  // example:
  // 
  // huawei-cn-cfw
  LogStoreName *string `json:"LogStoreName,omitempty" xml:"LogStoreName,omitempty"`
  // The ID of the user for data ingestion.
  // 
  // example:
  // 
  // 173326*******
  LogUserId *int64 `json:"LogUserId,omitempty" xml:"LogUserId,omitempty"`
  // The ID of the normalization schema. This parameter is required if packing is enabled.
  // 
  // example:
  // 
  // WAF_ALERT_ACTIVITY
  NormalizationSchemaId *string `json:"NormalizationSchemaId,omitempty" xml:"NormalizationSchemaId,omitempty"`
  // The region where the data management center of Threat Analysis is located. Select the region of the management center based on the region where your assets are located. Valid values:
  // 
  // - cn-hangzhou: The assets are located in the Chinese mainland.
  // 
  // - ap-southeast-1: The assets are located outside the Chinese mainland.
  // 
  // example:
  // 
  // cn-hangzhou
  RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
  // The ID of the user whose perspective the administrator switches to.
  // 
  // example:
  // 
  // 173326*******
  RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
  // The start time. The value is a UNIX timestamp in milliseconds.
  // 
  // example:
  // 
  // 1733269771123
  StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ExecuteLogQueryRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecuteLogQueryRequest) GoString() string {
  return s.String()
}

func (s *ExecuteLogQueryRequest) GetEndTime() *string  {
  return s.EndTime
}

func (s *ExecuteLogQueryRequest) GetExtendContentPacked() *string  {
  return s.ExtendContentPacked
}

func (s *ExecuteLogQueryRequest) GetLang() *string  {
  return s.Lang
}

func (s *ExecuteLogQueryRequest) GetLogCondition() *string  {
  return s.LogCondition
}

func (s *ExecuteLogQueryRequest) GetLogProjectName() *string  {
  return s.LogProjectName
}

func (s *ExecuteLogQueryRequest) GetLogQuery() *string  {
  return s.LogQuery
}

func (s *ExecuteLogQueryRequest) GetLogRegionId() *string  {
  return s.LogRegionId
}

func (s *ExecuteLogQueryRequest) GetLogStoreName() *string  {
  return s.LogStoreName
}

func (s *ExecuteLogQueryRequest) GetLogUserId() *int64  {
  return s.LogUserId
}

func (s *ExecuteLogQueryRequest) GetNormalizationSchemaId() *string  {
  return s.NormalizationSchemaId
}

func (s *ExecuteLogQueryRequest) GetRegionId() *string  {
  return s.RegionId
}

func (s *ExecuteLogQueryRequest) GetRoleFor() *int64  {
  return s.RoleFor
}

func (s *ExecuteLogQueryRequest) GetStartTime() *string  {
  return s.StartTime
}

func (s *ExecuteLogQueryRequest) SetEndTime(v string) *ExecuteLogQueryRequest {
  s.EndTime = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetExtendContentPacked(v string) *ExecuteLogQueryRequest {
  s.ExtendContentPacked = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetLang(v string) *ExecuteLogQueryRequest {
  s.Lang = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetLogCondition(v string) *ExecuteLogQueryRequest {
  s.LogCondition = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetLogProjectName(v string) *ExecuteLogQueryRequest {
  s.LogProjectName = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetLogQuery(v string) *ExecuteLogQueryRequest {
  s.LogQuery = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetLogRegionId(v string) *ExecuteLogQueryRequest {
  s.LogRegionId = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetLogStoreName(v string) *ExecuteLogQueryRequest {
  s.LogStoreName = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetLogUserId(v int64) *ExecuteLogQueryRequest {
  s.LogUserId = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetNormalizationSchemaId(v string) *ExecuteLogQueryRequest {
  s.NormalizationSchemaId = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetRegionId(v string) *ExecuteLogQueryRequest {
  s.RegionId = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetRoleFor(v int64) *ExecuteLogQueryRequest {
  s.RoleFor = &v
  return s
}

func (s *ExecuteLogQueryRequest) SetStartTime(v string) *ExecuteLogQueryRequest {
  s.StartTime = &v
  return s
}

func (s *ExecuteLogQueryRequest) Validate() error {
  return dara.Validate(s)
}

