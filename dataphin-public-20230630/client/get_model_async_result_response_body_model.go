// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelAsyncResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetModelAsyncResultResponseBody
	GetCode() *string
	SetData(v *GetModelAsyncResultResponseBodyData) *GetModelAsyncResultResponseBody
	GetData() *GetModelAsyncResultResponseBodyData
	SetHttpStatusCode(v int32) *GetModelAsyncResultResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetModelAsyncResultResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetModelAsyncResultResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetModelAsyncResultResponseBody
	GetSuccess() *bool
}

type GetModelAsyncResultResponseBody struct {
	// The result code of the request. If the request fails, check this code together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The overall and itemized results of the operation. A successful request does not mean the original operation succeeded. Check Status first.
	Data *GetModelAsyncResultResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the current request. The success of the business operation depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result description of the request. If the request fails, check this message together with Code and RequestId to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The tracking ID of the current request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the current request is successful. If the value is false, check Code and Message. If the value is true, you must still check Data.Status to determine the result of the original operation.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetModelAsyncResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetModelAsyncResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetModelAsyncResultResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetModelAsyncResultResponseBody) GetData() *GetModelAsyncResultResponseBodyData {
	return s.Data
}

func (s *GetModelAsyncResultResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetModelAsyncResultResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetModelAsyncResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetModelAsyncResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetModelAsyncResultResponseBody) SetCode(v string) *GetModelAsyncResultResponseBody {
	s.Code = &v
	return s
}

func (s *GetModelAsyncResultResponseBody) SetData(v *GetModelAsyncResultResponseBodyData) *GetModelAsyncResultResponseBody {
	s.Data = v
	return s
}

func (s *GetModelAsyncResultResponseBody) SetHttpStatusCode(v int32) *GetModelAsyncResultResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetModelAsyncResultResponseBody) SetMessage(v string) *GetModelAsyncResultResponseBody {
	s.Message = &v
	return s
}

func (s *GetModelAsyncResultResponseBody) SetRequestId(v string) *GetModelAsyncResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetModelAsyncResultResponseBody) SetSuccess(v bool) *GetModelAsyncResultResponseBody {
	s.Success = &v
	return s
}

func (s *GetModelAsyncResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelAsyncResultResponseBodyData struct {
	// Returned when a common dimension or fact table submission involves code review. Submissions of metrics and business filters, as well as offline and deletion operations, do not require approval. After approval is granted, you must still query the final status of the operation.
	ApprovalInfo *GetModelAsyncResultResponseBodyDataApprovalInfo `json:"ApprovalInfo,omitempty" xml:"ApprovalInfo,omitempty" type:"Struct"`
	// The number of failed objects, including those with FAILED, REJECTED, and REVOKED statuses. If the operation is not complete, the sum of successful and failed objects may be less than the total count.
	//
	// example:
	//
	// 0
	FailedCount *int32 `json:"FailedCount,omitempty" xml:"FailedCount,omitempty"`
	// The details returned by operation object. For batch operations, match the input IDs by ModelId and check the status and errors item by item.
	Items []*GetModelAsyncResultResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// Returned only for submission operations. A value of true indicates that the submission must still be published to the production environment after it succeeds. A value of false indicates that no separate publishing is required. Omitted for offline and deletion operations.
	//
	// example:
	//
	// true
	PublishRequired *bool `json:"PublishRequired,omitempty" xml:"PublishRequired,omitempty"`
	// For a single object, this is consistent with the Status of the item in Items. Valid values: RUNNING, SUCCESS, and FAILED. Depending on the submission scenario, WARNING and INTERRUPTED may also be returned. For table submissions that involve approval, WAITING_APPROVAL, REJECTED, and REVOKED may also be returned. For multiple objects, only RUNNING (processing), SUCCESS (all successful), FAILED (all failed), or PARTIAL_SUCCESS (partially successful) is returned. Check the details by ModelId.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The number of successful objects, including those with SUCCESS and WARNING statuses. Check the warning messages.
	//
	// example:
	//
	// 1
	SuccessCount *int32 `json:"SuccessCount,omitempty" xml:"SuccessCount,omitempty"`
	// The number of objects involved in the current operation, including objects that have not finished processing.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetModelAsyncResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetModelAsyncResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetModelAsyncResultResponseBodyData) GetApprovalInfo() *GetModelAsyncResultResponseBodyDataApprovalInfo {
	return s.ApprovalInfo
}

func (s *GetModelAsyncResultResponseBodyData) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *GetModelAsyncResultResponseBodyData) GetItems() []*GetModelAsyncResultResponseBodyDataItems {
	return s.Items
}

func (s *GetModelAsyncResultResponseBodyData) GetPublishRequired() *bool {
	return s.PublishRequired
}

func (s *GetModelAsyncResultResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetModelAsyncResultResponseBodyData) GetSuccessCount() *int32 {
	return s.SuccessCount
}

func (s *GetModelAsyncResultResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetModelAsyncResultResponseBodyData) SetApprovalInfo(v *GetModelAsyncResultResponseBodyDataApprovalInfo) *GetModelAsyncResultResponseBodyData {
	s.ApprovalInfo = v
	return s
}

func (s *GetModelAsyncResultResponseBodyData) SetFailedCount(v int32) *GetModelAsyncResultResponseBodyData {
	s.FailedCount = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyData) SetItems(v []*GetModelAsyncResultResponseBodyDataItems) *GetModelAsyncResultResponseBodyData {
	s.Items = v
	return s
}

