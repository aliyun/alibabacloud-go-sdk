// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetWorkflowExtraInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRenderAddApprovalNode(v bool) *SetWorkflowExtraInfoRequest
	GetRenderAddApprovalNode() *bool
	SetRenderAgree(v bool) *SetWorkflowExtraInfoRequest
	GetRenderAgree() *bool
	SetRenderCancel(v bool) *SetWorkflowExtraInfoRequest
	GetRenderCancel() *bool
	SetRenderReject(v bool) *SetWorkflowExtraInfoRequest
	GetRenderReject() *bool
	SetRenderTransfer(v bool) *SetWorkflowExtraInfoRequest
	GetRenderTransfer() *bool
	SetThirdpartyWorkflowComment(v string) *SetWorkflowExtraInfoRequest
	GetThirdpartyWorkflowComment() *string
	SetThirdpartyWorkflowUrl(v string) *SetWorkflowExtraInfoRequest
	GetThirdpartyWorkflowUrl() *string
	SetTid(v int64) *SetWorkflowExtraInfoRequest
	GetTid() *int64
	SetWorkflowInstanceId(v int64) *SetWorkflowExtraInfoRequest
	GetWorkflowInstanceId() *int64
}

type SetWorkflowExtraInfoRequest struct {
	// Specifies whether to display the Add Approver button in the DMS ticket approval area when a third-party approval flow is used to approve tickets. Valid values:
	//
	// - **true*	- (default): The Add Approver button is displayed in the DMS console.
	//
	// - **false**: The Add Approver button is not displayed in the DMS ticket approval area.
	//
	// example:
	//
	// false
	RenderAddApprovalNode *bool `json:"RenderAddApprovalNode,omitempty" xml:"RenderAddApprovalNode,omitempty"`
	// Specifies whether to display the Approve button in the DMS ticket approval area when a third-party approval flow is used to approve tickets. Valid values:
	//
	// - **true*	- (default): The Approve button is displayed in the DMS console.
	//
	// - **false**: The Approve button is not displayed in the DMS ticket approval area.
	//
	// example:
	//
	// true
	RenderAgree *bool `json:"RenderAgree,omitempty" xml:"RenderAgree,omitempty"`
	// Specifies whether to display the Cancel button in the DMS ticket approval area when a third-party approval flow is used to approve tickets. Valid values:
	//
	// - **true*	- (default): The Cancel button is displayed in the DMS ticket approval area.
	//
	// - **false**: The Cancel button is not displayed in the DMS ticket approval area.
	//
	// example:
	//
	// true
	RenderCancel *bool `json:"RenderCancel,omitempty" xml:"RenderCancel,omitempty"`
	// Specifies whether to display the Reject button in the DMS ticket approval area when a third-party approval flow is used to approve tickets. Valid values:
	//
	// - **true*	- (default): The Reject button is displayed in the DMS console.
	//
	// - **false**: The Reject button is not displayed in the DMS ticket approval area.
	//
	// example:
	//
	// false
	RenderReject *bool `json:"RenderReject,omitempty" xml:"RenderReject,omitempty"`
	// Specifies whether to display the Transfer button in the DMS ticket approval area when a third-party approval flow is used to approve tickets. Valid values:
	//
	// - **true*	- (default): The Transfer button is displayed in the DMS console.
	//
	// - **false**: The Transfer button is not displayed in the DMS ticket approval area.
	//
	// example:
	//
	// true
	RenderTransfer *bool `json:"RenderTransfer,omitempty" xml:"RenderTransfer,omitempty"`
	// The comment on the third-party approval flow.
	//
	// example:
	//
	// test
	ThirdpartyWorkflowComment *string `json:"ThirdpartyWorkflowComment,omitempty" xml:"ThirdpartyWorkflowComment,omitempty"`
	// The URL of the third-party approval flow.
	//
	// example:
	//
	// https://xxx
	ThirdpartyWorkflowUrl *string `json:"ThirdpartyWorkflowUrl,omitempty" xml:"ThirdpartyWorkflowUrl,omitempty"`
	// The tenant ID.
	//
	// > You can obtain the tenant ID by moving the pointer over the profile picture in the upper-right corner of the DMS console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
	// The ID of the approval flow. You can call the [GetOrderBaseInfo](https://help.aliyun.com/document_detail/144642.html) operation to obtain the value of this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 184****
	WorkflowInstanceId *int64 `json:"WorkflowInstanceId,omitempty" xml:"WorkflowInstanceId,omitempty"`
}

func (s SetWorkflowExtraInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s SetWorkflowExtraInfoRequest) GoString() string {
	return s.String()
}

func (s *SetWorkflowExtraInfoRequest) GetRenderAddApprovalNode() *bool {
	return s.RenderAddApprovalNode
}

func (s *SetWorkflowExtraInfoRequest) GetRenderAgree() *bool {
	return s.RenderAgree
}

func (s *SetWorkflowExtraInfoRequest) GetRenderCancel() *bool {
	return s.RenderCancel
}

func (s *SetWorkflowExtraInfoRequest) GetRenderReject() *bool {
	return s.RenderReject
}

func (s *SetWorkflowExtraInfoRequest) GetRenderTransfer() *bool {
	return s.RenderTransfer
}

func (s *SetWorkflowExtraInfoRequest) GetThirdpartyWorkflowComment() *string {
	return s.ThirdpartyWorkflowComment
}

func (s *SetWorkflowExtraInfoRequest) GetThirdpartyWorkflowUrl() *string {
	return s.ThirdpartyWorkflowUrl
}

func (s *SetWorkflowExtraInfoRequest) GetTid() *int64 {
	return s.Tid
}

func (s *SetWorkflowExtraInfoRequest) GetWorkflowInstanceId() *int64 {
	return s.WorkflowInstanceId
}

func (s *SetWorkflowExtraInfoRequest) SetRenderAddApprovalNode(v bool) *SetWorkflowExtraInfoRequest {
	s.RenderAddApprovalNode = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) SetRenderAgree(v bool) *SetWorkflowExtraInfoRequest {
	s.RenderAgree = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) SetRenderCancel(v bool) *SetWorkflowExtraInfoRequest {
	s.RenderCancel = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) SetRenderReject(v bool) *SetWorkflowExtraInfoRequest {
	s.RenderReject = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) SetRenderTransfer(v bool) *SetWorkflowExtraInfoRequest {
	s.RenderTransfer = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) SetThirdpartyWorkflowComment(v string) *SetWorkflowExtraInfoRequest {
	s.ThirdpartyWorkflowComment = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) SetThirdpartyWorkflowUrl(v string) *SetWorkflowExtraInfoRequest {
	s.ThirdpartyWorkflowUrl = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) SetTid(v int64) *SetWorkflowExtraInfoRequest {
	s.Tid = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) SetWorkflowInstanceId(v int64) *SetWorkflowExtraInfoRequest {
	s.WorkflowInstanceId = &v
	return s
}

func (s *SetWorkflowExtraInfoRequest) Validate() error {
	return dara.Validate(s)
}
