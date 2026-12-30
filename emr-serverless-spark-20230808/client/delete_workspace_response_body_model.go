// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteWorkspaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOperationId(v string) *DeleteWorkspaceResponseBody
	GetOperationId() *string
	SetRequestId(v string) *DeleteWorkspaceResponseBody
	GetRequestId() *string
	SetWorkspaceId(v string) *DeleteWorkspaceResponseBody
	GetWorkspaceId() *string
}

type DeleteWorkspaceResponseBody struct {
	// The operation ID.
	//
	// example:
	//
	// op-******
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C8944****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// w-******
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s DeleteWorkspaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteWorkspaceResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteWorkspaceResponseBody) GetOperationId() *string {
	return s.OperationId
}

func (s *DeleteWorkspaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteWorkspaceResponseBody) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DeleteWorkspaceResponseBody) SetOperationId(v string) *DeleteWorkspaceResponseBody {
	s.OperationId = &v
	return s
}

func (s *DeleteWorkspaceResponseBody) SetRequestId(v string) *DeleteWorkspaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteWorkspaceResponseBody) SetWorkspaceId(v string) *DeleteWorkspaceResponseBody {
	s.WorkspaceId = &v
	return s
}

func (s *DeleteWorkspaceResponseBody) Validate() error {
	return dara.Validate(s)
}