func (s *GetModelAsyncResultResponseBodyData) SetPublishRequired(v bool) *GetModelAsyncResultResponseBodyData {
	s.PublishRequired = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyData) SetStatus(v string) *GetModelAsyncResultResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyData) SetSuccessCount(v int32) *GetModelAsyncResultResponseBodyData {
	s.SuccessCount = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyData) SetTotalCount(v int32) *GetModelAsyncResultResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyData) Validate() error {
	if s.ApprovalInfo != nil {
		if err := s.ApprovalInfo.Validate(); err != nil {
			return err
		}
	}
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

type GetModelAsyncResultResponseBodyDataApprovalInfo struct {
	// The ID of the current approval application, used to locate the approval ticket. Do not use it as SubmissionId.
	//
	// example:
	//
	// 10002
	ApplyId *int64 `json:"ApplyId,omitempty" xml:"ApplyId,omitempty"`
	// The approval status. Valid values:
	//
	// - WAITING_APPROVAL: Pending approval.
	//
	// - APPROVED: Approved.
	//
	// - REJECTED: Rejected.
	//
	// - REVOKED: Revoked.
	//
	// - FAILED: Approval failed.
	//
	// example:
	//
	// APPROVED
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The approval type. A value of OBJECT_CODE_REVIEW indicates object code review.
	//
	// example:
	//
	// OBJECT_CODE_REVIEW
	ApprovalType *string `json:"ApprovalType,omitempty" xml:"ApprovalType,omitempty"`
	// The ID of the approval flow, used to locate the review process. To query the current operation, pass the original SubmissionId.
	//
	// example:
	//
	// 10001
	FlowId *int64 `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
}

func (s GetModelAsyncResultResponseBodyDataApprovalInfo) String() string {
	return dara.Prettify(s)
}

func (s GetModelAsyncResultResponseBodyDataApprovalInfo) GoString() string {
	return s.String()
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) GetApplyId() *int64 {
	return s.ApplyId
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) GetApprovalType() *string {
	return s.ApprovalType
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) GetFlowId() *int64 {
	return s.FlowId
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) SetApplyId(v int64) *GetModelAsyncResultResponseBodyDataApprovalInfo {
	s.ApplyId = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) SetApprovalStatus(v string) *GetModelAsyncResultResponseBodyDataApprovalInfo {
	s.ApprovalStatus = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) SetApprovalType(v string) *GetModelAsyncResultResponseBodyDataApprovalInfo {
	s.ApprovalType = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) SetFlowId(v int64) *GetModelAsyncResultResponseBodyDataApprovalInfo {
	s.FlowId = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataApprovalInfo) Validate() error {
	return dara.Validate(s)
}

type GetModelAsyncResultResponseBodyDataItems struct {
	// The error code for the item. If the value is NONE_DEPENDENCY, NODE_NOT_FOUND, or LACK_DEPENDENCY, check the upstream nodes and dependency configurations. For other errors, troubleshoot based on ErrorMessage.
	//
	// example:
	//
	// NONE_DEPENDENCY
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The details of the failure, interruption, or warning for the object. After fixing the issue, retry only for the objects that need processing.
	//
	// example:
	//
	// Configure at least one valid upstream dependency node for the current cycle
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The original object ID of the current operation. When operating on metrics or business filters, this is the corresponding metric or filter ID. For batch operations, use this field to match the input.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The ID string of the published object. This may be empty during submission, and multiple metrics may share the same published object. For offline or deletion operations, this corresponds to the model ID. Use ModelId to match the original input.
	//
	// example:
	//
	// 223396
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The object type. Valid values: DIM_LOGICAL_TABLE (dimension table), FCT_LOGICAL_TABLE (fact table), SUMMARY_LOGICAL_TABLE (aggregate table), ATOM_INDEX (atomic metric), BIZ_CONDITION (business filter), and DERIVED_INDEX (derived metric). Submitting an existing calculated metric may return CALC_DERIVED_INDEX. Submitting an existing expert mode metric may return DOMAIN_SUMMARY_TABLE or UNIT_SUMMARY_TABLE. Automatically calculated metrics created in batches are processed as DERIVED_INDEX.
	//
	// example:
	//
	// DIM_LOGICAL_TABLE
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// For offline, deletion, enumeration or virtual dimension submission, and derived metric submission, only RUNNING, SUCCESS, and FAILED are returned. Other submissions may also return WARNING or INTERRUPTED. Table submissions that involve approval may also return WAITING_APPROVAL, REJECTED, and REVOKED.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetModelAsyncResultResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s GetModelAsyncResultResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *GetModelAsyncResultResponseBodyDataItems) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetModelAsyncResultResponseBodyDataItems) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetModelAsyncResultResponseBodyDataItems) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetModelAsyncResultResponseBodyDataItems) GetObjectId() *string {
	return s.ObjectId
}

func (s *GetModelAsyncResultResponseBodyDataItems) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetModelAsyncResultResponseBodyDataItems) GetStatus() *string {
	return s.Status
}

func (s *GetModelAsyncResultResponseBodyDataItems) SetErrorCode(v string) *GetModelAsyncResultResponseBodyDataItems {
	s.ErrorCode = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataItems) SetErrorMessage(v string) *GetModelAsyncResultResponseBodyDataItems {
	s.ErrorMessage = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataItems) SetModelId(v int64) *GetModelAsyncResultResponseBodyDataItems {
	s.ModelId = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataItems) SetObjectId(v string) *GetModelAsyncResultResponseBodyDataItems {
	s.ObjectId = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataItems) SetObjectType(v string) *GetModelAsyncResultResponseBodyDataItems {
	s.ObjectType = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataItems) SetStatus(v string) *GetModelAsyncResultResponseBodyDataItems {
	s.Status = &v
	return s
}

func (s *GetModelAsyncResultResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
