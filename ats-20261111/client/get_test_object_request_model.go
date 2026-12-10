// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestObjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncludeOverviewMetrics(v bool) *GetTestObjectRequest
	GetIncludeOverviewMetrics() *bool
	SetTestObjectRef(v *GetTestObjectRequestTestObjectRef) *GetTestObjectRequest
	GetTestObjectRef() *GetTestObjectRequestTestObjectRef
	SetWorkspaceId(v string) *GetTestObjectRequest
	GetWorkspaceId() *string
}

type GetTestObjectRequest struct {
	// 请求 current_object 所选目标类型的功能覆盖与最近可见终态测试摘要。
	//
	// example:
	//
	// true
	IncludeOverviewMetrics *bool `json:"IncludeOverviewMetrics,omitempty" xml:"IncludeOverviewMetrics,omitempty"`
	// 测试对象引用。可从 ListTestObjects 获取。查询当前对象时使用类型和 ID，引用智能体快照时同时提供版本和摘要。
	//
	// This parameter is required.
	TestObjectRef *GetTestObjectRequestTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetTestObjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectRequest) GoString() string {
	return s.String()
}

func (s *GetTestObjectRequest) GetIncludeOverviewMetrics() *bool {
	return s.IncludeOverviewMetrics
}

func (s *GetTestObjectRequest) GetTestObjectRef() *GetTestObjectRequestTestObjectRef {
	return s.TestObjectRef
}

func (s *GetTestObjectRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTestObjectRequest) SetIncludeOverviewMetrics(v bool) *GetTestObjectRequest {
	s.IncludeOverviewMetrics = &v
	return s
}

func (s *GetTestObjectRequest) SetTestObjectRef(v *GetTestObjectRequestTestObjectRef) *GetTestObjectRequest {
	s.TestObjectRef = v
	return s
}

func (s *GetTestObjectRequest) SetWorkspaceId(v string) *GetTestObjectRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetTestObjectRequest) Validate() error {
	if s.TestObjectRef != nil {
		if err := s.TestObjectRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTestObjectRequestTestObjectRef struct {
	// 固定智能体快照的 SHA-256 摘要，须与 Revision 匹配。引用当前对象时省略。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 目标对象的 ID，可从 ListTestObjects 返回的同一引用中取得。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 测试对象所属类型，用于区分 Web 应用、服务、智能体或技能。
	//
	// This parameter is required.
	//
	// example:
	//
	// agent
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// 测试对象引用类型。current_object 表示当前对象，agent_snapshot 表示指定版本的智能体快照。
	//
	// This parameter is required.
	//
	// example:
	//
	// agent_snapshot
	RefType *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	// 固定智能体快照的版本号。引用当前对象时省略。
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s GetTestObjectRequestTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectRequestTestObjectRef) GoString() string {
	return s.String()
}

func (s *GetTestObjectRequestTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *GetTestObjectRequestTestObjectRef) GetId() *string {
	return s.Id
}

func (s *GetTestObjectRequestTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetTestObjectRequestTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *GetTestObjectRequestTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *GetTestObjectRequestTestObjectRef) SetDigest(v string) *GetTestObjectRequestTestObjectRef {
	s.Digest = &v
	return s
}

func (s *GetTestObjectRequestTestObjectRef) SetId(v string) *GetTestObjectRequestTestObjectRef {
	s.Id = &v
	return s
}

func (s *GetTestObjectRequestTestObjectRef) SetObjectType(v string) *GetTestObjectRequestTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *GetTestObjectRequestTestObjectRef) SetRefType(v string) *GetTestObjectRequestTestObjectRef {
	s.RefType = &v
	return s
}

func (s *GetTestObjectRequestTestObjectRef) SetRevision(v int64) *GetTestObjectRequestTestObjectRef {
	s.Revision = &v
	return s
}

func (s *GetTestObjectRequestTestObjectRef) Validate() error {
	return dara.Validate(s)
}
