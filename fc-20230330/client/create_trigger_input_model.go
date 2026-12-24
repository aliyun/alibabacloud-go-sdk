// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTriggerInput interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateTriggerInput
	GetDescription() *string
	SetInvocationRole(v string) *CreateTriggerInput
	GetInvocationRole() *string
	SetQualifier(v string) *CreateTriggerInput
	GetQualifier() *string
	SetSourceArn(v string) *CreateTriggerInput
	GetSourceArn() *string
	SetTriggerConfig(v string) *CreateTriggerInput
	GetTriggerConfig() *string
	SetTriggerName(v string) *CreateTriggerInput
	GetTriggerName() *string
	SetTriggerType(v string) *CreateTriggerInput
	GetTriggerType() *string
}

type CreateTriggerInput struct {
	// The description of the trigger.
	//
	// example:
	//
	// trigger for test
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The role required for an event source, such as OSS, to invoke the function.
	//
	// example:
	//
	// acs:ram::1234567890:role/fc-test
	InvocationRole *string `json:"invocationRole,omitempty" xml:"invocationRole,omitempty"`
	// The version or alias of the function.
	//
	// example:
	//
	// LATEST
	Qualifier *string `json:"qualifier,omitempty" xml:"qualifier,omitempty"`
	// The Alibaba Cloud Resource Name (ARN) of the event source for the trigger.
	//
	// example:
	//
	// acs:oss:cn-shanghai:12345:mybucket
	SourceArn *string `json:"sourceArn,omitempty" xml:"sourceArn,omitempty"`
	// The trigger configuration. The configuration varies based on the trigger type. For specific formats, refer to the following data structures:
	//
	//   - OSS trigger: Refer to [OSSTriggerConfig](https://help.aliyun.com/document_detail/2766465.html).
	//
	//   - Log Service trigger: Refer to SLSTriggerConfig.
	//
	//   - Time trigger: Refer to [TimerTriggerConfig](https://help.aliyun.com/document_detail/2754638.html).
	//
	//   - HTTP trigger: Refer to [HTTPTriggerConfig](https://help.aliyun.com/document_detail/2766461.html).
	//
	//   - Tablestore trigger: You only need to specify the complete **SourceArn*	- parameter. No additional configuration is required. Set this parameter to an empty JSON object {}.
	//
	//   - CDN event trigger: Refer to [CDNTriggerConfig](https://help.aliyun.com/document_detail/2766462.html).
	//
	//   - MNS topic trigger: Refer to [MNSTopicTriggerConfig](https://help.aliyun.com/document_detail/2766464.html).
	//
	//   - EventBridge trigger: Refer to [EventBridgeTriggerConfig](https://help.aliyun.com/document_detail/2766447.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// {"events":["oss:ObjectCreated:*"],"filter":{"key":{"prefix":"/prefix","suffix":".zip"}}}
	TriggerConfig *string `json:"triggerConfig,omitempty" xml:"triggerConfig,omitempty"`
	// The name of the trigger. The name can contain only letters, digits, underscores (_), and hyphens (-). It cannot start with a digit or a hyphen (-) and must be 1 to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss_create_object_demo
	TriggerName *string `json:"triggerName,omitempty" xml:"triggerName,omitempty"`
	// The type of the trigger. Valid values:
	//
	//   - **oss**: OSS trigger. For more information, see [OSS trigger overview](https://help.aliyun.com/document_detail/2513613.html).
	//
	//   - **log**: Log Service trigger. For more information, see [Log Service trigger overview](https://help.aliyun.com/document_detail/2513638.html).
	//
	//   - **timer**: Time trigger. For more information, see [Time trigger overview](https://help.aliyun.com/document_detail/2513611.html).
	//
	//   - **http**: HTTP trigger. For more information, see [HTTP trigger overview](https://help.aliyun.com/document_detail/2513634.html).
	//
	//   - **tablestore**: Tablestore trigger. For more information, see [Tablestore trigger overview](https://help.aliyun.com/document_detail/2513640.html).
	//
	//   - **cdn_events**: CDN event trigger. For more information, see [CDN event trigger overview](https://help.aliyun.com/document_detail/2513636.html).
	//
	//   - **mns_topic**: MNS topic trigger. For more information, see [MNS topic trigger overview](https://help.aliyun.com/document_detail/2513641.html).
	//
	//   - **eventbridge**: EventBridge trigger.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss
	TriggerType *string `json:"triggerType,omitempty" xml:"triggerType,omitempty"`
}

func (s CreateTriggerInput) String() string {
	return dara.Prettify(s)
}

func (s CreateTriggerInput) GoString() string {
	return s.String()
}

func (s *CreateTriggerInput) GetDescription() *string {
	return s.Description
}

func (s *CreateTriggerInput) GetInvocationRole() *string {
	return s.InvocationRole
}

func (s *CreateTriggerInput) GetQualifier() *string {
	return s.Qualifier
}

func (s *CreateTriggerInput) GetSourceArn() *string {
	return s.SourceArn
}

func (s *CreateTriggerInput) GetTriggerConfig() *string {
	return s.TriggerConfig
}

func (s *CreateTriggerInput) GetTriggerName() *string {
	return s.TriggerName
}

func (s *CreateTriggerInput) GetTriggerType() *string {
	return s.TriggerType
}

func (s *CreateTriggerInput) SetDescription(v string) *CreateTriggerInput {
	s.Description = &v
	return s
}

func (s *CreateTriggerInput) SetInvocationRole(v string) *CreateTriggerInput {
	s.InvocationRole = &v
	return s
}

func (s *CreateTriggerInput) SetQualifier(v string) *CreateTriggerInput {
	s.Qualifier = &v
	return s
}

func (s *CreateTriggerInput) SetSourceArn(v string) *CreateTriggerInput {
	s.SourceArn = &v
	return s
}

func (s *CreateTriggerInput) SetTriggerConfig(v string) *CreateTriggerInput {
	s.TriggerConfig = &v
	return s
}

func (s *CreateTriggerInput) SetTriggerName(v string) *CreateTriggerInput {
	s.TriggerName = &v
	return s
}

func (s *CreateTriggerInput) SetTriggerType(v string) *CreateTriggerInput {
	s.TriggerType = &v
	return s
}

func (s *CreateTriggerInput) Validate() error {
	return dara.Validate(s)
}
