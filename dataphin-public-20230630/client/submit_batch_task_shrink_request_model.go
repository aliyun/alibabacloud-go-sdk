// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitBatchTaskShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *SubmitBatchTaskShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SubmitBatchTaskShrinkRequest
	GetOpUserId() *string
	SetSubmitCommandShrink(v string) *SubmitBatchTaskShrinkRequest
	GetSubmitCommandShrink() *string
}

type SubmitBatchTaskShrinkRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the user who performs the operation.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The edit request.
	//
	// This parameter is required.
	SubmitCommandShrink *string `json:"SubmitCommand,omitempty" xml:"SubmitCommand,omitempty"`
}

func (s SubmitBatchTaskShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitBatchTaskShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitBatchTaskShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SubmitBatchTaskShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SubmitBatchTaskShrinkRequest) GetSubmitCommandShrink() *string {
	return s.SubmitCommandShrink
}

func (s *SubmitBatchTaskShrinkRequest) SetOpTenantId(v int64) *SubmitBatchTaskShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *SubmitBatchTaskShrinkRequest) SetOpUserId(v string) *SubmitBatchTaskShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *SubmitBatchTaskShrinkRequest) SetSubmitCommandShrink(v string) *SubmitBatchTaskShrinkRequest {
	s.SubmitCommandShrink = &v
	return s
}

func (s *SubmitBatchTaskShrinkRequest) Validate() error {
	return dara.Validate(s)
}
