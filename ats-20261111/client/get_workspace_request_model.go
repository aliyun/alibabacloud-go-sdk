// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRefreshRuntime(v bool) *GetWorkspaceRequest
	GetRefreshRuntime() *bool
	SetWorkspaceId(v string) *GetWorkspaceRequest
	GetWorkspaceId() *string
}

type GetWorkspaceRequest struct {
	// 是否向云端重新核验运行环境状态。
	//
	// example:
	//
	// true
	RefreshRuntime *bool `json:"RefreshRuntime,omitempty" xml:"RefreshRuntime,omitempty"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetWorkspaceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceRequest) GoString() string {
	return s.String()
}

func (s *GetWorkspaceRequest) GetRefreshRuntime() *bool {
	return s.RefreshRuntime
}

func (s *GetWorkspaceRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetWorkspaceRequest) SetRefreshRuntime(v bool) *GetWorkspaceRequest {
	s.RefreshRuntime = &v
	return s
}

func (s *GetWorkspaceRequest) SetWorkspaceId(v string) *GetWorkspaceRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetWorkspaceRequest) Validate() error {
	return dara.Validate(s)
}
