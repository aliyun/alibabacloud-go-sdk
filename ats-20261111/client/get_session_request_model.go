// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMessageLimit(v int32) *GetSessionRequest
	GetMessageLimit() *int32
	SetRunId(v string) *GetSessionRequest
	GetRunId() *string
	SetSessionId(v string) *GetSessionRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *GetSessionRequest
	GetWorkspaceId() *string
}

type GetSessionRequest struct {
	// 快照的近期消息条数，1–100，默认为 20。
	//
	// example:
	//
	// 20
	MessageLimit *int32 `json:"MessageLimit,omitempty" xml:"MessageLimit,omitempty"`
	// 调用方为一轮生成并保存的 UUID。按该轮查询、取消或重试时复用。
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

func (s GetSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRequest) GoString() string {
	return s.String()
}

func (s *GetSessionRequest) GetMessageLimit() *int32 {
	return s.MessageLimit
}

func (s *GetSessionRequest) GetRunId() *string {
	return s.RunId
}

func (s *GetSessionRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetSessionRequest) SetMessageLimit(v int32) *GetSessionRequest {
	s.MessageLimit = &v
	return s
}

func (s *GetSessionRequest) SetRunId(v string) *GetSessionRequest {
	s.RunId = &v
	return s
}

func (s *GetSessionRequest) SetSessionId(v string) *GetSessionRequest {
	s.SessionId = &v
	return s
}

func (s *GetSessionRequest) SetWorkspaceId(v string) *GetSessionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetSessionRequest) Validate() error {
	return dara.Validate(s)
}
