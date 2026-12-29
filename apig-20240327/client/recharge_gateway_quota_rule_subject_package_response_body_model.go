// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRechargeGatewayQuotaRuleSubjectPackageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBody
	GetCode() *string
	SetData(v *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) *RechargeGatewayQuotaRuleSubjectPackageResponseBody
	GetData() *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData
	SetMessage(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBody
	GetMessage() *string
	SetRequestId(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBody
	GetRequestId() *string
}

type RechargeGatewayQuotaRuleSubjectPackageResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The recharge operation record.
	Data *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// B1E6DA5D-B4CC-57B2-A4D5-8E0900000000
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RechargeGatewayQuotaRuleSubjectPackageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RechargeGatewayQuotaRuleSubjectPackageResponseBody) GoString() string {
	return s.String()
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) GetCode() *string {
	return s.Code
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) GetData() *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	return s.Data
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) SetCode(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBody {
	s.Code = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) SetData(v *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) *RechargeGatewayQuotaRuleSubjectPackageResponseBody {
	s.Data = v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) SetMessage(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBody {
	s.Message = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) SetRequestId(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBody {
	s.RequestId = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RechargeGatewayQuotaRuleSubjectPackageResponseBodyData struct {
	// The configured quota of the supplemental package after the operation, in credits. This value includes the used quota.
	//
	// example:
	//
	// 50
	AfterQuota *string `json:"afterQuota,omitempty" xml:"afterQuota,omitempty"`
	// The configured quota of the supplemental package before the operation, in credits.
	//
	// example:
	//
	// 30
	BeforeQuota *string `json:"beforeQuota,omitempty" xml:"beforeQuota,omitempty"`
	// The number of credits added in this operation. The value is 0 for a reset.
	//
	// example:
	//
	// 20
	Delta *string `json:"delta,omitempty" xml:"delta,omitempty"`
	// The ID of the operation record. Idempotent retries return the same ID.
	//
	// example:
	//
	// 123456
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
	// The time when the operation was accepted. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1797314400
	OperationTime *int64 `json:"operationTime,omitempty" xml:"operationTime,omitempty"`
	// The operation type. RECHARGE indicates a recharge. RESET indicates a reset.
	//
	// example:
	//
	// RECHARGE
	OperationType *string `json:"operationType,omitempty" xml:"operationType,omitempty"`
	// The ID of the operator. For Alibaba Cloud accounts and RAM users, the caller UID is returned. For STS calls, the role ID is returned.
	//
	// example:
	//
	// 1000000000000000
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
	// The period type to which this operation belongs.
	//
	// example:
	//
	// day
	PeriodType *string `json:"periodType,omitempty" xml:"periodType,omitempty"`
	// The period type before the reset. This field is related to resets and is not returned for normal recharges.
	//
	// example:
	//
	// day
	PreviousPeriodType *string `json:"previousPeriodType,omitempty" xml:"previousPeriodType,omitempty"`
	// The end time of the period before the reset. The value is a UNIX timestamp in seconds. This field is related to resets and is not returned for normal recharges.
	//
	// example:
	//
	// 1797350400
	PreviousWindowEnd *int64 `json:"previousWindowEnd,omitempty" xml:"previousWindowEnd,omitempty"`
	// The start time of the period before the reset. The value is a UNIX timestamp in seconds. This field is related to resets and is not returned for normal recharges.
	//
	// example:
	//
	// 1797264000
	PreviousWindowStart *int64 `json:"previousWindowStart,omitempty" xml:"previousWindowStart,omitempty"`
	// The remark for this recharge. The remark can be up to 100 characters in length.
	//
	// example:
	//
	// Temporarily increase test quota
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
	// The source of the reset. MANUAL_RESET indicates a manual reset. ENABLE_CLEAR_HISTORY indicates that historical usage is cleared upon enabling. This field is related to resets and is not returned for normal recharges.
	//
	// example:
	//
	// MANUAL_RESET
	ResetReason *string `json:"resetReason,omitempty" xml:"resetReason,omitempty"`
	// The delivery status. Pending indicates pending delivery. Unknown indicates that the result is pending verification. Effective indicates that the delivery is confirmed. ExpiredBeforeApply indicates that the operation expired before taking effect.
	//
	// example:
	//
	// Effective
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The end time of the period to which the operation belongs. The value is a UNIX timestamp in seconds. After a reset changes the period, the original record still returns the original period.
	//
	// example:
	//
	// 1797350400
	WindowEnd *int64 `json:"windowEnd,omitempty" xml:"windowEnd,omitempty"`
	// The start time of the period to which the operation belongs. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1797264000
	WindowStart *int64 `json:"windowStart,omitempty" xml:"windowStart,omitempty"`
}

func (s RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GoString() string {
	return s.String()
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetAfterQuota() *string {
	return s.AfterQuota
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetBeforeQuota() *string {
	return s.BeforeQuota
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetDelta() *string {
	return s.Delta
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetOperationId() *string {
	return s.OperationId
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetOperationTime() *int64 {
	return s.OperationTime
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetOperationType() *string {
	return s.OperationType
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetOperator() *string {
	return s.Operator
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetPeriodType() *string {
	return s.PeriodType
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetPreviousPeriodType() *string {
	return s.PreviousPeriodType
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetPreviousWindowEnd() *int64 {
	return s.PreviousWindowEnd
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetPreviousWindowStart() *int64 {
	return s.PreviousWindowStart
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetRemark() *string {
	return s.Remark
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetResetReason() *string {
	return s.ResetReason
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetWindowEnd() *int64 {
	return s.WindowEnd
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) GetWindowStart() *int64 {
	return s.WindowStart
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetAfterQuota(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.AfterQuota = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetBeforeQuota(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.BeforeQuota = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetDelta(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.Delta = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetOperationId(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.OperationId = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetOperationTime(v int64) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.OperationTime = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetOperationType(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.OperationType = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetOperator(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.Operator = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetPeriodType(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.PeriodType = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetPreviousPeriodType(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.PreviousPeriodType = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetPreviousWindowEnd(v int64) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.PreviousWindowEnd = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetPreviousWindowStart(v int64) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.PreviousWindowStart = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetRemark(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.Remark = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetResetReason(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.ResetReason = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetStatus(v string) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.Status = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetWindowEnd(v int64) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.WindowEnd = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) SetWindowStart(v int64) *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData {
	s.WindowStart = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageResponseBodyData) Validate() error {
	return dara.Validate(s)
}
