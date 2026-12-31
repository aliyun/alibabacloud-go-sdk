// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearKgDataShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClearCommandShrink(v string) *ClearKgDataShrinkRequest
	GetClearCommandShrink() *string
	SetOpTenantId(v int64) *ClearKgDataShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ClearKgDataShrinkRequest
	GetOpUserId() *string
}

type ClearKgDataShrinkRequest struct {
	// The command to clear the knowledge graph data.
	//
	// This parameter is required.
	ClearCommandShrink *string `json:"ClearCommand,omitempty" xml:"ClearCommand,omitempty"`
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

func (s ClearKgDataShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ClearKgDataShrinkRequest) GoString() string {
	return s.String()
}

func (s *ClearKgDataShrinkRequest) GetClearCommandShrink() *string {
	return s.ClearCommandShrink
}

func (s *ClearKgDataShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ClearKgDataShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ClearKgDataShrinkRequest) SetClearCommandShrink(v string) *ClearKgDataShrinkRequest {
	s.ClearCommandShrink = &v
	return s
}

func (s *ClearKgDataShrinkRequest) SetOpTenantId(v int64) *ClearKgDataShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ClearKgDataShrinkRequest) SetOpUserId(v string) *ClearKgDataShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ClearKgDataShrinkRequest) Validate() error {
	return dara.Validate(s)
}
