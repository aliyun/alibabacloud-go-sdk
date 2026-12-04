// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTimeTriggerScalingRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetNodeGroupId(v string) *DescribeTimeTriggerScalingRulesRequest
	GetNodeGroupId() *string
	SetInstanceId(v string) *DescribeTimeTriggerScalingRulesRequest
	GetInstanceId() *string
	SetPreviewRule(v string) *DescribeTimeTriggerScalingRulesRequest
	GetPreviewRule() *string
	SetSchemaVersion(v int32) *DescribeTimeTriggerScalingRulesRequest
	GetSchemaVersion() *int32
}

type DescribeTimeTriggerScalingRulesRequest struct {
	// The ID of the compute group.
	//
	// example:
	//
	// ng-d332aa8bca48****
	NodeGroupId *string `json:"NodeGroupId,omitempty" xml:"NodeGroupId,omitempty"`
	// The ID of the cluster instance.
	//
	// example:
	//
	// c-1234567890abcdef
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The JSON string of the TIME rule to preview. When previewing the rule, you must also specify the instanceId, NodeGroupId, and the schemaVersion that supports the rule.
	//
	// example:
	//
	// {"schemaVersion":4,"scalingRuleName":"preview-example","nodeNumber":1,"schedule":{"frequency":"ONCE","timeZone":"Asia/Shanghai","start":{"date":"2026-12-03","time":"17:00"},"duration":{"value":10,"unit":"MINUTE"}}}
	PreviewRule *string `json:"previewRule,omitempty" xml:"previewRule,omitempty"`
	// The protocol version of the scheduled scaling rule.
	//
	// example:
	//
	// 4
	SchemaVersion *int32 `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
}

func (s DescribeTimeTriggerScalingRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTimeTriggerScalingRulesRequest) GoString() string {
	return s.String()
}

func (s *DescribeTimeTriggerScalingRulesRequest) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *DescribeTimeTriggerScalingRulesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeTimeTriggerScalingRulesRequest) GetPreviewRule() *string {
	return s.PreviewRule
}

func (s *DescribeTimeTriggerScalingRulesRequest) GetSchemaVersion() *int32 {
	return s.SchemaVersion
}

func (s *DescribeTimeTriggerScalingRulesRequest) SetNodeGroupId(v string) *DescribeTimeTriggerScalingRulesRequest {
	s.NodeGroupId = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesRequest) SetInstanceId(v string) *DescribeTimeTriggerScalingRulesRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesRequest) SetPreviewRule(v string) *DescribeTimeTriggerScalingRulesRequest {
	s.PreviewRule = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesRequest) SetSchemaVersion(v int32) *DescribeTimeTriggerScalingRulesRequest {
	s.SchemaVersion = &v
	return s
}

func (s *DescribeTimeTriggerScalingRulesRequest) Validate() error {
	return dara.Validate(s)
}
