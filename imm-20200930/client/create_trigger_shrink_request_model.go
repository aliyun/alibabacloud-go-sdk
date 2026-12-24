// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTriggerShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActionsShrink(v string) *CreateTriggerShrinkRequest
	GetActionsShrink() *string
	SetInputShrink(v string) *CreateTriggerShrinkRequest
	GetInputShrink() *string
	SetNotificationShrink(v string) *CreateTriggerShrinkRequest
	GetNotificationShrink() *string
	SetProjectName(v string) *CreateTriggerShrinkRequest
	GetProjectName() *string
	SetServiceRole(v string) *CreateTriggerShrinkRequest
	GetServiceRole() *string
	SetTagsShrink(v string) *CreateTriggerShrinkRequest
	GetTagsShrink() *string
}

type CreateTriggerShrinkRequest struct {
	// The list of processing templates.
	//
	// This parameter is required.
	ActionsShrink *string `json:"Actions,omitempty" xml:"Actions,omitempty"`
	// The input datasource config.
	//
	// This parameter is required.
	InputShrink *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The Notification Recipient. Multiple message middleware services are supported. For details about the message format, see Asynchronous notification message format. Select one of the following methods to accept messages:
	//
	// Activate and integrate the EventBridge event bus service in the same region as Intelligent Media Management (IMM) to promptly obtain node information notifications. For more information, see IMM events. Activate Message Service (MNS) in the same region as IMM and subscribe.
	NotificationShrink *string `json:"Notification,omitempty" xml:"Notification,omitempty"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The service role that grants IMM the permissions to access other cloud resources such as OSS. Default value: AliyunIMMBatchTriggerRole.
	//
	// To use a custom service role, you can create a standard service role in the Resource Access Management (RAM) console and grant permissions to the role. For more information, see [Create a standard service role](https://help.aliyun.com/document_detail/116800.html) and [Grant permissions to a RAM role](https://help.aliyun.com/document_detail/116147.html).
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
	// {"key":"val"}
	TagsShrink *string `json:"Tags,omitempty" xml:"Tags,omitempty"`
}

func (s CreateTriggerShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateTriggerShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateTriggerShrinkRequest) GetActionsShrink() *string {
	return s.ActionsShrink
}

func (s *CreateTriggerShrinkRequest) GetInputShrink() *string {
	return s.InputShrink
}

func (s *CreateTriggerShrinkRequest) GetNotificationShrink() *string {
	return s.NotificationShrink
}

func (s *CreateTriggerShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateTriggerShrinkRequest) GetServiceRole() *string {
	return s.ServiceRole
}

func (s *CreateTriggerShrinkRequest) GetTagsShrink() *string {
	return s.TagsShrink
}

func (s *CreateTriggerShrinkRequest) SetActionsShrink(v string) *CreateTriggerShrinkRequest {
	s.ActionsShrink = &v
	return s
}

func (s *CreateTriggerShrinkRequest) SetInputShrink(v string) *CreateTriggerShrinkRequest {
	s.InputShrink = &v
	return s
}

func (s *CreateTriggerShrinkRequest) SetNotificationShrink(v string) *CreateTriggerShrinkRequest {
	s.NotificationShrink = &v
	return s
}

func (s *CreateTriggerShrinkRequest) SetProjectName(v string) *CreateTriggerShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateTriggerShrinkRequest) SetServiceRole(v string) *CreateTriggerShrinkRequest {
	s.ServiceRole = &v
	return s
}

func (s *CreateTriggerShrinkRequest) SetTagsShrink(v string) *CreateTriggerShrinkRequest {
	s.TagsShrink = &v
	return s
}

func (s *CreateTriggerShrinkRequest) Validate() error {
	return dara.Validate(s)
}
