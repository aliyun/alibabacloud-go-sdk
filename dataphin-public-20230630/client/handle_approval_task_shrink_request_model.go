// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHandleApprovalTaskShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHandleCommandShrink(v string) *HandleApprovalTaskShrinkRequest
	GetHandleCommandShrink() *string
	SetOpTenantId(v int64) *HandleApprovalTaskShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *HandleApprovalTaskShrinkRequest
	GetOpUserId() *string
}

type HandleApprovalTaskShrinkRequest struct {
	// The approval task processing request.
	//
	// This parameter is required.
	HandleCommandShrink *string `json:"HandleCommand,omitempty" xml:"HandleCommand,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
}

func (s HandleApprovalTaskShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s HandleApprovalTaskShrinkRequest) GoString() string {
	return s.String()
}

func (s *HandleApprovalTaskShrinkRequest) GetHandleCommandShrink() *string {
	return s.HandleCommandShrink
}

func (s *HandleApprovalTaskShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *HandleApprovalTaskShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *HandleApprovalTaskShrinkRequest) SetHandleCommandShrink(v string) *HandleApprovalTaskShrinkRequest {
	s.HandleCommandShrink = &v
	return s
}

func (s *HandleApprovalTaskShrinkRequest) SetOpTenantId(v int64) *HandleApprovalTaskShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *HandleApprovalTaskShrinkRequest) SetOpUserId(v string) *HandleApprovalTaskShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *HandleApprovalTaskShrinkRequest) Validate() error {
	return dara.Validate(s)
}
