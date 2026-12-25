// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTaskContentV2Request interface {
	dara.Model
	String() string
	GoString() string
	SetNodeContent(v string) *UpdateTaskContentV2Request
	GetNodeContent() *string
	SetNodeId(v string) *UpdateTaskContentV2Request
	GetNodeId() *string
}

type UpdateTaskContentV2Request struct {
	// The updated configuration content of the node.
	//
	// > If the SQL type in the configuration content is SELECT, convert it to INSERT or CREATE.
	//
	// example:
	//
	// { "dbId": 521****, "sql":" INSERT/CREATE SQL",   "dbType":"mysql" }
	NodeContent *string `json:"NodeContent,omitempty" xml:"NodeContent,omitempty"`
	// The ID of the node. You can call the [GetTaskInstanceRelation](https://help.aliyun.com/document_detail/424711.html) API operation to obtain the value of this parameter.
	//
	// example:
	//
	// 449***
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
}

func (s UpdateTaskContentV2Request) String() string {
	return dara.Prettify(s)
}

func (s UpdateTaskContentV2Request) GoString() string {
	return s.String()
}

func (s *UpdateTaskContentV2Request) GetNodeContent() *string {
	return s.NodeContent
}

func (s *UpdateTaskContentV2Request) GetNodeId() *string {
	return s.NodeId
}

func (s *UpdateTaskContentV2Request) SetNodeContent(v string) *UpdateTaskContentV2Request {
	s.NodeContent = &v
	return s
}

func (s *UpdateTaskContentV2Request) SetNodeId(v string) *UpdateTaskContentV2Request {
	s.NodeId = &v
	return s
}

func (s *UpdateTaskContentV2Request) Validate() error {
	return dara.Validate(s)
}
