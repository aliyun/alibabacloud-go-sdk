// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBatchShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActionsShrink(v string) *CreateBatchShrinkRequest
	GetActionsShrink() *string
	SetInputShrink(v string) *CreateBatchShrinkRequest
	GetInputShrink() *string
	SetNotificationShrink(v string) *CreateBatchShrinkRequest
	GetNotificationShrink() *string
	SetProjectName(v string) *CreateBatchShrinkRequest
	GetProjectName() *string
	SetServiceRole(v string) *CreateBatchShrinkRequest
	GetServiceRole() *string
	SetTagsShrink(v string) *CreateBatchShrinkRequest
	GetTagsShrink() *string
}

type CreateBatchShrinkRequest struct {
	// The list of processing templates.
	//
	// This parameter is required.
	ActionsShrink *string `json:"Actions,omitempty" xml:"Actions,omitempty"`
	// The input datasource config.
	//
	// This parameter is required.
	InputShrink *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The notification recipient. Multiple message middleware services are supported. For details about the asynchronous notification message format, select one of the following methods to accept messages. The usage methods are as follows:
	//
	// Activate and integrate the EventBridge event bus service in the same region as Intelligent Media Management (IMM) to obtain node information notifications promptly. For more information, see IMM events.
	//
	// Activate Message Service (MNS) in the same region as IMM and configure a subscribe relationship.
	NotificationShrink *string `json:"Notification,omitempty" xml:"Notification,omitempty"`
	// The name of the project. For information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The service role that grants IMM the permissions to access other cloud resources, such as OSS. Default value: AliyunIMMBatchTriggerRole.
	//
	// To use a custom service role, you can create a standard service role in the Resource Access Management (RAM) console and grant permissions to the role. For more information, see [Create a standard service role](https://help.aliyun.com/document_detail/116800.html) and [Grant permissions to the role](https://help.aliyun.com/document_detail/116147.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// AliyunIMMBatchTriggerRole
	ServiceRole *string `json:"ServiceRole,omitempty" xml:"ServiceRole,omitempty"`
	// The custom tags used to search and filter asynchronous tasks.
	//
	// example:
	//
	// {"key": "val"}
	TagsShrink *string `json:"Tags,omitempty" xml:"Tags,omitempty"`
}

func (s CreateBatchShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBatchShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateBatchShrinkRequest) GetActionsShrink() *string {
	return s.ActionsShrink
}

func (s *CreateBatchShrinkRequest) GetInputShrink() *string {
	return s.InputShrink
}

func (s *CreateBatchShrinkRequest) GetNotificationShrink() *string {
	return s.NotificationShrink
}

func (s *CreateBatchShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateBatchShrinkRequest) GetServiceRole() *string {
	return s.ServiceRole
}

func (s *CreateBatchShrinkRequest) GetTagsShrink() *string {
	return s.TagsShrink
}

func (s *CreateBatchShrinkRequest) SetActionsShrink(v string) *CreateBatchShrinkRequest {
	s.ActionsShrink = &v
	return s
}

func (s *CreateBatchShrinkRequest) SetInputShrink(v string) *CreateBatchShrinkRequest {
	s.InputShrink = &v
	return s
}

func (s *CreateBatchShrinkRequest) SetNotificationShrink(v string) *CreateBatchShrinkRequest {
	s.NotificationShrink = &v
	return s
}

func (s *CreateBatchShrinkRequest) SetProjectName(v string) *CreateBatchShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateBatchShrinkRequest) SetServiceRole(v string) *CreateBatchShrinkRequest {
	s.ServiceRole = &v
	return s
}

func (s *CreateBatchShrinkRequest) SetTagsShrink(v string) *CreateBatchShrinkRequest {
	s.TagsShrink = &v
	return s
}

func (s *CreateBatchShrinkRequest) Validate() error {
	return dara.Validate(s)
}
