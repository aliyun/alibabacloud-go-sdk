// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelSessionRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRunId(v string) *CancelSessionRunRequest
	GetRunId() *string
	SetSessionId(v string) *CancelSessionRunRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *CancelSessionRunRequest
	GetWorkspaceId() *string
}

type CancelSessionRunRequest struct {
	// 调用方为一轮生成并保存的 UUID。按该轮查询、取消或重试时复用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 51c15571-98e4-432f-879a-b9a6dd7af590
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// CreateSession 返回的 Data.SessionId。
	//
	// This parameter is required.
	//
	// example:
	//
	// 65b027f1-b896-4ca8-aabb-0c97be3592df
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// 从授权工作空间配置或 ListWorkspaces 取得的 UUID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10508330-906a-4b02-94e8-665fe94085a1
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CancelSessionRunRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelSessionRunRequest) GoString() string {
	return s.String()
}

func (s *CancelSessionRunRequest) GetRunId() *string {
	return s.RunId
}

func (s *CancelSessionRunRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *CancelSessionRunRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CancelSessionRunRequest) SetRunId(v string) *CancelSessionRunRequest {
	s.RunId = &v
	return s
}

func (s *CancelSessionRunRequest) SetSessionId(v string) *CancelSessionRunRequest {
	s.SessionId = &v
	return s
}

func (s *CancelSessionRunRequest) SetWorkspaceId(v string) *CancelSessionRunRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CancelSessionRunRequest) Validate() error {
	return dara.Validate(s)
}
