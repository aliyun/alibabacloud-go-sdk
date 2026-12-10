// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iItemsEngineConfigsValue interface {
	dara.Model
	String() string
	GoString() string
	SetCommandPreview(v string) *ItemsEngineConfigsValue
	GetCommandPreview() *string
	SetDirectCommand(v string) *ItemsEngineConfigsValue
	GetDirectCommand() *string
	SetModelParams(v map[string]interface{}) *ItemsEngineConfigsValue
	GetModelParams() map[string]interface{}
}

type ItemsEngineConfigsValue struct {
	// The preview of the complete startup command generated for the current model based on the selected specification and inference engine. This is for display purposes only. DirectCommand is submitted only when the user explicitly overrides the command.
	//
	// example:
	//
	// vllm serve /model/Qwen3-32B --tensor-parallel-size 4 --port 5000
	CommandPreview *string `json:"CommandPreview,omitempty" xml:"CommandPreview,omitempty"`
	// The explicitly overridden model startup command. This parameter is empty if not configured.
	//
	// example:
	//
	// vllm serve /model/Qwen3-32B --tensor-parallel-size 4 --port 5000
	DirectCommand *string `json:"DirectCommand,omitempty" xml:"DirectCommand,omitempty"`
	// The default model parameters for the inference engine. The case of business keys and the value types of nested JSON are preserved.
	//
	// example:
	//
	// {"--max-model-len":32768}
	ModelParams map[string]interface{} `json:"ModelParams,omitempty" xml:"ModelParams,omitempty"`
}

func (s ItemsEngineConfigsValue) String() string {
	return dara.Prettify(s)
}

func (s ItemsEngineConfigsValue) GoString() string {
	return s.String()
}

func (s *ItemsEngineConfigsValue) GetCommandPreview() *string {
	return s.CommandPreview
}

func (s *ItemsEngineConfigsValue) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *ItemsEngineConfigsValue) GetModelParams() map[string]interface{} {
	return s.ModelParams
}

func (s *ItemsEngineConfigsValue) SetCommandPreview(v string) *ItemsEngineConfigsValue {
	s.CommandPreview = &v
	return s
}

func (s *ItemsEngineConfigsValue) SetDirectCommand(v string) *ItemsEngineConfigsValue {
	s.DirectCommand = &v
	return s
}

func (s *ItemsEngineConfigsValue) SetModelParams(v map[string]interface{}) *ItemsEngineConfigsValue {
	s.ModelParams = v
	return s
}

func (s *ItemsEngineConfigsValue) Validate() error {
	return dara.Validate(s)
}
