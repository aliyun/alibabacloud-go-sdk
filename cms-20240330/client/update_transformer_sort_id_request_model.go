// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTransformerSortIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSortId(v int32) *UpdateTransformerSortIdRequest
	GetSortId() *int32
	SetWorkspace(v string) *UpdateTransformerSortIdRequest
	GetWorkspace() *string
}

type UpdateTransformerSortIdRequest struct {
	// The execution sort order.
	//
	// example:
	//
	// 1
	SortId *int32 `json:"sortId,omitempty" xml:"sortId,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateTransformerSortIdRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTransformerSortIdRequest) GoString() string {
	return s.String()
}

func (s *UpdateTransformerSortIdRequest) GetSortId() *int32 {
	return s.SortId
}

func (s *UpdateTransformerSortIdRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateTransformerSortIdRequest) SetSortId(v int32) *UpdateTransformerSortIdRequest {
	s.SortId = &v
	return s
}

func (s *UpdateTransformerSortIdRequest) SetWorkspace(v string) *UpdateTransformerSortIdRequest {
	s.Workspace = &v
	return s
}

func (s *UpdateTransformerSortIdRequest) Validate() error {
	return dara.Validate(s)
}
