// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPushResourceMeasureRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAmount(v int64) *PushResourceMeasureRequest
	GetAmount() *int64
	SetBelongId(v string) *PushResourceMeasureRequest
	GetBelongId() *string
	SetBelongIdType(v string) *PushResourceMeasureRequest
	GetBelongIdType() *string
	SetBizId(v string) *PushResourceMeasureRequest
	GetBizId() *string
	SetMeasureData(v string) *PushResourceMeasureRequest
	GetMeasureData() *string
	SetMetaData(v string) *PushResourceMeasureRequest
	GetMetaData() *string
	SetResourceCode(v string) *PushResourceMeasureRequest
	GetResourceCode() *string
	SetUsageKey(v string) *PushResourceMeasureRequest
	GetUsageKey() *string
	SetUseTime(v string) *PushResourceMeasureRequest
	GetUseTime() *string
	SetUseType(v string) *PushResourceMeasureRequest
	GetUseType() *string
}

type PushResourceMeasureRequest struct {
	// The resource usage.
	//
	// example:
	//
	// 100
	Amount *int64 `json:"Amount,omitempty" xml:"Amount,omitempty"`
	// The owner ID.
	//
	// example:
	//
	// 123456
	BelongId *string `json:"BelongId,omitempty" xml:"BelongId,omitempty"`
	// The type of the owner ID, such as siteId or uid.
	//
	// example:
	//
	// USER
	BelongIdType *string `json:"BelongIdType,omitempty" xml:"BelongIdType,omitempty"`
	// The business ID associated with the current push, such as a session ID, task ID, or file ID.
	//
	// example:
	//
	// WS20250801154628000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The metering data used to flexibly push multiple metrics such as the number of model invocations and token usage. The value must be a JSON string.
	//
	// example:
	//
	// {\"MD5\":\"8ba46100bd898461f0f589704f2fad25\",\"driver\":\"vhd\",\"flag\":\"769\",\"imds_support\":\"v1\",\"io_optimized\":true,\"nvme_supported\":false,\"uefi_preferred\":false}
	MeasureData *string `json:"MeasureData,omitempty" xml:"MeasureData,omitempty"`
	// The business extension metadata. The value must be a JSON string in map format.
	//
	// example:
	//
	// {\"MD5\":\"8ba46100bd898461f0f589704f2fad25\",\"driver\":\"vhd\",\"flag\":\"769\",\"imds_support\":\"v1\",\"io_optimized\":true,\"nvme_supported\":false,\"uefi_preferred\":false}
	MetaData *string `json:"MetaData,omitempty" xml:"MetaData,omitempty"`
	// The resource identifier.
	//
	// example:
	//
	// InspirationTokens
	ResourceCode *string `json:"ResourceCode,omitempty" xml:"ResourceCode,omitempty"`
	// The optional idempotency key for the metering event. This key must be reused for retries of the same business operation. Legacy callers can leave this parameter empty.
	//
	// example:
	//
	// iv1:baas:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	UsageKey *string `json:"UsageKey,omitempty" xml:"UsageKey,omitempty"`
	// The usage time. Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// yyyy-MM-dd HH:mm:ss
	UseTime *string `json:"UseTime,omitempty" xml:"UseTime,omitempty"`
	// The usage type.
	//
	// example:
	//
	// MANUAL_BIZ
	UseType *string `json:"UseType,omitempty" xml:"UseType,omitempty"`
}

func (s PushResourceMeasureRequest) String() string {
	return dara.Prettify(s)
}

func (s PushResourceMeasureRequest) GoString() string {
	return s.String()
}

func (s *PushResourceMeasureRequest) GetAmount() *int64 {
	return s.Amount
}

func (s *PushResourceMeasureRequest) GetBelongId() *string {
	return s.BelongId
}

func (s *PushResourceMeasureRequest) GetBelongIdType() *string {
	return s.BelongIdType
}

func (s *PushResourceMeasureRequest) GetBizId() *string {
	return s.BizId
}

func (s *PushResourceMeasureRequest) GetMeasureData() *string {
	return s.MeasureData
}

func (s *PushResourceMeasureRequest) GetMetaData() *string {
	return s.MetaData
}

func (s *PushResourceMeasureRequest) GetResourceCode() *string {
	return s.ResourceCode
}

func (s *PushResourceMeasureRequest) GetUsageKey() *string {
	return s.UsageKey
}

func (s *PushResourceMeasureRequest) GetUseTime() *string {
	return s.UseTime
}

func (s *PushResourceMeasureRequest) GetUseType() *string {
	return s.UseType
}

func (s *PushResourceMeasureRequest) SetAmount(v int64) *PushResourceMeasureRequest {
	s.Amount = &v
	return s
}

func (s *PushResourceMeasureRequest) SetBelongId(v string) *PushResourceMeasureRequest {
	s.BelongId = &v
	return s
}

func (s *PushResourceMeasureRequest) SetBelongIdType(v string) *PushResourceMeasureRequest {
	s.BelongIdType = &v
	return s
}

func (s *PushResourceMeasureRequest) SetBizId(v string) *PushResourceMeasureRequest {
	s.BizId = &v
	return s
}

func (s *PushResourceMeasureRequest) SetMeasureData(v string) *PushResourceMeasureRequest {
	s.MeasureData = &v
	return s
}

func (s *PushResourceMeasureRequest) SetMetaData(v string) *PushResourceMeasureRequest {
	s.MetaData = &v
	return s
}

func (s *PushResourceMeasureRequest) SetResourceCode(v string) *PushResourceMeasureRequest {
	s.ResourceCode = &v
	return s
}

func (s *PushResourceMeasureRequest) SetUsageKey(v string) *PushResourceMeasureRequest {
	s.UsageKey = &v
	return s
}

func (s *PushResourceMeasureRequest) SetUseTime(v string) *PushResourceMeasureRequest {
	s.UseTime = &v
	return s
}

func (s *PushResourceMeasureRequest) SetUseType(v string) *PushResourceMeasureRequest {
	s.UseType = &v
	return s
}

func (s *PushResourceMeasureRequest) Validate() error {
	return dara.Validate(s)
}
