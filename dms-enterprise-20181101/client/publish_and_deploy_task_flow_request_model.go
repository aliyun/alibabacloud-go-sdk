// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishAndDeployTaskFlowRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDagId(v int64) *PublishAndDeployTaskFlowRequest
	GetDagId() *int64
	SetTid(v int64) *PublishAndDeployTaskFlowRequest
	GetTid() *int64
	SetVersionComments(v string) *PublishAndDeployTaskFlowRequest
	GetVersionComments() *string
}

type PublishAndDeployTaskFlowRequest struct {
	// The task flow ID. You can obtain this parameter by calling the [ListTaskFlow](https://help.aliyun.com/document_detail/424565.html) or [ListLhTaskFlowAndScenario](https://help.aliyun.com/document_detail/426672.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 36***
	DagId *int64 `json:"DagId,omitempty" xml:"DagId,omitempty"`
	// The tenant ID.
	//
	// > You can move the pointer over the profile picture in the upper-right corner of the console and view the tenant ID. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
	// The description of the task flow version.
	//
	// example:
	//
	// vc_test
	VersionComments *string `json:"VersionComments,omitempty" xml:"VersionComments,omitempty"`
}

func (s PublishAndDeployTaskFlowRequest) String() string {
	return dara.Prettify(s)
}

func (s PublishAndDeployTaskFlowRequest) GoString() string {
	return s.String()
}

func (s *PublishAndDeployTaskFlowRequest) GetDagId() *int64 {
	return s.DagId
}

func (s *PublishAndDeployTaskFlowRequest) GetTid() *int64 {
	return s.Tid
}

func (s *PublishAndDeployTaskFlowRequest) GetVersionComments() *string {
	return s.VersionComments
}

func (s *PublishAndDeployTaskFlowRequest) SetDagId(v int64) *PublishAndDeployTaskFlowRequest {
	s.DagId = &v
	return s
}

func (s *PublishAndDeployTaskFlowRequest) SetTid(v int64) *PublishAndDeployTaskFlowRequest {
	s.Tid = &v
	return s
}

func (s *PublishAndDeployTaskFlowRequest) SetVersionComments(v string) *PublishAndDeployTaskFlowRequest {
	s.VersionComments = &v
	return s
}

func (s *PublishAndDeployTaskFlowRequest) Validate() error {
	return dara.Validate(s)
}
