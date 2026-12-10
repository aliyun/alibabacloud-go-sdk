// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionRunEventStreamRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAfterSequence(v string) *GetSessionRunEventStreamRequest
	GetAfterSequence() *string
	SetRunId(v string) *GetSessionRunEventStreamRequest
	GetRunId() *string
	SetSessionId(v string) *GetSessionRunEventStreamRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *GetSessionRunEventStreamRequest
	GetWorkspaceId() *string
}

type GetSessionRunEventStreamRequest struct {
	// 最后成功消费的数据帧 Sequence。省略或 "-1" 表示从本轮开头读。仅接受 "-1" 或无前导零的非负十进制整数字符串，最大 9007199254740991。序号属于会话，严格返回该轮中大于游标的公开帧。游标早于本轮时从本轮首帧读，超过 RequestedRun.LastSequence 时返回 InvalidParameter。请求的历史已超出保留范围时返回 EventCursorExpired，请用 GetSession 恢复。
	//
	// example:
	//
	// 42
	AfterSequence *string `json:"AfterSequence,omitempty" xml:"AfterSequence,omitempty"`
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

func (s GetSessionRunEventStreamRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamRequest) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamRequest) GetAfterSequence() *string {
	return s.AfterSequence
}

func (s *GetSessionRunEventStreamRequest) GetRunId() *string {
	return s.RunId
}

func (s *GetSessionRunEventStreamRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionRunEventStreamRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetSessionRunEventStreamRequest) SetAfterSequence(v string) *GetSessionRunEventStreamRequest {
	s.AfterSequence = &v
	return s
}

func (s *GetSessionRunEventStreamRequest) SetRunId(v string) *GetSessionRunEventStreamRequest {
	s.RunId = &v
	return s
}

func (s *GetSessionRunEventStreamRequest) SetSessionId(v string) *GetSessionRunEventStreamRequest {
	s.SessionId = &v
	return s
}

func (s *GetSessionRunEventStreamRequest) SetWorkspaceId(v string) *GetSessionRunEventStreamRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetSessionRunEventStreamRequest) Validate() error {
	return dara.Validate(s)
}
