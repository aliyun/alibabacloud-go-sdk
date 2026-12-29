// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGatewayQuotaRuleSubjectPackageOperationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody
	GetCode() *string
	SetData(v *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody
	GetData() *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData
	SetMessage(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody
	GetRequestId() *string
}

type ListGatewayQuotaRuleSubjectPackageOperationsResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The paginated results of add-on package operation records.
	Data *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) GetData() *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData {
	return s.Data
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) SetCode(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody {
	s.Code = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) SetData(v *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody {
	s.Data = v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) SetMessage(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody {
	s.Message = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) SetRequestId(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData struct {
	// The operation records on the current page.
	Items []*ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of operation records for the current package.
	//
	// example:
	//
	// 2
	TotalSize *int64 `json:"totalSize,omitempty" xml:"totalSize,omitempty"`
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) GetItems() []*ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	return s.Items
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) GetTotalSize() *int64 {
	return s.TotalSize
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) SetItems(v []*ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData {
	s.Items = v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) SetPageNumber(v int32) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) SetPageSize(v int32) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) SetTotalSize(v int64) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData {
	s.TotalSize = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyData) Validate() error {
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

type ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems struct {
	// The configured quota of the add-on package after the operation, in credits. This value includes the used quota.
	//
	// example:
	//
	// 50
	AfterQuota *string `json:"afterQuota,omitempty" xml:"afterQuota,omitempty"`
	// The configured quota of the add-on package before the operation, in credits.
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
	// The operation record ID. Idempotent retries return the same ID.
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
	// The operation type. RECHARGE indicates a top-up. RESET indicates a reset.
	//
	// example:
	//
	// RECHARGE
	OperationType *string `json:"operationType,omitempty" xml:"operationType,omitempty"`
	// The ID of the operator. The caller UID is returned for Alibaba Cloud accounts and RAM users. The role ID is returned for STS calls.
	//
	// example:
	//
	// 1000000000000000
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
	// The cycle type to which the operation belongs.
	//
	// example:
	//
	// day
	PeriodType *string `json:"periodType,omitempty" xml:"periodType,omitempty"`
	// The cycle type before the reset. This parameter is returned only when the operation type is RESET.
	//
	// example:
	//
	// day
	PreviousPeriodType *string `json:"previousPeriodType,omitempty" xml:"previousPeriodType,omitempty"`
	// The end time of the cycle before the reset. The value is a UNIX timestamp in seconds. This parameter is returned only when the operation type is RESET.
	//
	// example:
	//
	// 1797350400
	PreviousWindowEnd *int64 `json:"previousWindowEnd,omitempty" xml:"previousWindowEnd,omitempty"`
	// The start time of the cycle before the reset. The value is a UNIX timestamp in seconds. This parameter is returned only when the operation type is RESET.
	//
	// example:
	//
	// 1797264000
	PreviousWindowStart *int64 `json:"previousWindowStart,omitempty" xml:"previousWindowStart,omitempty"`
	// The top-up remark.
	//
	// example:
	//
	// Temporary test quota increase
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
	// The reset source. MANUAL_RESET indicates a manual reset. ENABLE_CLEAR_HISTORY indicates that historical usage is cleared upon enabling. This parameter is returned only when the operation type is RESET.
	//
	// example:
	//
	// MANUAL_RESET
	ResetReason *string `json:"resetReason,omitempty" xml:"resetReason,omitempty"`
	// The delivery status. Pending indicates that the operation is to be delivered. Unknown indicates that the result is to be verified. Effective indicates that the operation is delivered and confirmed. ExpiredBeforeApply indicates that the operation expired before taking effect.
	//
	// example:
	//
	// Effective
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The end time of the cycle to which the operation belongs. The value is a UNIX timestamp in seconds. After the cycle is reset, the original record still returns the original cycle.
	//
	// example:
	//
	// 1797350400
	WindowEnd *int64 `json:"windowEnd,omitempty" xml:"windowEnd,omitempty"`
	// The start time of the cycle to which the operation belongs. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1797264000
	WindowStart *int64 `json:"windowStart,omitempty" xml:"windowStart,omitempty"`
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetAfterQuota() *string {
	return s.AfterQuota
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetBeforeQuota() *string {
	return s.BeforeQuota
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetDelta() *string {
	return s.Delta
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetOperationId() *string {
	return s.OperationId
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetOperationTime() *int64 {
	return s.OperationTime
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetOperationType() *string {
	return s.OperationType
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetOperator() *string {
	return s.Operator
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetPeriodType() *string {
	return s.PeriodType
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetPreviousPeriodType() *string {
	return s.PreviousPeriodType
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetPreviousWindowEnd() *int64 {
	return s.PreviousWindowEnd
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetPreviousWindowStart() *int64 {
	return s.PreviousWindowStart
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetRemark() *string {
	return s.Remark
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetResetReason() *string {
	return s.ResetReason
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetStatus() *string {
	return s.Status
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetWindowEnd() *int64 {
	return s.WindowEnd
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) GetWindowStart() *int64 {
	return s.WindowStart
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetAfterQuota(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.AfterQuota = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetBeforeQuota(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.BeforeQuota = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetDelta(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.Delta = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetOperationId(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.OperationId = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetOperationTime(v int64) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.OperationTime = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetOperationType(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.OperationType = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetOperator(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.Operator = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetPeriodType(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.PeriodType = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetPreviousPeriodType(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.PreviousPeriodType = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetPreviousWindowEnd(v int64) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.PreviousWindowEnd = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetPreviousWindowStart(v int64) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.PreviousWindowStart = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetRemark(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.Remark = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetResetReason(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.ResetReason = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetStatus(v string) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.Status = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetWindowEnd(v int64) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.WindowEnd = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) SetWindowStart(v int64) *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems {
	s.WindowStart = &v
	return s
}

func (s *ListGatewayQuotaRuleSubjectPackageOperationsResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
